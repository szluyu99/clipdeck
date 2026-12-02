package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/szluyu99/clipdeck/locales"
)

// updaterMenuItem is "Check for Updates…", in the language the app shows. The
// plugin labels its own item in a language of its own choosing, which is this
// app's only where the two happen to agree, so the app says it instead.
func updaterMenuItem() *mygo.MenuItem {
	item := updater.MenuItem()
	item.Label = locales.CheckForUpdates()
	return item
}
