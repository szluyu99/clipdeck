package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// TestTheSettingsArePages covers the sidebar: a page at a time, another chosen
// by a click, and the one chosen kept for the next time they open.
func TestTheSettingsArePages(t *testing.T) {
	a := testApp(t)
	a.store.SettingsPage = ""
	tt := ui.NewTester(a.settingsView, 800, 700)
	tt.Frame()
	if a.settingsPage() != pageStats || !tt.HasText(locales.StatsEmpty()) {
		t.Fatalf("the settings first open on %q: %q", a.settingsPage(), tt.Texts())
	}
	if tt.HasText(locales.RowHotkey()) {
		t.Fatal("the statistics' page shows the general settings too")
	}
	if err := tt.Click(locales.SectionHistory()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.RowMaxHistory()) || tt.HasText(locales.StatsEmpty()) {
		t.Fatalf("the history's page shows %q", tt.Texts())
	}
	a.saved()
	if loadStore(a.path).SettingsPage != pageHistory {
		t.Fatal("the page chosen is not kept for the next time")
	}
}

// TestTheSettingsAreSearched covers the sidebar's search: the settings its
// words find, from every page, under their pages' names; a page found by its
// name whole; the buttons' page by a button's name; and a search that finds
// nothing says so.
func TestTheSettingsAreSearched(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 800, 1400)
	tt.Frame()

	a.settingsQuery = "快捷键"
	tt.Frame()
	for _, want := range []string{locales.RowHotkey(), locales.RowSnippetsHotkey(), locales.SectionGeneral()} {
		if !tt.HasText(want) {
			t.Errorf("a search for 快捷键 lacks %q: %q", want, tt.Texts())
		}
	}
	if tt.HasText(locales.RowLanguage()) || tt.HasText(locales.RowMaxHistory()) {
		t.Errorf("a search for 快捷键 shows settings it did not find: %q", tt.Texts())
	}

	// Words of the detail find the row, wherever its page.
	a.settingsQuery = "辅助功能"
	tt.Frame()
	if !tt.HasText(locales.RowEnterAction()) || !tt.HasText(locales.SectionCopy()) {
		t.Errorf("a search for 辅助功能 shows %q", tt.Texts())
	}

	// A page's name finds the page whole.
	a.settingsQuery = locales.SectionBackup()
	tt.Frame()
	if !tt.HasText(locales.ExportButton()) {
		t.Errorf("a search for the backup's page shows %q", tt.Texts())
	}

	// A button's name finds the buttons' page.
	a.settingsQuery = "复制路径"
	tt.Frame()
	if !tt.HasText(locales.ButtonsPreview()) {
		t.Errorf("a search for 复制路径 does not find the buttons: %q", tt.Texts())
	}

	a.settingsQuery = "没有这种设置"
	tt.Frame()
	if !tt.HasText(locales.SettingsNoMatch("没有这种设置")) {
		t.Errorf("a search that finds nothing says %q", tt.Texts())
	}

	// Choosing a page lets the search go.
	if err := tt.Click(locales.SectionAbout()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settingsQuery != "" || a.settingsPage() != pageAbout {
		t.Fatalf("a page chosen during a search left %q on %q", a.settingsQuery, a.settingsPage())
	}
}

// TestASearchShowsTheKindItFound covers the buttons' page found by a search:
// it shows the kind of row the words name, or the one that has the button.
func TestASearchShowsTheKindItFound(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 800, 1400)
	for query, want := range map[string]string{"json": groupJSON, "复制路径": groupFiles, "HSL": groupColor} {
		a.buttonsGroup = 0
		a.settingsQuery = query
		tt.Frame()
		if got := actionGroups[a.buttonsGroup]; got != want {
			t.Errorf("a search for %q shows the buttons of %s, want %s", query, got, want)
		}
	}
}

// TestAKindChosenDuringASearchStays covers choosing another kind while a
// search showed one: the choice is the user's, until the words change.
func TestAKindChosenDuringASearchStays(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 800, 1400)
	a.settingsQuery = "json"
	tt.Frame()
	a.buttonsGroup = 0 // the user chose the texts
	tt.Frame()
	if a.buttonsGroup != 0 {
		t.Fatalf("the search took the kind back to %s", actionGroups[a.buttonsGroup])
	}
	a.settingsQuery = "hsl"
	tt.Frame()
	if actionGroups[a.buttonsGroup] != groupColor {
		t.Fatalf("new words show %s", actionGroups[a.buttonsGroup])
	}
}
