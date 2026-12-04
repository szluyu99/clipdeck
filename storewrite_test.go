package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestTheStoreIsWrittenBesideThePanel covers what the save costs the frame: a
// copy arrives while the panel is drawing, and writing a full history is
// megabytes to marshal. The save is handed over and the caller goes on; the
// file is what it says once the writer has it.
func TestTheStoreIsWrittenBesideThePanel(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "s.json")}
	a.store = Store{PositionMode: "top"}
	for i := 0; i < 300; i++ {
		a.store.History = append(a.store.History, Snippet{
			ID: fmt.Sprintf("h%d", i), Body: strings.Repeat("x", 4000), Updated: time.Now(),
		})
	}

	a.save()
	// The store is with the writer, whether or not it has been written yet: the
	// caller did not wait for the file.
	if p := a.saves.path; p != a.path {
		t.Fatalf("the save went to %q, not %q", p, a.path)
	}
	a.saved()
	got := loadStore(a.path)
	if len(got.History) != 300 {
		t.Errorf("the file holds %d copies, not 300", len(got.History))
	}

	// A change made after the save is not in the file it was written with:
	// what is written is the store as it was, not as it became.
	a.store.History = a.store.History[:3]
	a.save()
	a.saved()
	if got := loadStore(a.path); len(got.History) != 3 {
		t.Errorf("the second save wrote %d copies, not 3", len(got.History))
	}
}

// TestABurstOfCopiesIsOneWrite covers the copies arriving faster than the file
// is written: the one on its way is replaced rather than queued, so what is
// written is the newest store, and a burst is not a queue of writes.
func TestABurstOfCopiesIsOneWrite(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "s.json")}
	a.store = Store{PositionMode: "top"}
	for i := 0; i < 200; i++ {
		a.store.History = append([]Snippet{{ID: fmt.Sprint(i), Body: strings.Repeat("y", 2000), Updated: time.Now()}}, a.store.History...)
		a.save()
	}
	a.saved()
	got := loadStore(a.path)
	if len(got.History) != 200 {
		t.Errorf("the file holds %d copies, not 200", len(got.History))
	}
	if got.History[0].ID != "199" {
		t.Errorf("the newest copy in the file is %q, not the last one made", got.History[0].ID)
	}
}

// TestAQuitWaitsForTheLastSave covers what a quit does: the copy the user made
// a moment before is in the file when the app is gone, not on a goroutine that
// the exit took with it. And a writer that was never asked to save has nothing
// to wait for, which is a quit before anything was copied.
func TestAQuitWaitsForTheLastSave(t *testing.T) {
	var never storeWriter
	never.wait() // no save was ever asked for: it returns

	a := &app{path: filepath.Join(t.TempDir(), "s.json")}
	a.store = Store{PositionMode: "top", History: []Snippet{{ID: "last", Body: "the last thing copied"}}}
	a.save()
	a.saved() // what OnWillQuit does
	got := loadStore(a.path)
	if len(got.History) != 1 || got.History[0].Body != "the last thing copied" {
		t.Errorf("the file after the quit holds %+v", got.History)
	}
}

// TestASnapshotSharesNoMapWithTheStore covers the store written beside the
// main thread: what the main thread changes in place after a save — the row
// buttons, as the settings are dragged — is not what is being written.
func TestASnapshotSharesNoMapWithTheStore(t *testing.T) {
	var s Store
	s.setShowsAction(groupText, actPin, false)
	snap := snapshot(s)
	s.setShowsAction(groupText, actDelete, false)
	if len(snap.RowButtons[groupText]) != len(groupActions[groupText]) || !slices.Contains(snap.RowButtons[groupText], "-pin") || slices.Contains(snap.RowButtons[groupText], "-delete") {
		t.Fatalf("the snapshot changed with the store: %q", snap.RowButtons)
	}
}
