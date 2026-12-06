package main

import (
	"time"

	"github.com/egoist/mygo"
)

// takeCopy records a copy that has just been made elsewhere: the text or the
// picture read from the clipboard, on the main thread, at the moment it was
// announced.
//
// Nothing slow is done here. Which application is in front is a question macOS
// answers by being asked, in about ten milliseconds and a process of its own,
// and this is the thread that draws: the copy is recorded with no app, and the
// row is given its icon when the answer comes, a few milliseconds later.
func (a *app) takeCopy(text string, image []byte) { a.take(text, image, nil, richText{}) }

// takeRichCopy records a copy of text that came with its formatting.
func (a *app) takeRichCopy(text string, rich richText) { a.take(text, nil, nil, rich.kept()) }

// takeFiles records a copy of files, as the Finder makes one: their paths, and
// nothing of what is in them.
func (a *app) takeFiles(paths []string) { a.take("", nil, paths, richText{}) }

// take records a copy of text, a picture or files, whichever it is given.
func (a *app) take(text string, image []byte, files []string, rich richText) {
	if text == "" && len(image) == 0 && len(files) == 0 {
		return
	}
	// A picture this app put on the clipboard as a file is the picture's row
	// already, not a copy of files to record again.
	if len(files) > 0 && allExported(files) {
		return
	}
	// A text past the limit is left out whole: half a log is not what was
	// copied. It is turned away here, before anything is asked or written.
	if text != "" && a.store.tooLong(text) {
		return
	}
	// With apps not to record, the app in front is the question that decides
	// whether there is a copy at all, and the copy waits for its answer.
	if len(a.store.IgnoredApps) > 0 {
		a.takeOnceKnown(text, image, files, rich)
		return
	}
	a.record(text, image, files, rich, nil)
}

// takeOnceKnown records a copy once the app it was made in is known, unless
// it is an app not to record. The answer is waited for off the main thread,
// and the copy, read already, is recorded on it.
func (a *app) takeOnceKnown(text string, image []byte, files []string, rich richText) {
	decide := func(from Source) {
		if a.store.ignores(from) {
			return
		}
		a.record(text, image, files, rich, &from)
	}
	if a.source != nil {
		// The tests' answer is at hand, and their copies are recorded as
		// they are made.
		decide(a.source())
		return
	}
	go func() {
		asked := make(chan Source, 1)
		go func() { asked <- a.frontApp() }()
		var from Source
		select {
		case from = <-asked:
		case <-time.After(copySourceWait):
			// No answer: the copy is recorded, as one from an app unknown.
		}
		a.main(func() { decide(from) })
	}()
}

// record records a copy that has passed the checks made before anything is
// asked: from is the app it was made in when that is known already, nil when
// it is still to be asked.
func (a *app) record(text string, image []byte, files []string, rich richText, from *Source) {
	// Recording paused, or this copy left out, from the menu bar: after the
	// copies that are turned away anyway, which do not use up the one left
	// out.
	if a.skipCopy() {
		return
	}
	// The panel's own copy of a row, spaced, is that row copied again rather
	// than another copy of nearly the same text.
	if text != "" && a.heardEcho(text) {
		return
	}
	// Which app is in front is asked now, while the copy is the one that was
	// just made: by the time the panel opens, another app is in front of this
	// one, and the icon would be the wrong one. The asking is what is put off,
	// not the copy.
	asked := make(chan Source, 1)
	if from == nil {
		go func() { asked <- a.frontApp() }()
	}

	name, w, h := "", 0, 0
	if text == "" && len(files) == 0 {
		var ok bool
		if name, w, h, ok = a.saveImage(image); !ok {
			return
		}
	}
	// An app known already is the row's from the start.
	var src Source
	if from != nil {
		src = *from
	}
	changed := false
	switch {
	case len(files) > 0:
		changed = addFilesHistoryFrom(&a.store, files, src, a.store.maxHistory())
	case text != "":
		changed = addHistoryFrom(&a.store, text, src, a.store.maxHistory())
	default:
		changed = addImageHistoryFrom(&a.store, name, w, h, src, a.store.maxHistory())
	}
	if !changed {
		return
	}
	// The formatting goes with the row the text is, new or copied again: a
	// text copied again without it keeps what it had.
	if text != "" && !rich.empty() && len(a.store.History) > 0 {
		a.store.History[0].HTML, a.store.History[0].RTF = rich.HTML, rich.RTF
	}
	// Counted as made now: the copy is the newest, at the top. A copy the panel
	// made, heard back from the clipboard, is the same copy used again, and is
	// counted for neither the day nor the row, as it is for no app.
	if len(a.store.History) > 0 && time.Since(a.copiedAt) >= copyEcho {
		a.store.countCopy(&a.store.History[0], time.Now())
	}
	// The copy is the newest one, at the top: it is the row the answer is for.
	id := ""
	if len(a.store.History) > 0 {
		id = a.store.History[0].ID
	}
	// The rows move under the choice — a copy made again goes to the top — and
	// the choice stays with the row it was on.
	chosen := ""
	if a.selected >= 0 && a.selected < len(a.rows) {
		chosen = a.rows[a.selected].ID
	}
	a.save()
	// The copy may have pushed the oldest one out of the history, and its
	// picture with it.
	a.pruneImages()
	if name != "" {
		a.readPictures()
	}
	a.refresh()
	if chosen != "" {
		a.selectID(chosen)
	}
	a.recorded()
	if time.Since(a.copiedAt) >= copyEcho {
		a.flashRecorded()
	}
	a.invalidate()
	if id != "" && from != nil {
		if from.known() && time.Since(a.copiedAt) >= copyEcho {
			a.store.countApp(*from)
		}
	} else if id != "" {
		a.waitSource(id, asked)
	}
}

// main runs fn on the main thread, which is where the store and the rows are.
// Tests have no loop to be sent to and run it where they are: see the field.
func (a *app) main(fn func()) {
	if a.onMain != nil {
		a.onMain(fn)
		return
	}
	mygo.RunOnMain(fn)
}

// frontApp is which application is in front: the app's own answer where it has
// one — the tests', and a copy that says where it came from — and macOS's
// otherwise, which is a process and about ten milliseconds.
func (a *app) frontApp() Source {
	if a.source != nil {
		return a.source()
	}
	return a.sourceOf()
}

// copySourceWait is how long the answer about the app in front is waited for
// once the copy is already recorded. It is a guard, not a measurement: a system
// that has stopped answering leaves the row without its icon and nothing else,
// so nothing waits on it and there is nothing to tune.
const copySourceWait = time.Second

// waitSource gives the copy id the app it came from, when the answer is there.
// The row is drawn again for it, so that the icon appears under a finger that
// has not moved: the copy is already in the list either way.
func (a *app) waitSource(id string, asked <-chan Source) {
	go func() {
		var from Source
		select {
		case from = <-asked:
		case <-time.After(copySourceWait):
			return
		}
		if !from.known() {
			return
		}
		a.main(func() { a.giveSource(id, from) })
	}()
}

// giveSource records from as where the copy id came from, if the user still has
// it: a copy deleted, or trimmed away, before the answer came is left gone.
func (a *app) giveSource(id string, from Source) {
	for i := range a.store.History {
		if a.store.History[i].ID != id {
			continue
		}
		// The app is counted for every copy made in it, a copy made again in
		// the same app as well; not this one, which a copy from the panel is
		// heard as coming from.
		if time.Since(a.copiedAt) >= copyEcho {
			a.store.countApp(from)
		}
		if a.store.History[i].Source == from {
			a.save()
			return
		}
		a.store.History[i].Source = from
		a.save()
		a.refresh()
		a.invalidate()
		return
	}
}
