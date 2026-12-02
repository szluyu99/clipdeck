package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// concealedType is the type a password manager — 1Password, Bitwarden, Keychain
// Access, and the rest following the nspasteboard convention — puts on what it
// copies, saying that the copy is secret and is not to be recorded. macOS keeps
// the type's name as it is, so the portable clipboard shows it under that name.
const concealedType = transfer.Format("org.nspasteboard.ConcealedType")

// saysSecret reports whether any of the formats offered says the copy is
// secret. It takes the list rather than reading the clipboard, so that the
// decision can be made without one.
func saysSecret(formats []transfer.Format) bool {
	for _, f := range formats {
		if f == concealedType {
			return true
		}
	}
	return false
}

// concealed reports whether what is on the clipboard now says it is secret.
//
// A copy of a password belongs on the clipboard, where the user asked for it,
// and nowhere else: a history that keeps it has written it to a file on the
// disk, in a list the user scrolls past, for as long as the history is kept.
// The cost of missing one is a password in a file; the cost of taking a copy
// for secret that is not is one thing fewer in the history.
func concealed() bool {
	return saysSecret(mygo.Clipboard.Formats())
}
