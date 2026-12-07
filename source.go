package main

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Source is where a copy came from: the application that was in front when the
// clipboard changed, which is the one the user pressed ⌘C in.
//
// A history of a hundred copies is hard to tell apart by its text alone: the
// same line copied from a terminal, from a browser and from a chat window is
// three different things, and the one the user wants is the one they know where
// they saw. The icon says that at a glance, in the corner a row has for it.
type Source struct {
	// ID is the bundle identifier, "com.apple.Terminal", which is what tells
	// two copies from the same app apart from two that merely share a name.
	ID string `json:"source,omitempty"`
	// Name is what the app calls itself, in the language it runs in.
	Name string `json:"source_name,omitempty"`
	// Path is the application bundle, which is where its icon is read from.
	Path string `json:"source_path,omitempty"`
}

// known reports whether it names an application at all.
func (s Source) known() bool { return s.ID != "" || s.Name != "" }

// frontSource asks macOS which application is in front.
//
// It shells out to lsappinfo, which answers in about ten milliseconds: a copy
// happens at the speed of a person typing, and this runs once for each, so the
// price of the answer is not worth another way of asking. macOS has the answer
// in-process too, through NSWorkspace, but the UI kit this app is built on does
// not lend it out, and borrowing it would mean a file per platform.
func frontSource() Source {
	out, err := exec.Command("lsappinfo", "info", "-only", "bundleID,bundlepath,name", frontASN()).Output()
	if err != nil {
		return Source{}
	}
	return parseFront(out)
}

// frontASN is the ASN of the application in front, as lsappinfo names it.
func frontASN() string {
	out, err := exec.Command("lsappinfo", "front").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// parseFront reads the fields lsappinfo prints.
//
// The output looks like, on macOS 27 and on the versions before it:
//
//	"Terminal" ASN:0x0-0x1f01f: (in front)
//	    bundleID="com.apple.Terminal"
//	    bundle path="/System/Applications/Utilities/Terminal.app"
//
// and on macOS 26 as:
//
//	"CFBundleIdentifier"="com.apple.Terminal"
//	"LSBundlePath"="/System/Applications/Utilities/Terminal.app"
//	"LSDisplayName"="Terminal"
//
// The names asked for are not the names printed: the fields are read by what
// they are, not by what was asked.
func parseFront(out []byte) Source {
	var s Source
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(unquote(key)) {
		case "bundleid", "cfbundleidentifier":
			s.ID = unquote(value)
		case "bundle path", "bundlepath", "lsbundlepath":
			s.Path = unquote(value)
		case "name", "lsdisplayname":
			if s.Name == "" {
				s.Name = unquote(value)
			}
		}
	}
	// The name of the older form is the first field of the first line, before
	// the ASN.
	if s.Name == "" {
		if i := strings.Index(string(out), " ASN:"); i > 0 {
			first := string(out)[:i]
			first = strings.TrimSpace(strings.TrimPrefix(first, "NULL "))
			s.Name = unquote(first)
		}
	}
	return s
}

// unquote drops the quotes lsappinfo puts around a value, and its "(null)".
func unquote(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "\"")
	v = strings.TrimSuffix(v, "\"")
	if v == "[ NULL ]" || v == "NULL" || v == "(null)" {
		return ""
	}
	return v
}

// icon loads the application's icon, once for each app: the rows draw it, and a
// history of many copies from one app draws that app's icon many times.
func (a *app) sourceIcon(s Source) *ui.Bitmap {
	if s.Path == "" {
		return nil
	}
	if b, ok := a.sourceIcons[s.ID]; ok {
		return b
	}
	if a.sourceIcons == nil {
		a.sourceIcons = map[string]*ui.Bitmap{}
	}
	var png []byte
	if a.iconOf != nil {
		png = a.iconOf(s.Path)
	} else if data, err := shellFileIcon(s.Path, sourceIconPx); err == nil {
		png = data
	}
	var b *ui.Bitmap
	if len(png) > 0 {
		b, _ = ui.DecodeBitmapScaled(png, sourceIconPx)
	}
	// Remembered either way, so that a missing icon is asked for once.
	a.sourceIcons[s.ID] = b
	return b
}

// sourceIconPx is how large the application icons are drawn, in pixels: the
// rows show them small, and a big one is memory the panel does not need.
const sourceIconPx = 32

// sourceOf is the application this copy came from, unless the settings say not
// to keep it.
func (a *app) sourceOf() Source {
	if a.source == nil {
		return frontSource()
	}
	return a.source()
}

// sourceMark draws where a copy came from: the application's icon, with its
// name said for a reader that cannot see it. Nothing is drawn for a copy from
// before the app kept this, or from one the panel was opened over.
func (a *app) sourceMark(c *ui.Context, x Snippet, said *labels, t *ui.Theme) {
	a.sourceTarget(c, x, said, t, false)
}

// sourceAction is the app a chosen row came from, among the row's actions: a
// pointer on a row chooses it, and the chosen row draws its actions where the
// mark was, so the mark goes with them — otherwise it is never under the
// pointer to be pressed.
func (a *app) sourceAction(c *ui.Context, x Snippet, said *labels, t *ui.Theme) {
	a.sourceTarget(c, x, said, t, true)
}

func (a *app) sourceTarget(c *ui.Context, x Snippet, said *labels, t *ui.Theme, action bool) {
	if !x.Source.known() {
		return
	}
	name := fmt.Sprintf(said.fromApp, x.Source.Name)
	// The mark is a target: pressing it shows only this app's copies. A box
	// with a label of its own, so that assistive technology finds a button
	// where the eye finds an icon.
	var box ui.Element
	if action {
		tip := said.onlyFrom
		if a.fromApp.ID == x.Source.ID {
			tip = said.clearFrom
		}
		box = ui.Box(c).Size(24, 24).Radius(6).Center().Shrink(0).TabStop(false).Label(name).Tooltip(tip + " " + x.Source.Name).KeepFocus()
	} else {
		box = ui.Box(c).Padding(1).Radius(3).Shrink(0).TabStop(false).Label(name).KeepFocus()
	}
	if box.Hovered() {
		box = box.Background(t.Accent.Alpha(.15))
	}
	box.Children(func() {
		if b := a.sourceIcon(x.Source); b != nil {
			ui.Image(c, b).Size(15, 15).Fit(ui.Contain)
			return
		}
		// An icon that could not be read leaves the app's name, short enough
		// for the corner: the point is to say where, not to say it fully.
		ui.Text(c, headRunes(x.Source.Name, 8)).FontSize(10).TextColor(t.TextMuted).SingleLine()
	})
	if box.Clicked() {
		src := x.Source
		a.later(func() { a.showFrom(src) })
	}
}

// fromApp is the copies of xs that came from the app with bundle id.
func fromApp(xs []Snippet, id string) []Snippet {
	kept := xs[:0:0]
	for _, x := range xs {
		if x.Source.ID == id {
			kept = append(kept, x)
		}
	}
	return kept
}

// filtering reports whether the history is narrowed to one app's copies.
func (a *app) filtering() bool { return a.tab == tabHistory && a.fromApp.ID != "" }

// showFrom narrows the history to the copies of one app, as a click on a row's
// app icon asks: the copies are told apart by where they came from, and this
// is how to find the ones from one place. Asking again for the app already
// shown lets the narrowing go.
func (a *app) showFrom(s Source) {
	if !s.known() || s.ID == "" {
		return
	}
	if a.fromApp.ID == s.ID {
		a.clearFrom()
		return
	}
	a.fromApp = s
	a.afterFrom()
}

// clearFrom shows every app's copies again.
func (a *app) clearFrom() {
	if a.fromApp.ID == "" {
		return
	}
	a.fromApp = Source{}
	a.afterFrom()
}

func (a *app) afterFrom() {
	a.selected = 0
	a.ensureVisible = true
	a.hideCard()
	a.refresh()
	a.resizePanel()
	a.invalidate()
}

// fromChip says which app the history is narrowed to, and lets the narrowing
// go: the app's icon and name, and a cross.
func (a *app) fromChip(c *ui.Context, said *labels, t *ui.Theme) {
	if !a.filtering() {
		return
	}
	label := fmt.Sprintf(said.fromApp, a.fromApp.Name)
	chip := ui.Box(c).Height(20).Padding(0, 6).Radius(5).Background(t.Accent.Alpha(.12)).
		TabStop(false).Label(said.clearFrom + " " + label).KeepFocus()
	chip.Children(func() {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			if b := a.sourceIcon(a.fromApp); b != nil {
				ui.Image(c, b).Size(13, 13).Fit(ui.Contain)
			}
			ui.Text(c, label).FontSize(12).TextColor(t.Accent).SingleLine()
			ui.Text(c, "×").FontSize(13).TextColor(t.Accent)
		})
	})
	if chip.Clicked() {
		a.later(a.clearFrom)
	}
}
