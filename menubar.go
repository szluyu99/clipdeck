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

// The clipboard with a tick on it, for a moment after a copy is recorded, and
// with the bars of a pause on it while recording is paused.
var (
	menuBarTickSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 4H7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2h-2"/><path d="M9 3h6v3.5H9z"/><path d="m8.5 13.5 2.5 2.5 4.5-5"/></svg>`))
	menuBarPauseSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 4H7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2h-2"/><path d="M9 3h6v3.5H9z"/><path d="M10 11v5.5"/><path d="M14 11v5.5"/></svg>`))
)

// trayIcon is which of the menu bar's pictures shows.
type trayIcon int

const (
	iconIdle trayIcon = iota
	iconRecorded
	iconPaused
)

// trayState is the picture the menu bar shows when nothing has just happened.
func (a *app) trayState() trayIcon {
	if a.paused() {
		return iconPaused
	}
	return iconIdle
}

// setTrayIcon shows the picture which, if it is not the one shown.
func (a *app) setTrayIcon(which trayIcon) {
	if a.tray == nil || a.trayIcon == which {
		return
	}
	a.trayIcon = which
	if err := a.tray.SetIcon(menuBarIconOf(which, a.dev), !a.dev); err != nil {
		log.Printf("menu bar icon: %v", err)
	}
}

// menuBarIcon draws the clipboard at twice the 16 points a menu bar item
// takes, as a Retina screen shows it.
func menuBarIcon(dev bool) []byte { return menuBarIconOf(iconIdle, dev) }

// menuBarIconOf draws the picture which. A paused clipboard is drawn fainter
// as well as with its bars: a glance at the menu bar says recording is off.
func menuBarIconOf(which trayIcon, dev bool) []byte {
	ink := color.Color(color.Black)
	if dev {
		ink = devInk
	}
	svg := menuBarSVG
	switch which {
	case iconRecorded:
		svg = menuBarTickSVG
	case iconPaused:
		svg = menuBarPauseSVG
		r, g, b, _ := ink.RGBA()
		ink = color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 0x90}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, svg.Image(32, 32, ink)); err != nil {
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
		a.tray.SetTitle(a.queueTitle())
		a.setTrayIcon(a.trayState())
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
	a.trayIcon = iconIdle
	a.setTrayIcon(a.trayState())
}

// menuBarToolTip names the app and the keys that show it, and says when
// recording is paused.
func (a *app) menuBarToolTip() string {
	tip := locales.MenuBarToolTip(hotkeyText(a.store.hotkey()))
	if a.paused() {
		tip += " · " + locales.RecordingPaused()
	}
	return tip
}

// menuBarMenu is what the icon shows when it is clicked: the panel; pausing
// the recording and taking back what was just copied; the switches changed
// often enough to want them a click away; the settings, and the way out.
func (a *app) menuBarMenu() *mygo.Menu {
	items := []*mygo.MenuItem{
		{Label: locales.ShowPanel(hotkeyText(a.store.hotkey())), Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }},
		mygo.Separator(),
	}
	items = append(items, a.queueMenu()...)
	items = append(items, a.pauseMenu()...)
	items = append(items, mygo.Separator())
	items = append(items, a.switchesMenu()...)
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{Label: locales.SettingsMenu(), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		updaterMenuItem(),
		mygo.Separator(),
		&mygo.MenuItem{Label: locales.QuitApp(), Accelerator: "CmdOrCtrl+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }})
	return mygo.NewMenu(items)
}

// switchesMenu is the settings a click away: the ones turned on and off for a
// while and back — the spacing, the paste after a copy, the sound — rather
// than set once.
func (a *app) switchesMenu() []*mygo.MenuItem {
	sw := func(label string, on bool, set func(bool)) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Type: mygo.MenuItemCheckbox, Checked: on,
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				set(it.Checked)
				a.settingsChanged()
			}}
	}
	return []*mygo.MenuItem{
		sw(locales.RowAutoSpace(), a.store.AutoSpace, func(on bool) { a.store.AutoSpace = on }),
		sw(locales.MenuPasteAfterCopy(), a.store.PasteAfterCopy, func(on bool) { a.store.PasteAfterCopy = on }),
		sw(locales.RowCopySound(), a.store.CopySound, func(on bool) { a.store.CopySound = on }),
	}
}
