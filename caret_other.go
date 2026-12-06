//go:build !darwin

package main

import "github.com/egoist/mygo"

// caretRect would be the caret of the focused text in the app in front. Only
// macOS is asked: elsewhere the panel opens by the pointer instead.
func caretRect() (mygo.Rectangle, bool) { return mygo.Rectangle{}, false }
