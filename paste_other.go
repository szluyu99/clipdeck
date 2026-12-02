//go:build !darwin

package main

import "errors"

// canPaste says whether the system lets the app type into another one, which
// only macOS lets it do.
func canPaste() error { return errors.New("只有 macOS 支持粘贴到其他应用") }

// pasteCommandV types ⌘V into the app that has the keys.
func pasteCommandV() error { return errors.New("只有 macOS 支持粘贴到其他应用") }
