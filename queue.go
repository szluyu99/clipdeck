package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A paste queue pastes the rows chosen, one for each ⌘V, in the order they
// were chosen: a form filled in field by field, a column of a table typed in
// row by row, without going back to the panel between them.
//
// While it runs, ⌘V is the app's, everywhere: each press puts the next row on
// the clipboard and types the ⌘V on to the app in front. It gives ⌘V back as
// soon as the last row is pasted, when it is stopped — from the menu bar, or
// the panel — and after a while without a paste, so that a queue forgotten
// does not keep a key that every app needs.

// pasteKey is the key a queue takes: the system's paste.
const pasteKey = "CmdOrCtrl+V"

// queueIdle is how long a queue waits for its next paste before it gives ⌘V
// back.
const queueIdle = 5 * time.Minute

// queueRearm is how long after a paste ⌘V is the app's again: the ⌘V it types
// on is still on its way to the app in front, and the key taken again before
// it arrives would take it back.
const queueRearm = 200 * time.Millisecond

// pasteQueue is a queue running: the rows to paste, and how many are pasted.
type pasteQueue struct {
	rows []Snippet
	done int
	last time.Time // the last paste, or the start, for the idle limit
}

// queueing reports whether a queue runs.
func (a *app) queueing() bool { return a.queue != nil }

// startQueue starts pasting the rows chosen for a merge, one for each ⌘V, and
// puts the panel away for the app they go to.
func (a *app) startQueue() {
	if !a.merging() || a.queueing() {
		return
	}
	if a.pasteTo == nil {
		if err := canPaste(); err != nil {
			a.toasts = append(a.toasts, toastMsg{text: locales.QueueNeedsAccess(), action: locales.GrantAccess(), run: a.askForAccess})
			a.invalidate()
			return
		}
	}
	byID := a.mergeItems()
	var rows []Snippet
	for _, id := range a.merge {
		// A row with nothing to paste would be a ⌘V that pastes nothing.
		if x, ok := byID[id]; ok {
			if t, _ := mergeText(x); strings.TrimSpace(t) != "" || len(x.Files) > 0 {
				rows = append(rows, x)
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	if err := a.takePasteKey(); err != nil {
		a.say(locales.QueueNoKey(err.Error()))
		a.invalidate()
		return
	}
	a.queue = &pasteQueue{rows: rows, last: time.Now()}
	a.merge = nil
	a.watchQueueIdle()
	a.queueChanged()
	a.hide()
}

// pasteNext pastes the next row of the queue: the ⌘V the queue took. A ⌘V
// in the panel itself, into its search field, is the field's.
func (a *app) pasteNext() {
	q := a.queue
	if q == nil {
		return
	}
	a.givePasteKey()
	if a.panelFocused() {
		a.typePaste()
		a.rearm(q)
		return
	}
	x := q.rows[q.done]
	if err := a.writeRow(x); err != nil {
		a.stopQueue()
		a.say(locales.CopyFailed(err.Error()))
		return
	}
	if err := a.typePaste(); err != nil {
		// Without the permission the ⌘V is not typed: the row stays the
		// next one, and the queue says why it stops.
		a.stopQueue()
		a.say(locales.CopiedNotPasted(err.Error()))
		return
	}
	q.done++
	q.last = time.Now()
	if q.done == len(q.rows) {
		a.queue = nil
		a.flashRecorded()
		a.queueChanged()
		return
	}
	a.rearm(q)
	a.queueChanged()
}

// writeRow puts x on the clipboard as the panel's copy does: files as files,
// text as plain text.
func (a *app) writeRow(x Snippet) error {
	var err error
	if len(x.Files) > 0 {
		if err = errFilesGone(x.Files); err == nil {
			err = a.putFiles(x.Files)
		}
	} else {
		text, _ := mergeText(x)
		if a.store.AutoSpace && a.spaceable(x) {
			text = spaceCJK(text)
		}
		err = a.textWriter()(text)
		if err == nil && text != x.Body {
			// Spaced, the copy heard back is this row, not a new one.
			a.echo = echoOf{text: text, id: x.ID}
		}
	}
	if err == nil {
		// Heard back from the clipboard, the row is a copy of the panel's,
		// not counted as one made again.
		a.copiedAt = time.Now()
	}
	return err
}

// typePaste types ⌘V into the app in front.
func (a *app) typePaste() error {
	if a.pasteTo != nil {
		return a.pasteTo()
	}
	return pasteCommandV()
}

// rearm takes ⌘V again for the queue q once the ⌘V just typed is on its
// way, unless q has ended since: a queue stopped and another started in
// that time has the key already.
func (a *app) rearm(q *pasteQueue) {
	a.after(queueRearm, func() {
		if a.queue == q {
			a.retakePasteKey()
		}
	})
}

// lendPasteKey lets the panel's own paste have ⌘V while a queue runs, so
// that the ⌘V it types is the app's paste and not the queue's next row.
func (a *app) lendPasteKey() {
	if q := a.queue; q != nil {
		a.givePasteKey()
		a.rearm(q)
	}
}

// stopQueue stops the queue, the rows left not pasted, and gives ⌘V back.
func (a *app) stopQueue() {
	if a.queue == nil {
		return
	}
	a.queue = nil
	a.givePasteKey()
	a.queueChanged()
}

// watchQueueIdle stops the queue once it has waited queueIdle for a paste.
func (a *app) watchQueueIdle() {
	q := a.queue
	a.after(queueIdle, func() { a.checkQueueIdle(q) })
}

// checkQueueIdle stops q if its last paste is queueIdle ago, and looks again
// when that will be otherwise.
func (a *app) checkQueueIdle(q *pasteQueue) {
	if a.queue != q {
		return
	}
	if wait := queueIdle - time.Since(q.last); wait > 0 {
		a.after(wait, func() { a.checkQueueIdle(q) })
		return
	}
	a.stopQueue()
}

// takePasteKey makes ⌘V the queue's.
func (a *app) takePasteKey() error {
	if a.keys.register != nil {
		return a.keys.register(pasteKey, a.pasteNext)
	}
	return mygo.GlobalShortcut.Register(pasteKey, a.pasteNext)
}

// retakePasteKey takes ⌘V again after a paste, while the queue still runs.
func (a *app) retakePasteKey() {
	if a.queue == nil {
		return
	}
	if err := a.takePasteKey(); err != nil {
		a.stopQueue()
		a.say(locales.QueueNoKey(err.Error()))
	}
}

// givePasteKey gives ⌘V back to the apps.
func (a *app) givePasteKey() {
	if a.keys.unregister != nil {
		a.keys.unregister(pasteKey)
		return
	}
	mygo.GlobalShortcut.Unregister(pasteKey)
}

// shortcutHooks are the tests' global shortcuts: nil fields are the system's.
type shortcutHooks struct {
	register   func(acc string, fn func()) error
	unregister func(acc string)
}

// panelFocused reports whether the panel is up, and a ⌘V is typed into its
// search field: a panel floating over the other apps is never their focused
// window, so being up is what says the keys are its.
func (a *app) panelFocused() bool {
	return a.win != nil && a.win.IsVisible()
}

// queueChanged shows the queue, or its end, in the menu bar and the panel.
func (a *app) queueChanged() {
	a.syncMenuBar()
	a.resizePanel()
	a.invalidate()
}

// queueTitle is what the menu bar says beside its icon while a queue runs:
// how many of the rows are pasted.
func (a *app) queueTitle() string {
	if a.queue == nil {
		return ""
	}
	return locales.QueueProgress(a.queue.done, len(a.queue.rows))
}

// queueMenu is the menu bar's way to stop a queue.
func (a *app) queueMenu() []*mygo.MenuItem {
	if a.queue == nil {
		return nil
	}
	return []*mygo.MenuItem{{
		Label:    locales.QueueStop(),
		Subtitle: locales.QueueStatus(a.queue.done, len(a.queue.rows)),
		Click:    func(*mygo.MenuItem, *mygo.Window) { a.stopQueue() },
	}, mygo.Separator()}
}

// queueBarHeight is what the line saying a queue runs adds to the panel.
const queueBarHeight = 36

// queueBar says, over the rows, that a queue runs and how far it is, with the
// way to stop it: ⌘V in other apps is the queue's until then.
func (a *app) queueBar(c *ui.Context, t *ui.Theme) {
	q := a.queue
	if q == nil {
		return
	}
	ui.Row(c).Height(queueBarHeight-6).Padding(0, 10).Gap(8).AlignItems(ui.Center).Radius(8).
		Background(t.Accent.Alpha(.1)).Shrink(0).Children(func() {
		ui.Text(c, locales.QueueStatus(q.done, len(q.rows))).FontSize(12).TextColor(t.Text).MaxLines(1).Grow(1).Shrink(1).MinWidth(0)
		if ui.Button(c, locales.QueueStop()).KeepFocus().Shrink(0).Clicked() {
			a.later(a.stopQueue)
		}
	})
}
