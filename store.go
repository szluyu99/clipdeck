package main

import (
	"github.com/egoist/mygo"
	"github.com/szluyu99/clipdeck/locales"
	"log"
)

// setHotkey asks the system for the keys of acc in place of the ones in
// place. The new ones are asked for first, so that a refusal leaves the old
// ones working, and keys the app already holds under another name are not
// asked for twice, which the system refuses.
func (a *app) setHotkey(acc string) error {
	old := a.store.hotkey()
	if !mygo.GlobalShortcut.IsRegistered(acc) {
		if err := mygo.GlobalShortcut.Register(acc, a.toggle); err != nil {
			// A registration of ours may still hold the keys under a name of
			// its own: take everything away and ask once more.
			mygo.GlobalShortcut.UnregisterAll()
			if again := mygo.GlobalShortcut.Register(acc, a.toggle); again != nil {
				if e := mygo.GlobalShortcut.Register(old, a.toggle); e != nil {
					log.Printf("hotkey %s: %v", old, e)
				}
				return again
			}
		}
	}
	if normAccel(acc) != normAccel(old) {
		mygo.GlobalShortcut.Unregister(old)
	}
	a.store.Hotkey = storedHotkey(acc)
	return nil
}

// maxHistoryChoiceValue is the length the settings show as chosen: the default
// is the default's choice, and a length they do not offer reads as it too.
func (a *app) maxHistoryChoiceValue() int {
	if a.store.MaxHistory == 0 {
		return defaultMaxHistory
	}
	return a.store.MaxHistory
}

// setMaxHistory keeps n copies in the history, dropping the oldest past it.
func (a *app) setMaxHistory(n int) {
	a.store.MaxHistory = n
	if n == defaultMaxHistory {
		a.store.MaxHistory = 0
	}
	trimHistory(&a.store, a.store.maxHistory())
	a.pruneImages()
}

// clearHistory empties the clipboard history, the snippets staying. The
// first click asks, the second clears.
func (a *app) clearHistory() {
	if !a.confirmClear {
		a.confirmClear = true
		a.notice = locales.ClearConfirmNotice()
		return
	}
	kept := pinnedOnly(a.store.History)
	n := len(a.store.History) - len(kept)
	a.store.History = kept
	a.confirmClear = false
	a.hideCard()
	a.save()
	a.pruneImages()
	a.refresh()
	a.resizePanel()
	a.notice = locales.ClearedHistory(n)
	a.invalidate()
}

// save writes the store, after a change to it.
func (a *app) save() {
	a.version++
	if err := saveStore(a.path, a.store); err != nil {
		log.Printf("save: %v", err)
	}
}

func (a *app) invalidate() {
	if a.ctx != nil {
		a.ctx.Invalidate()
	}
}

// later runs fn once the frame that heard the click is built: what a row's
// buttons do changes the rows, which the list is still building when it hears
// the click.
//
// A frame runs what it was given as it ends, whichever window drew it: the
// panel and the settings both say their rows this way, and one that forgot
// would hold its row's work until the other window drew.
func (a *app) later(fn func()) { a.pending = append(a.pending, fn) }

func (a *app) flush() {
	if len(a.pending) > 0 {
		a.frozen = true
	}
	for len(a.pending) > 0 {
		fns := a.pending
		a.pending = nil
		for _, fn := range fns {
			fn()
		}
	}
}

// selectID chooses the row showing item id, if one does.
func (a *app) selectID(id string) bool {
	for i, x := range a.rows {
		if x.ID == id {
			a.selected = i
			return true
		}
	}
	return false
}
