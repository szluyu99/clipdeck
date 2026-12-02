package main

import (
	"log"
	"runtime"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// keyAccel names k as GlobalShortcut takes it, or "" for a key it does not.
func keyAccel(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "F" + itoa(int(k-ui.KeyF1)+1)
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

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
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
func (a *app) registered() bool {
	if a.win == nil {
		return true // under go test there is no system to ask
	}
	return mygo.GlobalShortcut.IsRegistered(a.store.hotkey())
}

// hotkeyDetail explains the hotkey row of the settings.
func (a *app) hotkeyDetail() string {
	switch {
	case a.recording:
		return "按下新的组合键（需含 ⌘、⌃ 或 ⌥），Esc 取消"
	case a.hotkeyErr != "":
		return "没能拿到这个组合键：" + a.hotkeyErr
	case !a.registered():
		return "这个组合键现在没生效，按重试再拿一次"
	}
	return "在任何应用里按下，显示或收起面板"
}

// hotkeyControl shows the hotkey, a box that takes the next key pressed
// with a modifier as the new one once clicked, and the buttons that take the
// default back or try again.
func (a *app) hotkeyControl(c *ui.Context) {
	t := c.Theme()
	label := hotkeyText(a.store.hotkey())
	border := t.Border
	if a.recording {
		label, border = "请按键…", t.Accent
	}
	box := ui.Box(c).Height(26).MinWidth(120).Padding(0, 10).Center().Radius(6).
		Background(t.Background).Border(1, border).Focusable().Label("唤起快捷键").
		HandleInput(func(ev ui.InputEvent) bool {
			if !a.recording || ev.Kind != ui.InputKeyDown {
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
			a.recording = false
			a.applyHotkey(acc)
			return true
		})
	box.Children(func() { ui.Text(c, label).FontSize(13) })
	if box.Clicked() {
		a.recording = true
		box.Focus()
	}
	if a.recording && !box.Focused() && !box.Clicked() {
		box.Focus()
	}
	if !a.registered() || a.hotkeyErr != "" {
		if ui.Button(c, "重试").MinWidth(60).Shrink(0).Clicked() {
			a.recording = false
			a.applyHotkey(a.store.hotkey())
		}
		return
	}
	if a.store.Hotkey != "" {
		if ui.Button(c, "恢复默认").MinWidth(88).Shrink(0).Clicked() {
			a.recording = false
			a.applyHotkey(defaultHotkey)
		}
	}
}

// cancelRecording stops the settings waiting for a key, the shortcut in
// place staying as it is.
func (a *app) cancelRecording() {
	a.recording = false
	a.invalidate()
}

// applyHotkey takes acc as the hotkey, if the system lets ClipDeck have it.
// The one in place stays as it is when it does not.
func (a *app) applyHotkey(acc string) {
	a.hotkeyErr = ""
	if a.win != nil {
		if err := a.setHotkey(acc); err != nil {
			a.hotkeyErr = err.Error()
			log.Printf("hotkey %s: %v", acc, err)
			a.invalidate()
			return
		}
	} else {
		// Under go test there is no system to ask.
		a.store.Hotkey = storedHotkey(acc)
	}
	a.settingsChanged()
}
