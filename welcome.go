package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// welcomeHeight is what the welcome adds to the panel's height: its heading,
// three lines, its buttons, and the room around them, as the layout gives it.
const welcomeHeight = 178

// welcoming reports whether the panel says how it is used, above its rows: the
// first time it opens, on a store that was just made, until the user puts it
// away. Someone who just installed the app does not yet know the keys that
// call it up, nor that it records anything at all.
func (a *app) welcoming() bool { return a.store.Welcome && a.editing.ID == "" }

// endWelcome puts the welcome away for good.
func (a *app) endWelcome() {
	if !a.store.Welcome {
		return
	}
	a.store.Welcome = false
	a.save()
	a.resizePanel()
	a.invalidate()
}

// welcome draws what the panel says the first time it opens.
func (a *app) welcome(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Padding(14, 16).Gap(8).Radius(10).Shrink(0).
		Background(t.Accent.Alpha(.08)).Border(1, t.Accent.Alpha(.25)).
		Children(func() {
			ui.Text(c, locales.WelcomeTitle()).FontSize(15).Bold()
			for _, line := range []string{
				locales.WelcomeHotkey(hotkeyText(a.store.hotkey())),
				locales.WelcomeRecord(),
				locales.WelcomePaste(),
			} {
				ui.Text(c, line).FontSize(12.5).TextColor(t.TextMuted).MaxLines(2)
			}
			ui.Row(c).Gap(8).Padding(4, 0, 0, 0).Children(func() {
				ui.Spacer(c).Grow(1)
				if ui.Button(c, locales.WelcomeSettings()).Shrink(0).Clicked() {
					a.later(func() { a.endWelcome(); a.openSettingsAt(pageGeneral) })
				}
				if ui.PrimaryButton(c, locales.WelcomeDone()).Shrink(0).Clicked() {
					a.later(a.endWelcome)
				}
			})
		})
}
