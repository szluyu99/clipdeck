package main

import (
	"time"

	"github.com/egoist/mygo"
)

// A copy is read from the clipboard once it has settled, not at the moment
// the system says it changed: an app that writes several things — a picture
// and the text of it, a list of files — puts them on the clipboard one after
// another, and each one is a change. Read between two of them, the copy was
// half made: a copy of several files was recorded as a copy of the first.
//
// The delay is a hundred milliseconds, which no hand notices and a writer is
// done within. A change that comes while one waits replaces it: what is read
// is the clipboard as it is when the last change settles.
const clipboardSettle = 100 * time.Millisecond

// copySettled is called when the clipboard changes, and reads it once the
// change has settled.
func (a *app) copySettled() {
	if a.takeTimer != nil {
		a.takeTimer.Stop()
	}
	a.takeTimer = time.AfterFunc(clipboardSettle, func() { a.main(a.takeNow) })
}

// takeNow reads the clipboard and records what it holds.
func (a *app) takeNow() {
	// A copy a password manager marked secret is not recorded: it belongs on
	// the clipboard, not in a file of everything copied.
	if concealed() {
		return
	}
	// What the app in front is called is asked on a goroutine of its own,
	// since asking costs a process and about ten milliseconds, and this is
	// the thread that draws.
	// Files come first: the Finder puts no text of a file on the clipboard,
	// and an app that puts their names there as well means the files, not the
	// names. A picture's file copied in the Finder is the file too, not the
	// icon that comes with it.
	if files, _ := mygo.Clipboard.ReadFiles(); len(files) > 0 {
		// The list macOS keeps has every file of a copy; mygo's read has the
		// first where a pasteboard holds several one way. See files_darwin.go.
		if all := clipboardFileList(); len(all) > len(files) {
			files = all
		}
		a.takeFiles(files)
		return
	}
	text, image := mygo.Clipboard.ReadText(), []byte(nil)
	if text == "" {
		image = mygo.Clipboard.ReadImage()
	} else if rich := readRich(); !rich.empty() {
		a.takeRichCopy(text, rich)
		return
	}
	a.takeCopy(text, image)
}
