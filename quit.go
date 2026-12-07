package main

import "github.com/egoist/mygo"

// What ⌘Q, and the menu's Quit, do. It is the one path no frame runs through,
// and it has gone wrong before — a settings window that would not close kept
// the app from quitting at all — so it lives here, where a test can walk it,
// rather than in closures in main.

// beforeQuit is the quit beginning: from now the windows close when asked,
// rather than hide.
func (a *app) beforeQuit() { a.quitting = true }

// quitCanceled is a quit another listener stopped: the windows hide again.
func (a *app) quitCanceled() { a.quitting = false }

// settingsMayClose reports whether the settings' window closes when asked,
// rather than hiding to open again: only as the app quits, since a window that
// will not close keeps the app from quitting, which made ⌘Q do nothing.
func (a *app) settingsMayClose() bool { return a.quitting }

// willQuit is the last the app does. The clipboard is let go first, so that no
// copy arrives after the last save; then the keys, which another instance may
// be waiting for; then the store is written, and waited for, so that the last
// copy the user made is in the file before the app is gone.
func (a *app) willQuit() {
	if a.offClipboard != nil {
		a.offClipboard()
		a.offClipboard = nil
	}
	if a.takeTimer != nil {
		a.takeTimer.Stop() // a copy heard but not yet read goes with the app
		a.takeTimer = nil
	}
	if a.unregisterKeys != nil {
		a.unregisterKeys()
	} else {
		mygo.GlobalShortcut.UnregisterAll()
	}
	a.save()
	a.saved()
}
