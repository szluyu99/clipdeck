package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// applyTheme gives the window the colours the settings ask for.
//
// The panel and the settings are two windows of one app, and the user chose a
// colour that should hold for both: the choice is read every frame, so that
// changing it in the settings is seen in the panel behind them at once.
//
// Following the system is the default, and the only choice that keeps working
// when macOS turns dark at sunset: the theme it has then is the one the app
// draws with, read from the context rather than remembered.
func (a *app) applyTheme(c *ui.Context) {
	c.SetZoom(a.store.zoom())
	systemDark := c.Theme().Dark
	want := a.store.dark(systemDark)
	have := c.Theme().Dark
	if want == have {
		return
	}
	if want {
		c.SetTheme(ui.DarkTheme())
	} else {
		c.SetTheme(ui.LightTheme())
	}
}

// themeLabels names the colour choices, in the language the app shows.
func themeLabels() []string {
	return []string{locales.ThemeSystem(), locales.ThemeLight(), locales.ThemeDark()}
}

// themeChoice is the index of the colour chosen, for ui.Segmented.
func (a *app) themeChoice() int {
	name := a.store.themeName()
	for i, t := range themeChoices {
		if t == name {
			return i
		}
	}
	return 0
}

// setThemeChoice takes the index a segmented control reports.
func (a *app) setThemeChoice(choice int) {
	if choice < 0 || choice >= len(themeChoices) {
		return
	}
	a.store.Theme = themeChoices[choice]
	a.settingsChanged()
}

// syncDock puts the app in the Dock or takes it out, as the settings say.
//
// Accessory keeps the app's windows and its menu bar and drops the Dock icon:
// a tool reached by a shortcut does not need a place in the Dock, where it sits
// between the apps that are worked in rather than summoned.
func (a *app) syncDock() {
	if a.dockPolicy != nil {
		a.dockPolicy(!a.store.HideDock)
		return
	}
	if a.store.HideDock {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
		return
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
}

// zoomLabels names the size choices, as percentages.
func zoomLabels() []string {
	return []string{"85%", "100%", "115%", "130%"}
}

// zoomChoice is the index of the size chosen, for ui.Segmented.
func (a *app) zoomChoice() int {
	z := a.store.zoom()
	for i, c := range zoomChoices {
		if c == z {
			return i
		}
	}
	return 1 // 100%
}

// setZoomChoice takes the index a segmented control reports.
func (a *app) setZoomChoice(choice int) {
	if choice < 0 || choice >= len(zoomChoices) {
		return
	}
	a.store.Zoom = zoomChoices[choice]
	// The panel's own size is in the points it asks for, which the zoom then
	// scales: asking for the same points again keeps the panel the size the
	// user dragged it to, at the new scale.
	a.resizePanel()
	a.settingsChanged()
}

// zoomKeys are ⌘+ and ⌘- and ⌘0, as a browser has them: a step up or down the
// sizes the settings offer, and back to 100%. ⌘= is ⌘+ without the Shift a
// plus sign takes on most keyboards.
func (a *app) zoomKeys(c *ui.Context) {
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyEqual) || c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual):
		a.stepZoom(1)
	case c.Shortcut(ui.Cmd, ui.KeyMinus):
		a.stepZoom(-1)
	case c.Shortcut(ui.Cmd, ui.Key0):
		if a.store.zoom() != 1 {
			a.setZoomChoice(1)
		}
	}
}

// stepZoom moves the size one choice up or down, and stops at either end.
func (a *app) stepZoom(by int) {
	next := a.zoomChoice() + by
	if next < 0 || next >= len(zoomChoices) {
		return
	}
	a.setZoomChoice(next)
}
