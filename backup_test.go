package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// backupApp is the app with snippets, a history and settings worth keeping.
func backupApp(t *testing.T) *app {
	t.Helper()
	a := testApp(t)
	a.store.History = []Snippet{{ID: "h1", Body: "a copied password: hunter2", Updated: time.Now()}}
	a.store.Snippets = []Snippet{
		{ID: "s1", Title: "Git status", Body: "git status --short", Updated: time.Now()},
		{ID: "s2", Title: "Deploy", Body: "make deploy", Updated: time.Now()},
	}
	a.store.Hotkey = "Ctrl+V"
	a.store.CopySound = true
	a.store.MaxHistory = 500
	return a
}

// TestTheBackupHoldsTheSnippetsAndTheSettings covers what is written: the
// snippets and the settings, and not the history, which is what was copied
// rather than what the user built.
func TestTheBackupHoldsTheSnippetsAndTheSettings(t *testing.T) {
	a := backupApp(t)
	path := filepath.Join(t.TempDir(), "b.json")
	if err := writeBackup(path, makeBackup(a.store, time.Now(), noPictures)); err != nil {
		t.Fatal(err)
	}
	got, err := readBackup(path)
	if err != nil {
		t.Fatalf("a backup of our own did not read back: %v", err)
	}
	if got.Format != backupFormat || got.Version != backupVersion {
		t.Errorf("the backup says %q %d", got.Format, got.Version)
	}
	if len(got.Snippets) != 2 {
		t.Errorf("%d snippets in the backup, want 2", len(got.Snippets))
	}
	if got.Settings.Hotkey != "Ctrl+V" || !got.Settings.CopySound || got.Settings.MaxHistory != 500 {
		t.Errorf("the settings are %+v", got.Settings)
	}
	// The history is not in the file: a password copied once stays out of it.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "hunter2") {
		t.Error("the history is in the backup")
	}
}

// TestABackupIsRefusedUnlessItIsOne covers a file that is not a backup, one
// from a newer format, and one that is not JSON at all: each says why rather
// than being read as nothing.
func TestABackupIsRefusedUnlessItIsOne(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cases := []struct{ name, body, want string }{
		{"other.json", `{"something":"else"}`, "不是 ClipDeck 的备份"},
		{"newer.json", `{"format":"clipdeck-backup","version":99}`, "更新的版本"},
		{"garbage.json", `not json at all`, "不是 ClipDeck 的备份"},
	}
	for _, c := range cases {
		_, err := readBackup(write(c.name, c.body))
		if err == nil {
			t.Errorf("%s was read as a backup", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s says %q, want %q", c.name, err, c.want)
		}
	}
}

// TestImportAddsSnippetsOnce covers merging: the snippets a copy does not have
// are added, the ones it has are not doubled, and the settings come with them.
func TestImportAddsSnippetsOnce(t *testing.T) {
	a := backupApp(t)
	other := makeBackup(Store{
		Snippets: []Snippet{
			{ID: "s1", Title: "Git status", Body: "git status --short"}, // already here
			{ID: "s9", Title: "Log", Body: "git log --oneline"},         // new
			{ID: "s9", Title: "Log again", Body: "git log --oneline"},   // a duplicate within the backup
		},
		Hotkey:     "Cmd+Shift+K",
		MaxHistory: 200,
	}, time.Now(), noPictures)

	added := mergeBackup(&a.store, other, time.Now(), keepNone)
	if added != 1 {
		t.Errorf("importing added %d snippets, want 1", added)
	}
	if len(a.store.Snippets) != 3 {
		t.Errorf("%d snippets after the import, want 3", len(a.store.Snippets))
	}
	if a.store.Hotkey != "Cmd+Shift+K" || a.store.MaxHistory != 200 {
		t.Errorf("the settings did not come with the snippets: %+v", a.store.settings())
	}
	// The history of this copy is its own: a backup does not carry one.
	if len(a.store.History) != 1 {
		t.Errorf("the import touched the history: %d", len(a.store.History))
	}
	// The snippet that came in has an identifier of this copy's own, so that
	// the list can tell the two apart.
	for _, x := range a.store.Snippets {
		if x.Body == "git log --oneline" && x.ID == "s9" {
			t.Error("the imported snippet kept the identifier of the other copy")
		}
	}
}

// TestExportAndImportSayWhatTheyDid covers the two actions as the user meets
// them: a dialog, a file, and a notice saying what became of it.
func TestExportAndImportSayWhatTheyDid(t *testing.T) {
	a := backupApp(t)
	path := filepath.Join(t.TempDir(), "ClipDeck-2026-01-05.json")
	saved := ""
	a.saveAs = func(title, name string) (string, error) {
		saved = name
		return path, nil
	}
	a.exportBackup()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("no backup was written: %v", err)
	}
	if !strings.HasSuffix(saved, ".json") {
		t.Errorf("the dialog was offered %q", saved)
	}
	if !strings.Contains(a.toasted(), "已导出") {
		t.Errorf("the toast says %q", a.toasted())
	}

	// Importing it into an app that holds nothing gives its two snippets back.
	other := testApp(t)
	other.store.Snippets = nil
	other.refresh()
	other.openAs = func(string) (string, error) { return path, nil }
	other.importBackup()
	if len(other.store.Snippets) != 2 {
		t.Errorf("the import left %d snippets, want 2", len(other.store.Snippets))
	}
	if !strings.Contains(other.toasted(), "已导入") {
		t.Errorf("the toast says %q", other.toasted())
	}
	if got := loadStore(other.waitStore()); len(got.Snippets) != 2 {
		t.Errorf("the import was not saved: %d snippets", len(got.Snippets))
	}
}

// TestTheDialogsBeingPutAwayDoNothing covers the user closing the dialog: no
// file is written, nothing is imported, and no notice complains about it.
func TestTheDialogsBeingPutAwayDoNothing(t *testing.T) {
	a := backupApp(t)
	a.store.Snippets = nil
	a.refresh()
	a.saveAs = func(title, name string) (string, error) { return "", nil }
	a.openAs = func(string) (string, error) { return "", nil }
	a.exportBackup()
	a.importBackup()
	if s := a.toasted(); s != "" {
		t.Errorf("putting the dialog away said %q", s)
	}
	if len(a.store.Snippets) != 0 {
		t.Errorf("putting the dialog away imported %d snippets", len(a.store.Snippets))
	}
}

// TestTheSettingsOfferABackup covers the two rows the settings show.
func TestTheSettingsOfferABackup(t *testing.T) {
	a := testApp(t)
	a.store.SettingsPage = pageBackup
	tt := ui.NewTester(a.settingsView, 800, 1700)
	tt.Frame()
	for _, want := range []string{"备份", "导出备份", "导入备份"} {
		if !tt.HasText(want) {
			t.Errorf("the settings lack %q", want)
		}
	}
}

// TestTheSettingsRunTheirRowsAtOnce covers a click in the settings: what the
// row asks for runs as the frame that heard it ends, not when the panel next
// draws. A hidden panel may never draw, and the user would sit waiting for a
// dialog that is queued behind a window they cannot see.
func TestTheSettingsRunTheirRowsAtOnce(t *testing.T) {
	a := testApp(t)
	asked := 0
	a.saveAs = func(title, name string) (string, error) {
		asked++
		return filepath.Join(t.TempDir(), "out.json"), nil
	}
	a.store.SettingsPage = pageBackup
	tt := ui.NewTester(a.settingsView, 800, 1700)
	tt.Frame()
	if err := tt.Click(locales.ExportButton()); err != nil {
		t.Fatalf("no export button: %v", err)
	}
	tt.Frame()
	if asked != 1 {
		t.Fatalf("the export dialog was asked for %d times in the frame that heard the click, want 1", asked)
	}
	// And nothing is left waiting for another window to draw.
	if len(a.pending) != 0 {
		t.Errorf("%d actions are still queued", len(a.pending))
	}
}

// TestThePanelStillRunsItsRows covers the same for the panel, which is where
// the queue came from: a row's button runs as its frame ends.
func TestThePanelStillRunsItsRows(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyE) // opens the editor, through later
	tt.Frame()
	if a.editing.ID == "" {
		t.Error("the editor did not open")
	}
	if len(a.pending) != 0 {
		t.Errorf("%d actions are still queued", len(a.pending))
	}
}

func noPictures(string) ([]byte, error) { return nil, os.ErrNotExist }
func keepNone([]byte) (string, bool)    { return "", false }

// TestABackupCarriesItsPictures covers a picture snippet taken to another Mac:
// the backup holds the picture, and the copy that imports it saves it and shows
// it, rather than a row naming a file it does not have.
func TestABackupCarriesItsPictures(t *testing.T) {
	from := testApp(t)
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 4))
	img.Set(2, 2, color.RGBA{0, 128, 255, 255})
	png.Encode(&buf, img)
	name, w, h, ok := from.saveImage(buf.Bytes())
	if !ok {
		t.Fatal("the picture was not saved")
	}
	from.store.Snippets = append(from.store.Snippets, Snippet{ID: "pic", Title: "图", Image: name, W: w, H: h, Updated: time.Now()})
	path := filepath.Join(t.TempDir(), "b.json")
	b := makeBackup(from.store, time.Now(), func(n string) ([]byte, error) { return os.ReadFile(from.imagePath(n)) })
	if err := writeBackup(path, b); err != nil {
		t.Fatal(err)
	}

	// Another copy of the app, in another folder: none of the first's files.
	to := testApp(t)
	read, err := readBackup(path)
	if err != nil {
		t.Fatal(err)
	}
	added := mergeBackup(&to.store, read, time.Now(), func(data []byte) (string, bool) {
		n, _, _, ok := to.saveImage(data)
		return n, ok
	})
	var got Snippet
	for _, x := range to.store.Snippets {
		if x.Image != "" {
			got = x
		}
	}
	if added == 0 || got.Image == "" {
		t.Fatalf("the picture snippet was not imported: %d added, %v", added, to.store.Snippets)
	}
	data, err := os.ReadFile(to.imagePath(got.Image))
	if err != nil || !bytes.Equal(data, buf.Bytes()) {
		t.Errorf("the imported picture is not the one exported: %v", err)
	}
	if got.W != 8 || got.H != 4 {
		t.Errorf("the picture's size came as %d×%d", got.W, got.H)
	}

	// A backup that names a picture it does not hold imports no empty row.
	delete(read.Images, name)
	to2 := testApp(t)
	before := len(to2.store.Snippets)
	mergeBackup(&to2.store, read, time.Now(), func([]byte) (string, bool) { return "x.png", true })
	for _, x := range to2.store.Snippets[before:] {
		if x.Image != "" {
			t.Errorf("a picture snippet without its picture was imported: %v", x)
		}
	}
}

// TestABackupCarriesEverySetting covers the settings a backup holds against the
// store's: every field of the store but the history, the snippets and where the
// panel last was is a setting, and a backup that forgot one would restore the
// rest and quietly drop it.
func TestABackupCarriesEverySetting(t *testing.T) {
	// Welcome is not a setting either: it says this store was just made, and
	// a backup restored into an app in use must not welcome it again.
	notSettings := map[string]bool{"Snippets": true, "History": true, "LastX": true, "LastY": true, "HasLast": true, "Welcome": true, "Stats": true, "SettingsPage": true}
	have := map[string]bool{}
	st := reflect.TypeOf(settings{})
	for i := 0; i < st.NumField(); i++ {
		have[st.Field(i).Name] = true
	}
	s := reflect.TypeOf(Store{})
	for i := 0; i < s.NumField(); i++ {
		if n := s.Field(i).Name; !notSettings[n] && !have[n] {
			t.Errorf("the backup does not carry the setting %s", n)
		}
	}
	// And they go both ways.
	in := Store{Theme: "dark", Zoom: 1.15, KeepDays: 30, MaxText: 100000, PreviewChars: 1000, KeepSearch: true, HideDock: true, HideTitle: true}
	out := Store{}.withSettings(in.settings())
	if out.Theme != "dark" || out.Zoom != 1.15 || out.KeepDays != 30 || out.MaxText != 100000 || out.PreviewChars != 1000 || !out.KeepSearch || !out.HideDock || !out.HideTitle {
		t.Errorf("the settings came back as %+v", out)
	}
}

// TestABackupCanCarryTheHistory covers the history in a backup, asked for:
// it is left out by default, carried with its pictures when asked, and merged
// into another history by date, the copies it holds already skipped.
func TestABackupCanCarryTheHistory(t *testing.T) {
	src := filesApp(t)
	name, w, h, ok := src.saveImage(picturePNG(t, 20, 10))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&src.store, name, w, h, 100)
	read := func(n string) ([]byte, error) { return os.ReadFile(src.imagePath(n)) }
	if b := makeBackup(src.store, time.Now(), read); len(b.History) != 0 {
		t.Fatalf("a backup holds %d copies unasked", len(b.History))
	}
	b := makeBackupWith(src.store, time.Now(), read, true)
	if len(b.History) != 4 || b.Images[name] == nil {
		t.Fatalf("the backup holds %d copies, picture %v", len(b.History), b.Images[name] != nil)
	}
	path := filepath.Join(t.TempDir(), "b.json")
	if err := writeBackup(path, b); err != nil {
		t.Fatal(err)
	}
	back, err := readBackup(path)
	if err != nil {
		t.Fatal(err)
	}

	dst := filesApp(t)
	dst.store.History = []Snippet{{ID: "mine", Body: "第二条", Updated: time.Now().Add(time.Hour)}}
	added := mergeHistory(&dst.store, back, func(data []byte) (string, bool) {
		n, _, _, ok := dst.saveImage(data)
		return n, ok
	})
	if added != 3 || len(dst.store.History) != 4 {
		t.Fatalf("merged %d, history %d", added, len(dst.store.History))
	}
	if dst.store.History[0].ID != "mine" {
		t.Errorf("the newest copy is %q, not the one made here an hour on", dst.store.History[0].ID)
	}
	for _, x := range dst.store.History {
		if x.Image != "" {
			if _, err := os.Stat(dst.imagePath(x.Image)); err != nil {
				t.Errorf("the picture did not come: %v", err)
			}
		}
	}
	if mergeHistory(&dst.store, back, func([]byte) (string, bool) { return name, true }) != 0 {
		t.Error("a second import added the copies again")
	}
}
