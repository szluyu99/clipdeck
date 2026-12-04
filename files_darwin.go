//go:build darwin

package main

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// writeFiles puts the files at paths on the clipboard as the Finder does: an
// NSURL each, written at once.
//
// mygo's WriteFiles leaves public.file-url empty — it offers the clipboard's
// contents as promises, and a flush of them leaves the type out — and the
// Finder, which reads that type alone, said the items might have been deleted.
// So the files are written here, by AppKit itself.
func writeFiles(paths []string) error {
	pasteboardOnce.Do(loadPasteboard)
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(pbSel.alloc).Send(pbSel.init)
	defer pool.Send(pbSel.drain)
	urls := objc.ID(objc.GetClass("NSMutableArray")).Send(pbSel.arrayWithCapacity, uintptr(len(paths)))
	for _, p := range paths {
		s := objc.ID(objc.GetClass("NSString")).Send(pbSel.stringWithUTF8String, p)
		u := objc.ID(objc.GetClass("NSURL")).Send(pbSel.fileURLWithPath, s)
		if u == 0 {
			return errors.New("not a path: " + p)
		}
		urls.Send(pbSel.addObject, u)
	}
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(pbSel.generalPasteboard)
	board.Send(pbSel.clearContents)
	if !objc.Send[bool](board, pbSel.writeObjects, urls) {
		return errors.New("the clipboard did not take the files")
	}
	return nil
}

var (
	pasteboardOnce sync.Once
	pbSel          struct {
		alloc, init, drain, arrayWithCapacity, stringWithUTF8String,
		fileURLWithPath, addObject, generalPasteboard, clearContents, writeObjects objc.SEL
	}
)

func loadPasteboard() {
	// The app has AppKit already, through mygo; a test of this alone does not.
	purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	pbSel.alloc = objc.RegisterName("alloc")
	pbSel.init = objc.RegisterName("init")
	pbSel.drain = objc.RegisterName("drain")
	pbSel.arrayWithCapacity = objc.RegisterName("arrayWithCapacity:")
	pbSel.stringWithUTF8String = objc.RegisterName("stringWithUTF8String:")
	pbSel.fileURLWithPath = objc.RegisterName("fileURLWithPath:")
	pbSel.addObject = objc.RegisterName("addObject:")
	pbSel.generalPasteboard = objc.RegisterName("generalPasteboard")
	pbSel.clearContents = objc.RegisterName("clearContents")
	pbSel.writeObjects = objc.RegisterName("writeObjects:")
}
