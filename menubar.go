package main

import (
	"bytes"
	"image/color"
	"image/png"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

// menuBarSVG is the picture of ClipDeck in the menu bar: a clipboard. It is
// a template image, drawn in black and its transparency alone, which macOS
// tints to match the menu bar, dark or light.
var menuBarSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 4H7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2h-2"/><path d="M9 3h6v3.5H9z"/></svg>`))

// devInk is what a build of the source draws its menu bar icon in: the same
// clipboard as the installed app, in the orange of a warning, so that the two
// are told apart without reading the tooltip. A picture that is not a template
// keeps the colour it is drawn in — macOS tints a template to the menu bar's
// own — so the two builds are also told apart by how they are drawn.
var devInk = color.RGBA{R: 0xE8, G: 0x7A, B: 0x1E, A: 0xFF}

// menuBarIcon draws that picture at twice the 16 points a menu bar item
// takes, as a Retina screen shows it.
func menuBarIcon(dev bool) []byte {
	ink := color.Color(color.Black)
	if dev {
		ink = devInk
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, menuBarSVG.Image(32, 32, ink)); err != nil {
		log.Printf("menu bar icon: %v", err)
		return nil
	}
	return buf.Bytes()
}

// syncMenuBar puts the icon of ClipDeck in the menu bar, or takes it away, as
// the settings say. The menu bar is the way to the panel that does not depend
// on the shortcut being had.
func (a *app) syncMenuBar() {
	if a.win == nil {
		return // under go test there is no menu bar
	}
	if !a.store.menuBar() {
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		return
	}
	if a.tray != nil {
		a.tray.SetMenu(a.menuBarMenu())
		a.tray.SetToolTip(a.menuBarToolTip())
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID: "clipdeck", Icon: menuBarIcon(a.dev), IconIsTemplate: !a.dev,
		ToolTip: a.menuBarToolTip(), Menu: a.menuBarMenu(),
	})
	if err != nil {
		log.Printf("menu bar icon: %v", err)
		return
	}
	a.tray = tray
}

// menuBarToolTip names the app and the keys that show it.
func (a *app) menuBarToolTip() string {
	return locales.MenuBarToolTip(hotkeyText(a.store.hotkey()))
}

// menuBarMenu is what the icon shows when it is clicked: the panel, the
// settings, and the way out.
func (a *app) menuBarMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.ShowPanel(hotkeyText(a.store.hotkey())), Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }},
		{Label: locales.SettingsMenu(), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		updaterMenuItem(),
		mygo.Separator(),
		{Label: locales.QuitApp(), Accelerator: "CmdOrCtrl+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}
