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
		fileURLWithPath, addObject, generalPasteboard, clearContents, writeObjects,
		propertyListForType, count, objectAtIndex objc.SEL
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
	pbSel.propertyListForType = objc.RegisterName("propertyListForType:")
	pbSel.count = objc.RegisterName("count")
	pbSel.objectAtIndex = objc.RegisterName("objectAtIndex:")
}

// clipboardFileList is every file the clipboard holds, from the legacy list
// NSFilenamesPboardType. The Finder writes an item per file, which mygo's
// ReadFiles reads whole; an app that writes the list alone leaves macOS to
// make the items from it, and it makes fewer than the list has — one or two
// for three files, varying from copy to copy — so ReadFiles saw part of the
// copy. Empty when the clipboard holds no such list.
func clipboardFileList() []string {
	pasteboardOnce.Do(loadPasteboard)
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(pbSel.alloc).Send(pbSel.init)
	defer pool.Send(pbSel.drain)
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(pbSel.generalPasteboard)
	list := board.Send(pbSel.propertyListForType, objc.ID(objc.GetClass("NSString")).Send(pbSel.stringWithUTF8String, "NSFilenamesPboardType"))
	if list == 0 {
		return nil
	}
	n := objc.Send[int](list, pbSel.count)
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		if p := goString(list.Send(pbSel.objectAtIndex, uintptr(i))); p != "" {
			out = append(out, p)
		}
	}
	return out
}
