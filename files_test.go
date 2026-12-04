package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// filesApp is the test app, with no app in front to ask macOS about: the
// copies these tests make come from nowhere.
func filesApp(t *testing.T) *app {
	a := testApp(t)
	a.source = func() Source { return Source{} }
	return a
}

// TestFilesCopiedInTheFinderAreRecorded covers a copy in the Finder, which puts
// the files on the clipboard and no text: it was dropped before, as a copy of
// nothing. It is a row of its own, found by its paths, and copied again the
// same files go to the top rather than in twice.
func TestFilesCopiedInTheFinderAreRecorded(t *testing.T) {
	a := filesApp(t)
	dir := t.TempDir()
	one, two := filepath.Join(dir, "report.pdf"), filepath.Join(dir, "notes.txt")
	before := len(a.store.History)

	a.takeFiles([]string{one})
	if len(a.store.History) != before+1 {
		t.Fatalf("the copy of a file was not recorded: %d rows", len(a.store.History))
	}
	x := a.store.History[0]
	if !slices.Equal(x.Files, []string{one}) || x.Body != one || x.Image != "" {
		t.Fatalf("the copy of a file is %+v", x)
	}

	a.takeFiles([]string{one, two})
	a.takeFiles([]string{one})
	if len(a.store.History) != before+2 {
		t.Fatalf("the same file copied again is a row again: %d rows", len(a.store.History))
	}
	if !slices.Equal(a.store.History[0].Files, []string{one}) {
		t.Fatalf("the file copied again is not the newest: %+v", a.store.History[0])
	}

	// A text that is a file's path is a text, not the file.
	a.takeCopy(one, nil)
	if len(a.store.History) != before+3 || a.store.History[0].Files != nil {
		t.Fatalf("a path copied as text was taken for the file: %+v", a.store.History[0])
	}

	a.refresh()
	a.query = "notes.txt"
	a.refresh()
	if len(a.rows) != 1 || len(a.rows[0].Files) != 2 {
		t.Fatalf("a search by a file's name found %+v", a.rows)
	}
}

// TestAFilesRowShowsTheirNameAndCopiesThemBack covers the row of a copy of
// files, which says their name and folder, and the copy of it, which puts the
// files back on the clipboard, not their paths as text.
func TestAFilesRowShowsTheirNameAndCopiesThemBack(t *testing.T) {
	a := filesApp(t)
	dir := t.TempDir()
	one, two := filepath.Join(dir, "report.pdf"), filepath.Join(dir, "notes.txt")
	for _, p := range []string{one, two} {
		if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.takeFiles([]string{one, two})
	var wrote []string
	a.writeFiles = func(paths []string) error { wrote = paths; return nil }
	a.write = func(text string) error { t.Fatalf("files were copied as text %q", text); return nil }
	a.store.KeepOpen = true
	a.selected = 0
	a.refresh()

	tt := ui.NewTester(a.view, panelWidth, 420)
	if !tt.HasText("report.pdf 等 2 个文件") {
		t.Fatalf("the files' row says %q", tt.Texts())
	}
	if !tt.HasText(filesPlace(a.rows[0])) {
		t.Fatalf("the files' row does not say where they are: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(wrote, []string{one, two}) {
		t.Fatalf("Enter on the files wrote %q", wrote)
	}

	// Kept, they are files among the snippets too.
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	kept := a.store.Snippets[len(a.store.Snippets)-1]
	if !slices.Equal(kept.Files, []string{one, two}) {
		t.Fatalf("⌘S on files kept %+v", kept)
	}
	if keepItem(&a.store, a.store.History[0], kept.Updated) {
		t.Fatal("the same files were kept twice")
	}
}

// TestFilesThatAreGoneAreNotCopied covers a file moved or deleted since it was
// copied: the clipboard would hold a path to nothing, and the paste fail
// somewhere that does not say why. The panel says it instead.
func TestFilesThatAreGoneAreNotCopied(t *testing.T) {
	a := filesApp(t)
	gone := filepath.Join(t.TempDir(), "moved-away.key")
	a.takeFiles([]string{gone})
	a.writeFiles = func([]string) error { t.Fatal("a file that is gone was put on the clipboard"); return nil }
	a.selected = 0
	a.refresh()
	a.copyWith(false)
	if len(a.toasts) == 0 || !strings.Contains(a.toasts[len(a.toasts)-1].text, "moved-away.key") {
		t.Fatalf("the panel does not say which file is gone: %+v", a.toasts)
	}
}

// TestTheTextFilterLeavesFilesOut covers the filter by kind: files hold their
// paths as their Body, but they are not something written.
func TestTheTextFilterLeavesFilesOut(t *testing.T) {
	xs := []Snippet{
		{ID: "t", Body: "a line"},
		{ID: "f", Body: "/tmp/a", Files: []string{"/tmp/a"}},
		{ID: "i", Image: "p.png"},
	}
	got := filterByKind(xs, "", filterText, nil)
	if len(got) != 1 || got[0].ID != "t" {
		t.Fatalf("the texts are %+v", got)
	}
	if hasBothKinds(xs[1:]) {
		t.Fatal("files and a picture were taken for text and pictures")
	}
	if linkOf(Snippet{Body: "https://example.com", Files: []string{"/x"}}) != "" {
		t.Fatal("files were taken for a link")
	}
}
