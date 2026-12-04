package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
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
	if !tt.HasText("report.pdf 等 2 项") {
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
	got := filterByKind(xs, "", filterText, nil, (&app{}).kindOf)
	if len(got) != 1 || got[0].ID != "t" {
		t.Fatalf("the texts are %+v", got)
	}
	if len(kindsIn(xs[1:], (&app{}).kindOf)) <= 2 {
		t.Fatal("files and a picture are not two kinds to filter by")
	}
	if got := filterByKind(xs, "", filterFiles, nil, (&app{}).kindOf); len(got) != 1 || got[0].ID != "f" {
		t.Fatalf("the files are %+v", got)
	}
	if linkOf(Snippet{Body: "https://example.com", Files: []string{"/x"}}) != "" {
		t.Fatal("files were taken for a link")
	}
}

// TestTheKeysOfARowOfFiles covers what a row of files does besides being
// copied: ⌘O opens each file, ⌘R shows them in the Finder, ⌘L looks at the
// first, ⌥⌘C copies where they are, and the footer says those keys.
func TestTheKeysOfARowOfFiles(t *testing.T) {
	a := filesApp(t)
	dir := t.TempDir()
	one, two := filepath.Join(dir, "report.pdf"), filepath.Join(dir, "notes.txt")
	for _, p := range []string{one, two} {
		if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.takeFiles([]string{one, two})
	var opened, revealed, previewed []string
	a.shell = fileShell{
		open:    func(p string) error { opened = append(opened, p); return nil },
		reveal:  func(p string) { revealed = append(revealed, p) },
		preview: func(p string) error { previewed = append(previewed, p); return nil },
	}
	a.pinned = true // the panel stays, to be pressed again
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText(locales.HintFileKeys()) && !hasTextContaining(tt, "⌘L") {
		t.Fatalf("the footer does not say the keys of files: %q", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	if !slices.Equal(opened, []string{one, two}) {
		t.Fatalf("⌘O opened %q", opened)
	}
	tt.Key(ui.Cmd, ui.KeyR)
	tt.Frame()
	if !slices.Equal(revealed, []string{one}) {
		t.Fatalf("⌘R showed %q", revealed)
	}
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	if !slices.Equal(previewed, []string{one}) {
		t.Fatalf("⌘L looked at %q", previewed)
	}
	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if a.copied != one+"\n"+two {
		t.Fatalf("⌥⌘C copied %q", a.copied)
	}
}

// TestARowOfFilesThatAreGone covers files moved or deleted since they were
// copied: the row says so, opening them says which is gone, and showing them
// shows the folder they were in.
func TestARowOfFilesThatAreGone(t *testing.T) {
	a := filesApp(t)
	dir := t.TempDir()
	gone := filepath.Join(dir, "moved-away.key")
	a.takeFiles([]string{gone})
	var opened, revealed []string
	a.shell = fileShell{
		open:   func(p string) error { opened = append(opened, p); return nil },
		reveal: func(p string) { revealed = append(revealed, p) },
	}
	a.pinned = true
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText("已不在") {
		t.Fatalf("the row of a file that is gone does not say so: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	tt.Frame()
	if len(opened) != 0 || !hasTextContaining(tt, "moved-away.key") {
		t.Fatalf("⌘O on a file that is gone opened %q and said %q", opened, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyR)
	tt.Frame()
	if !slices.Equal(revealed, []string{dir}) {
		t.Fatalf("⌘R on a file that is gone showed %q, not its folder", revealed)
	}
}

func hasTextContaining(tt *ui.Tester, s string) bool {
	for _, x := range tt.Texts() {
		if strings.Contains(x, s) {
			return true
		}
	}
	return false
}

// TestTheFilterOffersTheKindsTheListHas covers the kinds' bar with files among
// them: it offers each kind the list holds and no other, since a kind it does
// not hold is an empty list, and a choice of a kind that went goes with it.
func TestTheFilterOffersTheKindsTheListHas(t *testing.T) {
	a := filesApp(t)
	a.takeFiles([]string{"/tmp/x.pdf"})
	a.refresh()
	if !slices.Equal(a.filterKinds, []int{filterAll, filterText, filterFiles}) {
		t.Fatalf("text and files offer %v", a.filterKinds)
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText("文件") || tt.HasText("图片") {
		t.Fatalf("the bar says %q", tt.Texts())
	}
	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.kind != filterFiles || len(a.rows) != 1 || len(a.rows[0].Files) == 0 {
		t.Fatalf("the files' filter shows %d rows, kind %d", len(a.rows), a.kind)
	}
	// The files deleted, the choice goes with the kind.
	a.remove(a.rows[0].ID)
	if a.kind != filterAll {
		t.Fatalf("the filter stayed on a kind the list no longer has: %d", a.kind)
	}
}

// TestAPictureOpens covers the picture's Open, by its button's key: the PNG
// the history keeps goes to the app the system opens pictures with.
func TestAPictureOpens(t *testing.T) {
	a := filesApp(t)
	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	var opened []string
	a.shell = fileShell{open: func(p string) error { opened = append(opened, p); return nil }}
	a.pinned = true
	a.selected = 0
	a.refresh()
	said := labels{}
	if got := actKinds(a.rowActs(0, a.rows[0], &said, &ui.Theme{})); !slices.Contains(got, actOpen) {
		t.Fatalf("a picture's row offers %q", got)
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	if !slices.Equal(opened, []string{a.imagePath(name)}) {
		t.Fatalf("⌘O on a picture opened %q", opened)
	}
}

// TestARowOfFilesHasTheFindersIcon covers the icon a row of files draws: the
// one the Finder shows for the file, asked once for its path, and the icon of
// its kind for one that is gone. A folder's row opens it in the Finder.
func TestARowOfFilesHasTheFindersIcon(t *testing.T) {
	a := filesApp(t)
	dir := t.TempDir()
	folder := filepath.Join(dir, "Projects")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	var asked []string
	a.iconOf = func(p string) []byte { asked = append(asked, p); return onePixelPNG(t) }
	a.takeFiles([]string{folder})
	a.selected = 0
	a.refresh()
	if !a.folders[a.rows[0].ID] {
		t.Fatal("a folder's row was not taken for a folder")
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(asked, []string{folder}) {
		t.Fatalf("the icons asked for are %q: once, for the folder", asked)
	}
	if !tt.HasText("在访达中打开（⌘O）") {
		t.Fatalf("a folder's row does not offer to open it in the Finder: %q", tt.Texts())
	}
}
