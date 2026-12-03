package main

import (
	"log"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

// keyAccel names k as GlobalShortcut takes it, or "" for a key it does not.
func keyAccel(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "F" + strconv.Itoa(int(k-ui.KeyF1)+1)
	}
	switch k {
	case ui.KeySpace:
		return "Space"
	case ui.KeyEnter:
		return "Enter"
	case ui.KeyTab:
		return "Tab"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	case ui.KeyHome:
		return "Home"
	case ui.KeyEnd:
		return "End"
	case ui.KeyPageUp:
		return "PageUp"
	case ui.KeyPageDown:
		return "PageDown"
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return "\\"
	case ui.KeyBackquote:
		return "`"
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	}
	return ""
}

// accelFor makes the accelerator of a key pressed with mods, for
// GlobalShortcut. A shortcut the whole system hears needs Command, Control
// or Option with its key, else typing it anywhere would open the panel;
// the function keys alone are let through. ok is false for a press that
// cannot be one.
func accelFor(mods ui.Modifiers, k ui.Key) (string, bool) {
	name := keyAccel(k)
	if name == "" {
		return "", false
	}
	fkey := k >= ui.KeyF1 && k <= ui.KeyF12
	if mods&(ui.Super|ui.Ctrl|ui.Alt) == 0 && !fkey {
		return "", false
	}
	var parts []string
	if mods&ui.Super != 0 {
		if runtime.GOOS == "darwin" {
			parts = append(parts, "Cmd")
		} else {
			parts = append(parts, "Super")
		}
	}
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	return strings.Join(append(parts, name), "+"), true
}

// hotkeyText writes an accelerator as the platform shows shortcuts: with
// the symbols of macOS (⌘⇧Space), as "Ctrl+Shift+Space" elsewhere.
func hotkeyText(acc string) string {
	parts := strings.Split(acc, "+")
	if strings.HasSuffix(acc, "++") {
		parts = append(parts[:len(parts)-2], "+")
	}
	mac := runtime.GOOS == "darwin"
	var b strings.Builder
	for i, p := range parts {
		if !mac {
			if p == "CmdOrCtrl" {
				p = "Ctrl"
			}
			if i > 0 {
				b.WriteString("+")
			}
			b.WriteString(p)
			continue
		}
		switch strings.ToLower(p) {
		case "cmdorctrl", "cmd", "command", "super":
			p = "⌘"
		case "ctrl", "control":
			p = "⌃"
		case "alt", "option":
			p = "⌥"
		case "shift":
			p = "⇧"
		}
		b.WriteString(p)
	}
	return b.String()
}

// normAccel writes an accelerator so that the same keys written two ways read
// the same: "CmdOrCtrl+Shift+Space" and "Cmd+Shift+Space" are one shortcut on
// a Mac, and "Shift+Cmd+Space" is that shortcut too.
func normAccel(acc string) string {
	rank := map[string]int{"super": 0, "ctrl": 1, "alt": 2, "shift": 3}
	var mods []string
	key := ""
	parts := strings.Split(acc, "+")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if i == len(parts)-1 {
			key = strings.ToUpper(p)
			continue
		}
		m := strings.ToLower(p)
		switch m {
		case "cmdorctrl", "commandorcontrol", "cmd", "command", "super", "meta", "win":
			m = "super"
		case "ctrl", "control":
			m = "ctrl"
		case "alt", "option", "opt", "altgr":
			m = "alt"
		case "shift":
			m = "shift"
		}
		if _, ok := rank[m]; !ok {
			continue
		}
		mods = append(mods, m)
	}
	sort.SliceStable(mods, func(i, j int) bool { return rank[mods[i]] < rank[mods[j]] })
	return strings.Join(append(mods, key), "+")
}

// storedHotkey is what the store keeps for acc: nothing at all for the
// default, which then reads as it wherever it changes.
func storedHotkey(acc string) string {
	if normAccel(acc) == normAccel(defaultHotkey) {
		return ""
	}
	return acc
}

// registered reports whether the system has the app's shortcut now.
func (a *app) registered() bool { return a.slotRegistered(slotPanel) }

// slotRegistered reports whether the system has the slot's keys now; a slot
// with no keys has nothing to have.
func (a *app) slotRegistered(s hotkeySlot) bool {
	acc := s.get(a.store)
	if a.win == nil || acc == "" {
		return true // under go test there is no system to ask
	}
	return mygo.GlobalShortcut.IsRegistered(acc)
}

// recordingOf and errOf are the state of a slot's row in the settings.
func (a *app) recordingOf(s hotkeySlot) *bool {
	if s == slotSnippets {
		return &a.recordingSnippets
	}
	return &a.recording
}

func (a *app) errOf(s hotkeySlot) *string {
	if s == slotSnippets {
		return &a.snippetsHotkeyErr
	}
	return &a.hotkeyErr
}

// hotkeyDetail explains the hotkey row of the settings.
func (a *app) hotkeyDetail() string { return a.slotDetail(slotPanel) }

func (a *app) slotDetail(s hotkeySlot) string {
	switch {
	case *a.recordingOf(s):
		return locales.HotkeyRecording()
	case *a.errOf(s) != "":
		return locales.HotkeyRefused(*a.errOf(s))
	case !a.slotRegistered(s):
		return locales.HotkeyMissing()
	case s == slotSnippets:
		return locales.HotkeySnippetsReady()
	}
	return locales.HotkeyReady()
}

// hotkeyControl shows the hotkey, a box that takes the next key pressed
// with a modifier as the new one once clicked, and the buttons that take the
// default back or try again.
func (a *app) hotkeyControl(c *ui.Context) { a.slotControl(c, slotPanel) }

func (a *app) slotControl(c *ui.Context, s hotkeySlot) {
	t := c.Theme()
	recording := a.recordingOf(s)
	acc := s.get(a.store)
	label := hotkeyText(acc)
	if acc == "" {
		label = locales.HotkeyNone()
	}
	border := t.Border
	if *recording {
		label, border = locales.HotkeyWaiting(), t.Accent
	}
	name := locales.RowHotkey()
	if s == slotSnippets {
		name = locales.RowSnippetsHotkey()
	}
	box := ui.Box(c).Height(26).MinWidth(120).Padding(0, 10).Center().Radius(6).
		Background(t.Background).Border(1, border).Focusable().Label(name).
		HandleInput(func(ev ui.InputEvent) bool {
			if !*recording || ev.Kind != ui.InputKeyDown {
				return false
			}
			if ev.Key == ui.KeyEscape && ev.Mods == 0 {
				a.cancelRecording()
				return true
			}
			acc, ok := accelFor(ev.Mods, ev.Key)
			if !ok {
				return true // a modifier alone, or a key that needs one: wait for more
			}
			*recording = false
			a.applySlotHotkey(s, acc)
			return true
		})
	box.Children(func() { ui.Text(c, label).FontSize(13) })
	if box.Clicked() {
		a.cancelRecording()
		*recording = true
		box.Focus()
	}
	if *recording && !box.Focused() && !box.Clicked() {
		box.Focus()
	}
	if !a.slotRegistered(s) || *a.errOf(s) != "" {
		if ui.Button(c, locales.Retry()).MinWidth(60).Shrink(0).Clicked() {
			*recording = false
			a.applySlotHotkey(s, acc)
		}
		return
	}
	switch {
	case s == slotPanel && a.store.Hotkey != "":
		if ui.Button(c, locales.RestoreDefault()).MinWidth(88).Shrink(0).Clicked() {
			*recording = false
			a.applySlotHotkey(s, defaultHotkey)
		}
	case s == slotSnippets && acc != "":
		if ui.Button(c, locales.HotkeyClear()).MinWidth(60).Shrink(0).Clicked() {
			*recording = false
			a.applySlotHotkey(s, "")
		}
	}
}

// cancelRecording stops the settings waiting for a key, the shortcuts in
// place staying as they are.
func (a *app) cancelRecording() {
	a.recording, a.recordingSnippets = false, false
	a.invalidate()
}

// applyHotkey takes acc as the hotkey, if the system lets ClipDeck have it.
// The one in place stays as it is when it does not.
func (a *app) applyHotkey(acc string) { a.applySlotHotkey(slotPanel, acc) }

func (a *app) applySlotHotkey(s hotkeySlot, acc string) {
	errp := a.errOf(s)
	*errp = ""
	other := hotkeySlot(1 - int(s))
	if acc != "" && normAccel(acc) == normAccel(other.get(a.store)) {
		// One set of keys does one thing.
		*errp = locales.HotkeyTaken()
		a.invalidate()
		return
	}
	if a.win != nil {
		if err := a.setSlotHotkey(s, acc); err != nil {
			*errp = err.Error()
			log.Printf("hotkey %s: %v", acc, err)
			a.invalidate()
			return
		}
	} else {
		// Under go test there is no system to ask.
		s.set(&a.store, storedHotkey(acc))
	}
	a.settingsChanged()
}

// A hotkeySlot is one of the app's hotkeys: showing the panel on the history,
// which it always has, or on the snippets, which it has once the user gives
// it one.
type hotkeySlot int

const (
	slotPanel hotkeySlot = iota
	slotSnippets
)

// get is the slot's keys, as GlobalShortcut takes them; "" for none.
func (s hotkeySlot) get(st Store) string {
	if s == slotSnippets {
		return st.SnippetsHotkey
	}
	return st.hotkey()
}

// set stores the slot's keys, as storedHotkey writes them.
func (s hotkeySlot) set(st *Store, acc string) {
	if s == slotSnippets {
		st.SnippetsHotkey = acc
		return
	}
	st.Hotkey = acc
}

// run is what the slot's keys do.
func (s hotkeySlot) run(a *app) func() {
	if s == slotSnippets {
		return a.toggleSnippets
	}
	return a.toggle
}

// toggleSnippets shows the panel on the snippets, or puts it away when it shows
// them already; on the history it turns to the snippets.
func (a *app) toggleSnippets() {
	a.ensurePanel()
	if a.win == nil {
		return
	}
	if a.win.IsVisible() {
		if a.tab == tabSnippets {
			a.hide()
		} else {
			a.switchTab(tabSnippets)
		}
		return
	}
	if a.tab != tabSnippets {
		a.tab = tabSnippets
		a.selected = 0
	}
	a.show()
}

// resyncHotkeys has the system take the store's keys after a change to them
// that did not run through applySlotHotkey — a backup's settings — letting go
// of the old ones. A refusal is said in the row that usually explains the
// keys, not an error of its own.
func (a *app) resyncHotkeys(beforePanel, beforeSnippets string) {
	if a.win == nil {
		return // under go test there is no system to tell
	}
	for _, c := range []struct {
		slot hotkeySlot
		old  string
	}{{slotPanel, beforePanel}, {slotSnippets, beforeSnippets}} {
		now := c.slot.get(a.store)
		if normAccel(now) == normAccel(c.old) {
			continue
		}
		if c.old != "" {
			mygo.GlobalShortcut.Unregister(c.old)
		}
		if now == "" {
			continue
		}
		if err := mygo.GlobalShortcut.Register(now, c.slot.run(a)); err != nil {
			*a.errOf(c.slot) = err.Error()
			log.Printf("import hotkey %s: %v", now, err)
		}
	}
}
