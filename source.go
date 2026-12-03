package main

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"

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
// The output looks like:
//
//	"Terminal" ASN:0x0-0x1f01f: (in front)
//	    bundleID="com.apple.Terminal"
//	    bundle path="/System/Applications/Utilities/Terminal.app"
func parseFront(out []byte) Source {
	var s Source
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "bundleID="):
			s.ID = unquote(strings.TrimPrefix(line, "bundleID="))
		case strings.HasPrefix(line, "bundle path="):
			s.Path = unquote(strings.TrimPrefix(line, "bundle path="))
		}
	}
	// The name is the first field of the first line, before the ASN.
	if i := strings.Index(string(out), " ASN:"); i > 0 {
		first := string(out)[:i]
		first = strings.TrimSpace(strings.TrimPrefix(first, "NULL "))
		s.Name = unquote(first)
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

var _ sync.Once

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
	if !x.Source.known() {
		return
	}
	name := fmt.Sprintf(said.fromApp, x.Source.Name)
	if b := a.sourceIcon(x.Source); b != nil {
		ui.Image(c, b).Size(15, 15).Fit(ui.Contain).Shrink(0).Label(name)
		return
	}
	// An icon that could not be read leaves the app's name, short enough for
	// the corner: the point is to say where, not to say it fully.
	short := firstRunes(x.Source.Name, 8)
	if short == "" {
		return
	}
	ui.Text(c, short).FontSize(10).TextColor(t.TextMuted).SingleLine().Label(name)
}

// firstRunes is the first n runes of s.
func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
