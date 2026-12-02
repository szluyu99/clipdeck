//go:build darwin

package main

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/szluyu99/clipdeck/locales"
)

// Pasting into another app means typing for it, which macOS lets an app do
// only once the user has given it the Accessibility permission.

var (
	pasteOnce sync.Once
	axTrusted func() bool
	createKey func(alloc, virtualKey uintptr, down bool) uintptr
	setFlags  func(event uintptr, flags uint64)
	postEvent func(tap uint32, event uintptr)
	release   func(cf uintptr)
)

func loadPaste() {
	pasteOnce.Do(func() {
		services, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&axTrusted, services, "AXIsProcessTrusted")
		graphics, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&createKey, graphics, "CGEventCreateKeyboardEvent")
		purego.RegisterLibFunc(&setFlags, graphics, "CGEventSetFlags")
		purego.RegisterLibFunc(&postEvent, graphics, "CGEventPost")
		core, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&release, core, "CFRelease")
	})
}

// canPaste says whether the system lets the app type into another one.
func canPaste() error {
	loadPaste()
	if axTrusted == nil {
		return errors.New(locales.PasteNoKeyboard())
	}
	if !axTrusted() {
		return errors.New(locales.PasteNeedsAccess())
	}
	return nil
}

// pasteCommandV types ⌘V, which pastes what is on the clipboard into the app
// that has the keys.
func pasteCommandV() error {
	if err := canPaste(); err != nil {
		return err
	}
	const (
		keyV    = 9       // kVK_ANSI_V
		flagCmd = 1 << 20 // kCGEventFlagMaskCommand
		tapHID  = 0       // kCGHIDEventTap
	)
	for _, down := range []bool{true, false} {
		event := createKey(0, keyV, down)
		if event == 0 {
			return errors.New(locales.PasteNoEvent())
		}
		setFlags(event, flagCmd)
		postEvent(tapHID, event)
		release(event)
	}
	return nil
}
