package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

func actKinds(acts []rowAct) []string {
	var out []string
	for _, r := range acts {
		out = append(out, r.kind)
	}
	return out
}

// TestTheChosenRowShowsEveryButton covers the end of the chosen row, which
// had room for four buttons and left a row of files without most of its own:
// it shows every one it has now, and grows for them.
func TestTheChosenRowShowsEveryButton(t *testing.T) {
	a := filesApp(t)
	p := filepath.Join(t.TempDir(), "report.pdf")
	if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	a.takeFiles([]string{p})
	a.giveSource(a.store.History[0].ID, Source{ID: "com.apple.finder", Name: "Finder"})
	a.iconOf = func(string) []byte { return nil }
	a.selected = 0
	a.refresh()
	said := labels{}
	acts := a.rowActs(0, a.rows[0], &said, &ui.Theme{})
	want := []string{actSource, actOpen, actPreview, actReveal, actCopyPath, actPin, actDelete}
	if got := actKinds(acts); !slices.Equal(got, want) {
		t.Fatalf("the chosen row of files offers %q, want %q", got, want)
	}
	if w := actsWidth(acts); w < float32(len(acts)*24) {
		t.Fatalf("seven buttons are given %v points", w)
	}
	if actsWidth(nil) != actionsWidth || actsWidth(acts[:2]) != actionsWidth {
		t.Fatal("a row that is not chosen, or has few buttons, changed width")
	}
	// A button drawn as a word is given a word's room.
	words := []rowAct{{word: "HEX"}, {word: "RGB"}, {word: "HSL"}, {}, {}}
	if w := actsWidth(words); w < 3*wordActionWidth+2*24 {
		t.Fatalf("three words and two icons are given %v points", w)
	}

	// A text row offers its own.
	a.takeCopy("https://example.com", nil)
	a.selected = 0
	a.refresh()
	if got := actKinds(a.rowActs(0, a.rows[0], &said, &ui.Theme{})); !slices.Equal(got, []string{actLink, actCopyAs, actEditCopy, actPin, actDelete}) {
		t.Fatalf("a link's row offers %q", got)
	}
}

// TestAHiddenButtonKeepsItsKeys covers the settings' choice of buttons: a
// hidden one goes from the row, and its keys still work.
func TestAHiddenButtonKeepsItsKeys(t *testing.T) {
	a := filesApp(t)
	p := filepath.Join(t.TempDir(), "report.pdf")
	if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	a.takeFiles([]string{p})
	var previewed []string
	a.shell = fileShell{preview: func(p string) error { previewed = append(previewed, p); return nil }}
	a.pinned = true
	a.selected = 0
	a.store.setShowsAction(groupFiles, actPreview, false)
	a.store.setShowsAction(groupFiles, actDelete, false)
	a.refresh()
	said := labels{}
	if got := actKinds(a.rowActs(0, a.rows[0], &said, &ui.Theme{})); slices.Contains(got, actPreview) || slices.Contains(got, actDelete) {
		t.Fatalf("hidden buttons still show: %q", got)
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	if len(previewed) != 1 {
		t.Fatalf("⌘L with its button hidden looked at %q", previewed)
	}

	// Shown again, the store is as one that never hid any.
	a.store.setShowsAction(groupFiles, actPreview, true)
	a.store.setShowsAction(groupFiles, actDelete, true)
	if a.store.RowButtons != nil {
		t.Fatalf("every button shown leaves %q", a.store.RowButtons)
	}
	// And a backup carries the choice.
	a.store.setShowsAction(groupText, actPin, false)
	back := (Store{}).withSettings(a.store.settings())
	if back.showsAction(groupText, actPin) || !back.showsAction(groupText, actDelete) {
		t.Fatalf("the backup brought back %q", back.RowButtons)
	}
}

// TestTheButtonsAreInTheOrderGiven covers the order of a kind's buttons: as the
// settings' list is dragged, the chosen row shows them, the move's two kept
// together; a store that never changed them names none.
func TestTheButtonsAreInTheOrderGiven(t *testing.T) {
	var s Store
	if got := s.buttonLayout(groupLink); len(got) != 6 || got[0].kind != actSource || !got[5].shown {
		t.Fatalf("the texts' buttons begin as %+v", got)
	}
	// The delete dragged to the top, before the source.
	s.moveButtons(groupLink, []int{5}, 0)
	var order []string
	for _, b := range s.buttonLayout(groupLink) {
		order = append(order, b.kind)
	}
	if !slices.Equal(order, []string{actDelete, actSource, actLink, actCopyAs, actEditCopy, actPin}) {
		t.Fatalf("after the drag the order is %q", order)
	}
	// Back where it was made, the store names none again.
	s.moveButtons(groupLink, []int{0}, 6)
	if s.RowButtons != nil {
		t.Fatalf("the order put back is still kept: %q", s.RowButtons)
	}
	// A store naming a button that is not one, or one twice, still has each
	// button once, the ones it left out after.
	s.RowButtons = map[string][]string{groupLink: {"pin", "-pin", "nonsense", "-link"}}
	got := s.buttonLayout(groupLink)
	if len(got) != 6 || got[0] != (buttonSlot{actPin, true}) || got[1] != (buttonSlot{actLink, false}) {
		t.Fatalf("a store of odd names is laid out as %+v", got)
	}

	// The row shows them in that order.
	a := testApp(t)
	a.store.RowButtons = map[string][]string{groupSnippet: {actDelete, actEdit, actMove}}
	a.switchTab(tabSnippets)
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: "s2", Title: "two", Body: "two"}, Snippet{ID: "s3", Title: "three", Body: "three"})
	a.refresh()
	a.selected = 1
	said := labels{}
	if got := actKinds(a.rowActs(1, a.rows[1], &said, &ui.Theme{})); !slices.Equal(got, []string{actCopyAs, actDelete, actEdit, actMove, actMove}) {
		t.Fatalf("the middle snippet offers %q", got)
	}
}

// TestTheSettingsChooseTheButtons covers the settings' list of buttons: a kind
// chosen, each button turned off and on by its switch.
func TestTheSettingsChooseTheButtons(t *testing.T) {
	a := testApp(t)
	a.buttonsGroup = slices.Index(actionGroups, groupFiles)
	a.store.SettingsPage = pageButtons
	tt := ui.NewTester(a.settingsView, 800, 1900)
	tt.Frame()
	name := rowActionName(actCopyPath)
	if !tt.HasText("⌥⌘C") {
		t.Fatalf("the files' buttons are not listed with their keys: %q", tt.Texts())
	}
	click := func() {
		t.Helper()
		if err := tt.Click(locales.ShowButton(name)); err != nil {
			t.Fatalf("no switch for %q: %v", name, err)
		}
		tt.Frame()
	}
	click()
	if a.store.showsAction(groupFiles, actCopyPath) {
		t.Fatal("turning the switch off left the button showing")
	}
	click()
	if !a.store.showsAction(groupFiles, actCopyPath) {
		t.Fatal("turning the switch on again left the button hidden")
	}
}

// TestEachKindHasItsOwnButtons covers the buttons chosen by kind: a picture
// has its own, a text has no path to copy, the snippets keep their own move,
// edit and delete, and hiding a button on one kind leaves it on the others.
func TestEachKindHasItsOwnButtons(t *testing.T) {
	a := filesApp(t)
	said := labels{}
	th := &ui.Theme{}
	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	a.refresh()
	if got := actKinds(a.rowActs(0, a.rows[0], &said, th)); !slices.Equal(got, []string{actOpen, actPreview, actCopyFile, actCopyAs, actPin, actDelete}) {
		t.Fatalf("a picture offers %q", got)
	}
	if a.store.showsAction(groupText, actCopyPath) || a.store.showsAction(groupText, actOpen) {
		t.Fatal("a text is offered a path to copy, or a file to open")
	}

	// Hidden on pictures, the pin stays on texts.
	a.store.setShowsAction(groupImage, actPin, false)
	if got := actKinds(a.rowActs(0, a.rows[0], &said, th)); slices.Contains(got, actPin) {
		t.Fatalf("the pin hidden on pictures still shows: %q", got)
	}
	a.takeCopy("a line", nil)
	a.refresh()
	if got := actKinds(a.rowActs(0, a.rows[0], &said, th)); !slices.Contains(got, actPin) {
		t.Fatalf("the pin hidden on pictures went from texts too: %q", got)
	}

	// A snippet has the snippets' buttons, and none of the history's.
	a.switchTab(tabSnippets)
	a.selected = 0
	// The one snippet there is has nowhere to move; its text, the forms it can
	// be copied as.
	if got := actKinds(a.rowActs(0, a.rows[0], &said, th)); !slices.Equal(got, []string{actCopyAs, actEdit, actDelete}) {
		t.Fatalf("the one snippet offers %q", got)
	}
	a.store.setShowsAction(groupSnippet, actEdit, false)
	if got := actKinds(a.rowActs(0, a.rows[0], &said, th)); slices.Contains(got, actEdit) {
		t.Fatalf("the edit hidden on snippets still shows: %q", got)
	}
}

// TestAPictureIsLookedAt covers ⌘L on a picture, Quick Look as for files.
func TestAPictureIsLookedAt(t *testing.T) {
	a := filesApp(t)
	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	var looked []string
	a.shell = fileShell{preview: func(p string) error { looked = append(looked, p); return nil }}
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	if !slices.Equal(looked, []string{a.imagePath(name)}) {
		t.Fatalf("⌘L on a picture looked at %q", looked)
	}
}

// TestAPictureIsCopiedAsAFile covers ⌥⏎ on a picture: a PNG named for when it
// was copied goes on the clipboard as a file, and the app hearing its own copy
// of it does not record a row of files for it.
func TestAPictureIsCopiedAsAFile(t *testing.T) {
	a := filesApp(t)
	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	var wrote []string
	a.writeFiles = func(p []string) error { wrote = p; return nil }
	a.pinned = true
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyEnter)
	tt.Frame()
	if len(wrote) != 1 || filepath.Ext(wrote[0]) != ".png" || !strings.Contains(filepath.Base(wrote[0]), "ClipDeck 图片") {
		t.Fatalf("⌥⏎ on a picture wrote %q", wrote)
	}
	t.Cleanup(func() { os.Remove(wrote[0]) })
	got, err := os.ReadFile(wrote[0])
	want, _ := os.ReadFile(a.imagePath(name))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the file is not the picture: %v", err)
	}
	before := len(a.store.History)
	a.takeFiles(wrote)
	if len(a.store.History) != before {
		t.Fatal("the app recorded its own picture's file as a copy of files")
	}
}
