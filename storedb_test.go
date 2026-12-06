package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// historyOf is a store of n text copies, a minute apart, the newest first.
func historyOf(n int) Store {
	now := time.Now().Truncate(time.Second)
	s := Store{Snippets: []Snippet{{ID: "s1", Title: "t", Body: "b"}}, PositionMode: "top"}
	for i := range n {
		s.History = append(s.History, Snippet{ID: fmt.Sprintf("history-%06d", n-i), Title: "h",
			Body: fmt.Sprintf("copy %d %s", i, strings.Repeat("x", 200)), Updated: now.Add(-time.Duration(i) * time.Minute)})
	}
	return s
}

// TestAStoreOfBeforeIsMovedIntoTheLog covers the first launch of this version:
// the JSON store is read, written into the log, and kept beside it, and the
// next launch reads the log.
func TestAStoreOfBeforeIsMovedIntoTheLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snippets.json")
	old := historyOf(50)
	old.Hotkey = "Cmd+Shift+V"
	if err := os.WriteFile(path, mustJSON(t, old), 0600); err != nil {
		t.Fatal(err)
	}
	s := loadStore(path)
	if len(s.History) != 50 || s.Hotkey != "Cmd+Shift+V" || s.Welcome {
		t.Fatalf("read %d rows, hotkey %q, welcome %v", len(s.History), s.Hotkey, s.Welcome)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("the JSON store is still where it was")
	}
	if _, err := os.Stat(path + jsonBackupExt); err != nil {
		t.Errorf("the JSON store was not kept: %v", err)
	}
	again := loadStore(path)
	if len(again.History) != 50 || again.History[0].ID != old.History[0].ID || again.Hotkey != "Cmd+Shift+V" {
		t.Fatalf("the log read back %d rows, first %q", len(again.History), again.History[0].ID)
	}
}

// TestACopyIsOneRowWritten covers what the log is for: a copy added to a
// history of thousands appends that copy, not the history.
func TestACopyIsOneRowWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snippets.json")
	var w storeWriter
	s := historyOf(3000)
	w.put(path, s)
	w.wait()
	before := fileSize(dbPath(path))
	s.History = append([]Snippet{{ID: "history-new", Body: "one more", Updated: time.Now()}}, s.History...)
	w.put(path, s)
	w.wait()
	if grew := fileSize(dbPath(path)) - before; grew <= 0 || grew > 2048 {
		t.Fatalf("a copy grew the log by %d bytes, from %d", grew, before)
	}
	// Deleting one, and moving one to the top, are as small.
	before = fileSize(dbPath(path))
	s.History = s.History[:len(s.History)-1]
	s.History[5].Updated = time.Now().Add(time.Second)
	w.put(path, s)
	w.wait()
	if grew := fileSize(dbPath(path)) - before; grew <= 0 || grew > 2048 {
		t.Fatalf("a delete and a move grew the log by %d bytes", grew)
	}
	got := loadStore(path)
	if len(got.History) != 3000 || got.History[0].ID != s.History[5].ID {
		t.Fatalf("read back %d rows, first %q", len(got.History), got.History[0].ID)
	}
}

// TestALogCutShortIsReadToWhereItStops covers a crash in the middle of a
// write: the last command, half written, is dropped, and the rest is the store.
func TestALogCutShortIsReadToWhereItStops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snippets.json")
	s := historyOf(20)
	if err := saveStore(path, s); err != nil {
		t.Fatal(err)
	}
	s.History = append([]Snippet{{ID: "history-cut", Body: "half written", Updated: time.Now()}}, s.History...)
	if err := saveStore(path, s); err != nil {
		t.Fatal(err)
	}
	db := dbPath(path)
	os.Truncate(db, fileSize(db)-10)
	got := loadStore(path)
	if len(got.History) != 20 || got.Welcome {
		t.Fatalf("a log cut short read as %d rows, welcome %v", len(got.History), got.Welcome)
	}
}

// TestAnUnreadableLogIsKeptAside covers a log that is not one: it is moved out
// of the way rather than written over, and the JSON store kept from before is
// read in its place.
func TestAnUnreadableLogIsKeptAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snippets.json")
	if err := os.WriteFile(path+jsonBackupExt, mustJSON(t, historyOf(7)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath(path), []byte("*3\r\n$3\r\nset\r\nnot a log at all"), 0600); err != nil {
		t.Fatal(err)
	}
	got := loadStore(path)
	if len(got.History) != 7 {
		t.Fatalf("read %d rows from the kept store", len(got.History))
	}
	aside, _ := filepath.Glob(dbPath(path) + ".broken-*")
	if len(aside) != 1 {
		t.Fatalf("the unreadable log was not kept: %q", aside)
	}
}

// TestACompactedLogIsStillTheOwnersAlone covers the compaction, which writes
// the file anew: it is as private after as before, and holds the same store.
func TestACompactedLogIsStillTheOwnersAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snippets.json")
	d, err := openStoreDB(dbPath(path))
	if err != nil {
		t.Fatal(err)
	}
	s := historyOf(100)
	for i := range 3 * compactEvery {
		s.History[0].Body = fmt.Sprintf("changed %d %s", i, strings.Repeat("y", 8000))
		if err := d.write(s); err != nil {
			t.Fatal(err)
		}
	}
	size := fileSize(dbPath(path))
	d.close()
	if size > 4<<20 {
		t.Errorf("the log of a row changed %d times is %d bytes", 3*compactEvery, size)
	}
	if runtime.GOOS != "windows" {
		if m := modeOf(t, dbPath(path)); m.Perm() != 0600 {
			t.Errorf("the compacted log is %v, not 0600", m.Perm())
		}
	}
	if got := loadStore(path); len(got.History) != 100 || got.History[0].Body != s.History[0].Body {
		t.Fatalf("the compacted log read back %d rows", len(got.History))
	}
}

func mustJSON(t *testing.T, s Store) []byte {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
