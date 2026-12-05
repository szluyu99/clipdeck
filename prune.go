package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Pruning the pictures is a listing of the images folder and a stat of every
// file in it, and a copy arrives while the panel draws: a thousand pictures is
// a thousand of them for one copy. So what is still used is read on the main
// thread — it is the store, which is the main thread's — and the folder is
// walked beside it, with nothing but the names it was given.
//
// Prunings do not queue. One asked for while one is on its way is dropped: the
// one on its way deletes what was unused when it started, and the next copy
// asks again.
type imagePruner struct {
	mu     sync.Mutex
	busy   bool
	asked  bool // a prune was asked for while one was on its way
	used   map[string]bool
	dir    string
	onDone func([]string) // forgets what the frame had decoded of what went
}

// prune deletes the pictures nothing refers to, beside the main thread.
func (a *app) pruneImages() {
	used := usedImages(a.store)
	// A row the last delete took can come back with its picture.
	if a.undo != nil && a.undo.x.Image != "" {
		used[a.undo.x.Image] = true
	}
	// So can the copies the menu's clearing took, while it can be undone.
	if a.cleared != nil {
		for _, x := range a.cleared.rows {
			if x.Image != "" {
				used[x.Image] = true
			}
		}
	}
	if a.inlineThumbs {
		// The tests' way: the folder is as the test left it when it looks.
		pruneImagesAt(filepath.Join(filepath.Dir(a.path), "images"), used)
		a.forgetGone(used)
		return
	}
	a.pruner.mu.Lock()
	a.pruner.used, a.pruner.dir = used, filepath.Join(filepath.Dir(a.path), "images")
	a.pruner.onDone = a.forgetGoneAfterPrune
	if a.pruner.busy {
		a.pruner.asked = true
		a.pruner.mu.Unlock()
		return
	}
	a.pruner.busy = true
	a.pruner.mu.Unlock()
	go a.pruneAside()
}

// pruneAside walks the folder for what is not used, once, and comes back for
// the names it deleted.
func (a *app) pruneAside() {
	for {
		a.pruner.mu.Lock()
		used, dir, onDone := a.pruner.used, a.pruner.dir, a.pruner.onDone
		a.pruner.asked = false
		a.pruner.mu.Unlock()

		gone := pruneImagesAt(dir, used)

		a.pruner.mu.Lock()
		a.pruner.busy = false
		again := a.pruner.asked
		a.pruner.busy = again
		a.pruner.mu.Unlock()
		a.main(func() {
			onDone(gone) // the decoded copies of what went go too
			a.invalidate()
		})
		if !again {
			return
		}
	}
}

// forgetGone is forgetGoneAfterPrune for a prune done on the caller's thread.
func (a *app) forgetGone(used map[string]bool) {
	gone := make([]string, 0, len(a.thumbs))
	for name := range a.thumbs {
		if !used[name] {
			gone = append(gone, name)
		}
	}
	a.forgetGoneAfterPrune(gone)
}

// forgetGoneAfterPrune drops what the frame had decoded of the pictures that
// went: their names are gone from the store, so nothing asks for them again.
func (a *app) forgetGoneAfterPrune(gone []string) {
	for _, name := range gone {
		delete(a.thumbs, name)
		delete(a.pictures, name)
	}
}

// pruneImagesAt deletes every file of dir that used does not refer to, and
// reports the pictures it took away.
//
// It is free of the app, so that it can run on a goroutine of its own: it reads
// the folder and what it was told is used, and nothing else.
func pruneImagesAt(dir string, used map[string]bool) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	gone := make([]string, 0, len(entries))
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), smallSuffix)
		if used[name] {
			continue
		}
		if os.Remove(filepath.Join(dir, e.Name())) == nil {
			// A picture and its small copy are both read here, and both are
			// gone by the time the second of them is asked about.
			if name != "" && !slices.Contains(gone, name) {
				gone = append(gone, name)
			}
		}
	}
	return gone
}
