//go:build !darwin

package main

import (
	"errors"

	"github.com/szluyu99/clipdeck/locales"
)

// canPaste says whether the system lets the app type into another one, which
// only macOS lets it do.
func canPaste() error { return errors.New(locales.PasteOnlyMacOS()) }

// pasteCommandV types ⌘V into the app that has the keys.
func pasteCommandV() error { return errors.New(locales.PasteOnlyMacOS()) }
