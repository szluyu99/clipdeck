package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// What the panel did is said for a moment at its foot: a delete, which an undo
// can take back, a snippet kept, a row pinned. A row's actions change the rows
// as they are said, and a line that says so is how the user knows the key did
// something rather than nothing.

// toastMsg is a line the next frame shows, with an action when it has one.
type toastMsg struct {
	text, action string
	run          func()
}

// toast says text at the panel's foot, from wherever the work ran: it is shown
// by the frame, which is the one place a toast can be made.
func (a *app) toast(text string) {
	a.toasts = append(a.toasts, toastMsg{text: text})
	a.acted()
}

// say says text at the panel's foot, without the sound a row's action rings:
// what a copy says follows a copy that rang already, or one that failed.
func (a *app) say(text string) {
	a.toasts = append(a.toasts, toastMsg{text: text})
	a.invalidate()
}

// acted rings, as a copy does, when the settings ask for the sound: what the
// panel did is heard as well as seen.
func (a *app) acted() {
	if a.store.CopySound {
		a.ring()
	}
	a.invalidate()
}

// toastUndo says text with an undo beside it. ⌘Z is not the undo: the search
// field holds the keys while the panel is open, and the Edit menu gives it ⌘Z
// for its own text before the window hears it.
func (a *app) toastUndo(text string) {
	a.toasts = append(a.toasts, toastMsg{text: text, action: locales.Undo(), run: a.undoRemove})
	a.acted()
}

// toastSettings says text in the settings window, where the work that said it
// was asked for: a backup, the login item.
func (a *app) toastSettings(text string) {
	a.settingsSaid = append(a.settingsSaid, toastMsg{text: text})
	a.invalidate()
}

// showSettingsToasts shows what the settings' work since their last frame said.
func (a *app) showSettingsToasts(c *ui.Context) {
	for _, m := range a.settingsSaid {
		c.Toast(m.text)
	}
	a.settingsSaid = a.settingsSaid[:0]
}

// showToasts shows what the work since the last frame said.
func (a *app) showToasts(c *ui.Context) {
	for _, m := range a.toasts {
		if m.run != nil {
			c.ToastAction(m.text, m.action, m.run)
		} else {
			c.Toast(m.text)
		}
	}
	a.toasts = a.toasts[:0]
}
