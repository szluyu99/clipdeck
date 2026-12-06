package main

import (
	"log"
	"maps"
	"sync"
)

// Saving the store is a marshal of every copy the user made and a write of the
// file: megabytes and milliseconds for a full history, and the panel is
// drawing while it is done, since a copy is recorded as it arrives.
//
// So the store is copied on the main thread — it is the main thread's — and
// the marshalling and the writing happen beside it, on a goroutine of their
// own. A save asked for while one is on its way replaces what was going to be
// written: the file gets the newest store there is, and a burst of copies is
// one write of it.
//
// What is handed over is a snapshot: the caller's slices are copied, so a trim
// or an append on the main thread is not writing into what is being
// marshalled. The Snippets in them are copied by value, and their strings are
// immutable, so a snapshot shares nothing the main thread can change.
type storeWriter struct {
	mu   sync.Mutex
	cond *sync.Cond // tells the goroutine there is a store to write
	path string
	next *Store // the store waiting to be written, if any
	busy bool   // a write is on its way
	dead bool   // the goroutine is to stop; a later put starts another
	live bool   // the goroutine is running, the log open
	db   *storeDB
}

// snapshot copies s so that it can be written while the main thread goes on
// changing the store it came from.
func snapshot(s Store) Store {
	out := s
	out.History = append([]Snippet(nil), s.History...)
	out.Snippets = append([]Snippet(nil), s.Snippets...)
	// The row buttons' map is the main thread's to change as the settings are
	// dragged: the snapshot has its own. Each kind's list is made anew when it
	// changes, never changed in place, so the lists can be shared.
	out.RowButtons = maps.Clone(s.RowButtons)
	out.Stats = s.Stats.clone()
	return out
}

// put saves a copy of s at path, on the writer's own goroutine. The copy is
// made here, on the caller's goroutine, which is the one that owns the store.
func (w *storeWriter) put(path string, s Store) {
	next := snapshot(s)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.path = path
	w.next = &next
	if w.cond == nil {
		w.cond = sync.NewCond(&w.mu)
	}
	if !w.live {
		w.dead, w.live = false, true
		go w.run()
		return
	}
	w.cond.Signal()
}

// wait writes everything put so far, now, and stops: it is what a quit does,
// so that the last copy the user made is in the file before the app is gone.
func (w *storeWriter) wait() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cond == nil {
		return // nothing was ever saved
	}
	for w.busy || w.next != nil {
		w.cond.Broadcast()
		w.cond.Wait()
	}
	w.dead = true
	w.cond.Broadcast()
	// The log is closed before the app goes, or the test's folder.
	for w.live {
		w.cond.Wait()
	}
}

func (w *storeWriter) run() {
	w.mu.Lock()
	for {
		for w.next == nil && !w.dead {
			w.cond.Wait()
		}
		if w.next == nil {
			if w.db != nil {
				w.db.close()
				w.db = nil
			}
			w.live = false
			w.cond.Broadcast()
			w.mu.Unlock()
			return // dead, and nothing left to write
		}
		s, path := *w.next, w.path
		w.next = nil
		w.busy = true
		w.mu.Unlock()
		if err := w.write(path, s); err != nil {
			log.Printf("save: %v", err)
		}
		w.mu.Lock()
		w.busy = false
		w.cond.Broadcast()
	}
}

// write writes s into the log of the store at path, opened the first time
// and kept open: a write is the rows that changed, appended.
func (w *storeWriter) write(path string, s Store) error {
	db := dbPath(path)
	if w.db != nil && w.db.path != db {
		w.db.close()
		w.db = nil
	}
	if w.db == nil {
		d, err := openStoreDB(db)
		if err != nil {
			return err
		}
		w.db = d
	}
	return w.db.write(s)
}
