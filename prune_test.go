package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestPruningThePicturesIsNotDoneInTheFrame covers what a copy costs: the
// images folder is listed and every file in it is asked about, which for a
// thousand pictures is a thousand questions for one copy. What is used is read
// on the main thread and the folder is walked beside it.
func TestPruningThePicturesIsNotDoneInTheFrame(t *testing.T) {
	a := testApp(t)
	dir := filepath.Join(filepath.Dir(a.path), "images")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	kept, gone := "used.png", "unused.png"
	for _, n := range []string{kept, kept + smallSuffix, gone, gone + smallSuffix} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.store.History = []Snippet{{ID: "h1", Image: kept}}

	// The tests' way, with the folder as the test leaves it.
	a.inlineThumbs = true
	a.pruneImages()
	for _, n := range []string{kept, kept + smallSuffix} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%q went, and a copy still uses it", n)
		}
	}
	for _, n := range []string{gone, gone + smallSuffix} {
		if _, err := os.Stat(filepath.Join(dir, n)); !os.IsNotExist(err) {
			t.Errorf("%q is still there, and nothing uses it", n)
		}
	}
}

// TestAPruningAsideTakesTheDecodedCopiesWithIt covers the other half of it: the
// pictures deleted beside the frame are forgotten by the frame, so that what it
// had decoded of them does not stay for pictures nothing can ask for.
func TestAPruningAsideTakesTheDecodedCopiesWithIt(t *testing.T) {
	a := testApp(t)
	a.inlineThumbs = false // the walk runs beside the frame, as it does in the app
	a.thumbs, a.pictures = map[string]*ui.Bitmap{}, map[string]*ui.Bitmap{}
	dir := filepath.Join(filepath.Dir(a.path), "images")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	names := []string{"a.png", "b.png"}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		a.thumbs[n] = nil
		a.pictures[n] = nil
	}
	a.store.History = []Snippet{{ID: "h1", Image: names[0]}}

	done := make(chan struct{}, 4)
	a.onMain = func(fn func()) { fn(); done <- struct{}{} }
	a.pruneImages()
	<-done // the walk comes back with what it deleted

	if _, ok := a.thumbs[names[0]]; !ok {
		t.Error("a picture still used was forgotten by the frame")
	}
	if _, ok := a.thumbs[names[1]]; ok {
		t.Error("a picture deleted is still decoded for the frame")
	}
	if _, ok := a.pictures[names[1]]; ok {
		t.Error("a picture deleted is still held whole by the frame")
	}
}

// TestAPruningWhileOneIsOnItsWayIsNotQueued covers the copies arriving faster
// than the folder is walked: one is asked for, not one per copy.
func TestAPruningWhileOneIsOnItsWayIsNotQueued(t *testing.T) {
	a := testApp(t)
	a.inlineThumbs = false // the walk runs beside the frame, as it does in the app
	dir := filepath.Join(filepath.Dir(a.path), "images")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 40; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.png", i)), []byte("x"), 0600)
	}
	a.store.History = nil

	done := make(chan struct{}, 64)
	a.onMain = func(fn func()) { fn(); done <- struct{}{} }
	for i := 0; i < 20; i++ {
		a.pruneImages()
	}
	<-done // the one on its way comes back, and has the folder to itself
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("%d of the forty pictures are still there", len(entries))
	}
	// The frames it asked for are few: one for the walk, and one for a prune
	// asked for while it ran — not one per copy.
	if n := len(done); n > 2 {
		t.Errorf("twenty copies asked for %d prunings", n)
	}
}

// TestAPruneLeavesAPictureSavedSinceItsSnapshot covers a picture copied while
// a prune is on its way: the prune's set of used pictures was taken before,
// and does not name it, but its file is newer than the set and is left.
func TestAPruneLeavesAPictureSavedSinceItsSnapshot(t *testing.T) {
	dir := t.TempDir()
	old, fresh := filepath.Join(dir, "old.png"), filepath.Join(dir, "fresh.png")
	for _, p := range []string{old, fresh} {
		if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Now()
	if err := os.Chtimes(old, at.Add(-time.Hour), at.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(fresh, at.Add(time.Second), at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	gone := pruneImagesBefore(dir, map[string]bool{}, at)
	if _, err := os.Stat(fresh); err != nil || len(gone) != 1 || gone[0] != "old.png" {
		t.Fatalf("the prune took %q and left the new picture: %v", gone, err == nil)
	}
}
