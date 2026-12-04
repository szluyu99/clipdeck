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
func (a *app) setHotkey(acc string) error { return a.setSlotHotkey(slotPanel, acc) }

// setSlotHotkey has the system give acc to a hotkey of the app, the one it had
// before let go; acc empty lets the hotkey go and takes none. The one in place
// stays when the system does not let the app have acc.
func (a *app) setSlotHotkey(s hotkeySlot, acc string) error {
	old := s.get(a.store)
	run := s.run(a)
	if acc != "" && !mygo.GlobalShortcut.IsRegistered(acc) {
		if err := mygo.GlobalShortcut.Register(acc, run); err != nil {
			// A registration of ours may still hold the keys under a name of
			// its own: take everything away and ask once more, then put the
			// other slot's keys, and this one's old ones on a refusal, back.
			mygo.GlobalShortcut.UnregisterAll()
			again := mygo.GlobalShortcut.Register(acc, run)
			other := hotkeySlot(1 - int(s))
			if o := other.get(a.store); o != "" {
				if e := mygo.GlobalShortcut.Register(o, other.run(a)); e != nil {
					log.Printf("hotkey %s: %v", o, e)
				}
			}
			if again != nil {
				if old != "" {
					if e := mygo.GlobalShortcut.Register(old, run); e != nil {
						log.Printf("hotkey %s: %v", old, e)
					}
				}
				return again
			}
		}
	}
	if old != "" && normAccel(acc) != normAccel(old) {
		mygo.GlobalShortcut.Unregister(old)
	}
	s.set(&a.store, storedHotkey(acc))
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
		// The button says to click again; nothing else need.
		a.confirmClear = true
		a.invalidate()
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
	a.toastSettings(locales.ClearedHistory(n))
}

// save writes the store, after a change to it.
//
// The version counts the changes at once, so that a frame made before the file
// is written still knows the rows are new; the writing itself is handed to the
// storeWriter, which marshals and writes it beside the main thread. A copy
// arrives while the panel draws, and a history of two thousand copies is
// megabytes to marshal: see storewrite.go.
func (a *app) save() {
	a.version++
	a.saves.put(a.path, a.store)
}

// saved waits for the store to be in its file. Tests read the file back, and a
// quit does not outlive its last save.
func (a *app) saved() { a.saves.wait() }

// invalidate asks for a frame, from any goroutine: the store is written and the
// small copies of pictures are made beside the main thread, and each of them
// ends by asking for the frame that shows what it did.
func (a *app) invalidate() {
	if c := a.ctx.Load(); c != nil {
		c.Invalidate()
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

// waitStore waits for the store to be in its file, and says where that is.
func (a *app) waitStore() string {
	a.saved()
	return a.path
}
