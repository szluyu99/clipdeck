package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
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
	if w := actsWidth(len(acts)); w < float32(len(acts)*24) {
		t.Fatalf("seven buttons are given %v points", w)
	}
	if actsWidth(0) != actionsWidth || actsWidth(2) != actionsWidth {
		t.Fatal("a row that is not chosen, or has few buttons, changed width")
	}

	// A text row offers its own.
	a.takeCopy("https://example.com", nil)
	a.selected = 0
	a.refresh()
	if got := actKinds(a.rowActs(0, a.rows[0], &said, &ui.Theme{})); !slices.Equal(got, []string{actLink, actPin, actDelete}) {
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
	a.store.setShowsAction(actPreview, false)
	a.store.setShowsAction(actDelete, false)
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
	a.store.setShowsAction(actPreview, true)
	a.store.setShowsAction(actDelete, true)
	if a.store.HiddenActions != nil {
		t.Fatalf("every button shown leaves %q", a.store.HiddenActions)
	}
	// And a backup carries the choice.
	a.store.setShowsAction(actPin, false)
	if back := (Store{}).withSettings(a.store.settings()); !slices.Equal(back.HiddenActions, []string{actPin}) {
		t.Fatalf("the backup brought back %q", back.HiddenActions)
	}
}

// TestTheSettingsChooseTheButtons covers the settings' boxes, one a button,
// every one ticked to begin with.
func TestTheSettingsChooseTheButtons(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 620, 1700)
	tt.Frame()
	name := rowActionName(actCopyPath)
	if err := tt.Click(name); err != nil {
		t.Fatalf("no box for %q: %v", name, err)
	}
	tt.Frame()
	if a.store.showsAction(actCopyPath) {
		t.Fatal("unticking the box left the button showing")
	}
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.store.showsAction(actCopyPath) {
		t.Fatal("ticking the box again left the button hidden")
	}
}
