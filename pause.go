package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The menu bar is where recording is paused — while a password is typed, a
// screen is shared, something private is copied — and where what was copied
// a moment ago is taken back out. Its icon says which it is doing: a pause in
// the clipboard while recording is paused, a tick for a moment when a copy is
// recorded.
//
// A pause is the running app's, not the store's: an app started again
// records, so that a pause forgotten does not quietly lose a day's copies.

// forever is how long "until resumed" pauses for.
var forever = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

// paused reports whether copies are not being recorded.
func (a *app) paused() bool { return time.Now().Before(a.pausedUntil) }

// pauseFor stops recording for d, or until resumed when d is 0.
func (a *app) pauseFor(d time.Duration) {
	a.ignoreNext = false
	if d == 0 {
		a.pausedUntil = forever
	} else {
		until := time.Now().Add(d)
		a.pausedUntil = until
		// The icon goes back when the pause runs out, as recording does.
		a.after(d, func() {
			if a.pausedUntil.Equal(until) {
				a.resume()
			}
		})
	}
	a.pauseChanged()
}

// resume records again.
func (a *app) resume() {
	a.pausedUntil = time.Time{}
	a.pauseChanged()
}

// pauseChanged shows the pause, or its end, in the menu bar and the panel.
func (a *app) pauseChanged() {
	a.syncMenuBar()
	a.resizePanel()
	a.invalidate()
}

// skipCopy reports whether a copy made elsewhere is not to be recorded: one
// made while recording is paused, or the one copy the menu said to leave out,
// which it uses up. A copy of the panel's own, heard back, is not that copy.
func (a *app) skipCopy() bool {
	if a.paused() {
		return true
	}
	if a.ignoreNext && time.Since(a.copiedAt) >= echoWait {
		a.ignoreNext = false
		a.syncMenuBar()
		return true
	}
	return false
}

// pauseBarHeight is what the line saying recording is paused adds to the
// panel.
const pauseBarHeight = 36

// pauseBar says, over the rows, that recording is paused, with the way to
// resume: a copy just made that is not in the list is otherwise a puzzle,
// the menu bar's icon being out of the way of the eye.
func (a *app) pauseBar(c *ui.Context, t *ui.Theme) {
	if !a.paused() {
		return
	}
	said := locales.PausedIndefinitely()
	if !a.pausedUntil.Equal(forever) {
		said = locales.PausedUntil(a.pausedUntil.Local().Format("15:04"))
	}
	ui.Row(c).Height(pauseBarHeight-6).Padding(0, 10).Gap(8).AlignItems(ui.Center).Radius(8).
		Background(t.Warning.Alpha(.12)).Shrink(0).Children(func() {
		ui.Icon(c, pauseIcon).Size(14, 14).TextColor(t.Warning).Shrink(0)
		ui.Text(c, said).FontSize(12).TextColor(t.Text).MaxLines(1).Grow(1).Shrink(1).MinWidth(0)
		if ui.Button(c, locales.ResumeRecording()).KeepFocus().Shrink(0).Clicked() {
			a.later(a.resume)
		}
	})
}

var pauseIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M10 9v6"/><path d="M14 9v6"/></svg>`))

// after runs fn on the main thread once d has passed.
func (a *app) after(d time.Duration, fn func()) {
	if a.afterFn != nil {
		a.afterFn(d, fn)
		return
	}
	time.AfterFunc(d, func() { a.main(fn) })
}

// cleared is what the menu's last clearing of recent copies took, kept a while
// to be put back: the menu has no toast to offer Undo in.
type cleared struct {
	rows []Snippet
	at   time.Time
}

// clearedKeep is how long a clearing can be undone, and the pictures it took
// are kept on disk for.
const clearedKeep = 10 * time.Minute

// clearRecent takes the copies of the last d out of the history — or of today,
// when d is 0 — but the pinned ones, which were pinned to stay.
func (a *app) clearRecent(d time.Duration) {
	now := time.Now()
	since := now.Add(-d)
	if d == 0 {
		y, m, day := now.Date()
		since = time.Date(y, m, day, 0, 0, 0, 0, now.Location())
	}
	var took []Snippet
	a.store.History = slices.DeleteFunc(a.store.History, func(x Snippet) bool {
		if !x.Pinned && !x.Updated.Before(since) {
			took = append(took, x)
			return true
		}
		return false
	})
	if len(took) == 0 {
		return
	}
	a.cleared = &cleared{rows: took, at: now}
	at := now
	a.after(clearedKeep, func() {
		if a.cleared != nil && a.cleared.at.Equal(at) {
			a.cleared = nil
			a.pruneImages()
			a.syncMenuBar()
		}
	})
	a.hideCard()
	a.save()
	a.pruneImages()
	a.refresh()
	a.resizePanel()
	a.syncMenuBar()
	a.invalidate()
}

// undoClear puts back what the last clearing took, each in its place by when
// it was copied.
func (a *app) undoClear() {
	if a.cleared == nil {
		return
	}
	for _, x := range a.cleared.rows {
		// A copy made again since the clearing is a row already, under
		// another ID: it is not put back twice.
		if !slices.ContainsFunc(a.store.History, func(y Snippet) bool { return y.ID == x.ID || sameCopy(x, y) }) {
			a.store.History = append(a.store.History, x)
		}
	}
	slices.SortStableFunc(a.store.History, func(x, y Snippet) int { return y.Updated.Compare(x.Updated) })
	trimHistory(&a.store, a.store.maxHistory())
	a.cleared = nil
	a.save()
	a.refresh()
	a.resizePanel()
	a.syncMenuBar()
	a.invalidate()
}

// sameCopy reports whether x and y hold the same copy: one text, the same
// files, or one picture.
func sameCopy(x, y Snippet) bool {
	switch {
	case x.Image != "" || y.Image != "":
		return x.Image == y.Image
	case len(x.Files) > 0 || len(y.Files) > 0:
		return slices.Equal(x.Files, y.Files)
	}
	return x.Body == y.Body
}

// flashRecorded shows the tick in the menu bar for a moment: a copy was
// recorded, which the app, in the menu bar alone, otherwise does not say.
func (a *app) flashRecorded() {
	if a.tray == nil {
		return
	}
	a.flashes++
	n := a.flashes
	a.setTrayIcon(iconRecorded)
	a.after(trayFlashFor, func() {
		if a.flashes == n {
			a.setTrayIcon(a.trayState())
		}
	})
}

// trayFlashFor is how long the tick shows.
const trayFlashFor = 900 * time.Millisecond

// pauseMenu is the menu bar's items for recording: pausing it, or resuming
// it and when it resumes by itself; leaving out the next copy; and taking
// out what was just copied.
func (a *app) pauseMenu() []*mygo.MenuItem {
	var items []*mygo.MenuItem
	if a.paused() {
		resume := &mygo.MenuItem{Label: locales.ResumeRecording(), Click: func(*mygo.MenuItem, *mygo.Window) { a.resume() }}
		if a.pausedUntil.Equal(forever) {
			resume.Subtitle = locales.PausedIndefinitely()
		} else {
			resume.Subtitle = locales.PausedUntil(a.pausedUntil.Local().Format("15:04"))
		}
		items = append(items, resume)
	} else {
		pause := func(d time.Duration) func(*mygo.MenuItem, *mygo.Window) {
			return func(*mygo.MenuItem, *mygo.Window) { a.pauseFor(d) }
		}
		items = append(items,
			&mygo.MenuItem{Label: locales.PauseRecording(), Submenu: []*mygo.MenuItem{
				{Label: locales.For15Minutes(), Click: pause(15 * time.Minute)},
				{Label: locales.For1Hour(), Click: pause(time.Hour)},
				{Label: locales.UntilResumed(), Click: pause(0)},
			}},
			&mygo.MenuItem{Label: locales.IgnoreNextCopy(), Type: mygo.MenuItemCheckbox, Checked: a.ignoreNext,
				Click: func(it *mygo.MenuItem, _ *mygo.Window) {
					a.ignoreNext = it.Checked
					a.syncMenuBar()
				}})
	}
	clear := func(d time.Duration) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.clearRecent(d) }
	}
	items = append(items, &mygo.MenuItem{Label: locales.ClearRecent(), Submenu: []*mygo.MenuItem{
		{Label: locales.Last15Minutes(), Click: clear(15 * time.Minute)},
		{Label: locales.LastHour(), Click: clear(time.Hour)},
		{Label: locales.Today(), Click: clear(0)},
	}})
	if a.cleared != nil {
		items = append(items, &mygo.MenuItem{Label: locales.UndoClear(len(a.cleared.rows)),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.undoClear() }})
	}
	return items
}
