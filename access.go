package main

import (
	"context"

	"github.com/egoist/mygo/plugins/permissionflow"
)

// askForAccess is what the notice beside a paste the system refused offers.
//
// The system's own prompt is asked first: it puts ClipDeck in the list of
// Accessibility and opens the settings with its switch off, which is the only
// way an app that has never been in that list gets into it. Opening the
// settings alone, as the button did, leaves the app out of the list, and a
// ClipDeck granted before it was built again keeps a switch that is on and
// means nothing — the signature is ad hoc, so it names the file that was
// signed, and the new file is another app to the system.
func (a *app) askForAccess() {
	if a.requestAccess != nil {
		a.requestAccess()
		return
	}
	permissionflow.Request(context.Background(), permissionflow.Accessibility)
	openAccessibilitySettings()
}
