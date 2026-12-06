package main

import (
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"github.com/szluyu99/clipdeck/locales"
)

// copy is the panel's default action: the copy, and the paste the settings ask
// for after it.
func (a *app) copy() {
	a.copyWith(a.store.PasteAfterCopy)
}

// copyWith copies the chosen row, and pastes it into the app the panel was
// opened over when paste says so.
func (a *app) copyWith(paste bool) { a.copyAs(paste, false, false) }

// copyOther copies the chosen text the other way from the settings: spaced
// between Chinese and Latin when they say not to space, as written when they
// say to. It pastes as Enter does.
func (a *app) copyOther() { a.copyAs(a.store.PasteAfterCopy, true, false) }

// copyFormatOther copies the chosen text the other way from the settings'
// formatting: plain where they keep it, with it where they say plain.
func (a *app) copyFormatOther() { a.copyAs(a.store.PasteAfterCopy, false, true) }

// copyAs copies the chosen row, the other way from the settings' spacing when
// other says so, the other way from their formatting when plain says so, and
// pastes it when paste says so.
func (a *app) copyAs(paste, other, plain bool) {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}

	x := a.rows[a.selected]
	// A row is written as its text, and with the formatting it was copied
	// with where it has some and the settings keep it: see richcopy.go.
	text := a.copiedText(x, other)
	write := a.textWriter()
	// The formatting goes back with the text as it was copied, unless the
	// settings, or ⇧⏎, say plain: a text spaced is another text, and its
	// formatting would put back the one without the spaces.
	if a.keepsFormat(x, plain) && text == x.Body {
		write = func(text string) error { return a.richWriter()(text, richText{HTML: x.HTML, RTF: x.RTF}) }
	}
	if len(x.Files) > 0 {
		text = "files:" + x.Body
		write = func(string) error {
			// A file moved or deleted since it was copied cannot be put back:
			// the clipboard would hold a path to nothing, and the paste would
			// fail in the app it went to, where nothing says why.
			if err := errFilesGone(x.Files); err != nil {
				return err
			}
			return a.putFiles(x.Files)
		}
	}
	if x.Image != "" {
		text = "image:" + x.Image
		write = func(string) error {
			data, err := os.ReadFile(a.imagePath(x.Image))
			if err != nil {
				return err
			}
			if a.writeImage != nil {
				return a.writeImage(data)
			}
			return mygo.Clipboard.WriteImage(data)
		}
	}
	if err := write(text); err != nil {
		a.say(locales.CopyFailed(err.Error()))
	} else {
		a.copied = text
		a.copiedAt = time.Now()
		a.echo = echoOf{}
		if text != x.Body && len(x.Files) == 0 && x.Image == "" {
			a.echo = echoOf{text: text, id: x.ID}
		}
		// The row says so, for the panel that stays open to answer the press:
		// the copy that puts the panel away, or pastes, is answered already.
		if !paste && (a.store.KeepOpen || a.pinned) {
			a.flashID, a.flashFresh = x.ID, true
		}
		a.afterCopy(paste)
	}
	a.invalidate()
}

// textWriter is what puts text on the clipboard: the tests', or the system's.
func (a *app) textWriter() func(string) error {
	if a.write != nil {
		return a.write
	}
	return func(s string) error { return mygo.Clipboard.Write(transfer.TextData(s)) }
}

// putFiles puts the files at paths on the clipboard: the tests' way, or the
// system's.
func (a *app) putFiles(paths []string) error {
	if a.writeFiles != nil {
		return a.writeFiles(paths)
	}
	return writeFiles(paths)
}

// writeText puts text on the clipboard as a copy the panel made, and reports
// whether it went: a copy that did not go says why.
func (a *app) writeText(text string) bool {
	if err := a.textWriter()(text); err != nil {
		a.say(locales.CopyFailed(err.Error()))
		a.invalidate()
		return false
	}
	a.copied = text
	a.copiedAt = time.Now()
	return true
}

// copyText copies text, as a row's button made it from the chosen copy: a
// colour written another way, JSON laid out another way, the paths of files.
func (a *app) copyText(text string) {
	if a.writeText(text) {
		a.afterCopy(false)
		a.invalidate()
	}
}

// afterCopy says what a copy does next: the sound the settings ask for, then
// the paste, or the panel left open or put away as its settings say.
func (a *app) afterCopy(paste bool) {
	if a.store.CopySound {
		a.ring()
	}
	if paste {
		if err := a.paste(); err != nil {
			// The copy stands, and the panel stays to say what happened to
			// the paste, for a moment, as the rest of what it did: a toast
			// on a panel that closed behind the copy would be read by
			// nobody. Without the permission it offers the way to it.
			msg := locales.CopiedNotPasted(err.Error())
			if err.Error() == locales.PasteNeedsAccess() {
				a.toasts = append(a.toasts, toastMsg{text: msg, action: locales.GrantAccess(), run: a.askForAccess})
				a.invalidate()
			} else {
				a.say(msg)
			}
		}
		return
	}
	if a.store.KeepOpen || a.pinned {
		// The row says it was copied, where the press was: a toast at the
		// panel's foot is read by looking away from the row the eye is on,
		// and says the same thing every time it copies.
		return
	}
	a.hide()
}

// paste puts the panel away and types ⌘V into the app that has the keys again,
// which is the one the panel was opened over.
func (a *app) paste() error {
	if a.pasteTo == nil {
		if err := canPaste(); err != nil {
			return err
		}
	}
	a.hide()
	a.lendPasteKey()
	if a.pasteTo != nil {
		return a.pasteTo()
	}
	return pasteCommandV()
}

// copyEcho is how long after a copy of its own the app takes a change of the
// clipboard to be that copy, and not one the user made elsewhere.
const copyEcho = 500 * time.Millisecond

// ring plays what tells the user a copy was made.
func (a *app) ring() {
	if a.ringFn != nil {
		a.ringFn()
		return
	}
	beep()
}

// recorded rings for a copy taken into the history from elsewhere: the user
// pressed ⌘C in another app, and the app has it now. A copy the app made
// itself rang as it was made, and does not ring twice.
func (a *app) recorded() {
	if !a.store.CopySound || time.Since(a.copiedAt) < copyEcho {
		return
	}
	a.ring()
}
