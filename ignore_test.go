package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

var (
	terminalApp = Source{ID: "com.apple.Terminal", Name: "Terminal", Path: "/T.app"}
	chromeApp   = Source{ID: "com.google.Chrome", Name: "Chrome", Path: "/C.app"}
)

// TestCopiesInAnIgnoredAppAreNotRecorded covers the list: a copy made in an
// app on it stays out of the history, one made elsewhere is recorded with its
// app, and the copy the menu said to leave out is still the next one recorded
// elsewhere, not the one the app's own rule left out anyway.
func TestCopiesInAnIgnoredAppAreNotRecorded(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	a.ignoreApp(terminalApp)
	front := terminalApp
	a.source = func() Source { return front }

	a.ignoreNext = true
	a.takeCopy("export TOKEN=abc", nil)
	if len(a.store.History) != 0 {
		t.Fatalf("a copy in an ignored app was recorded: %v", ids(a.store.History))
	}
	if !a.ignoreNext {
		t.Error("a copy the app's rule left out used up the one the menu left out")
	}

	front = chromeApp
	a.ignoreNext = false
	a.takeCopy("a page", nil)
	if len(a.store.History) != 1 || a.store.History[0].Body != "a page" {
		t.Fatalf("a copy elsewhere was not recorded: %v", ids(a.store.History))
	}
	if a.store.History[0].Source != chromeApp {
		t.Errorf("the copy's app is %+v", a.store.History[0].Source)
	}

	// An app is known by its identifier, whatever it calls itself today.
	front = Source{ID: terminalApp.ID, Name: "终端"}
	a.takeCopy("ls", nil)
	if len(a.store.History) != 1 {
		t.Errorf("Terminal under another name was recorded: %v", ids(a.store.History))
	}

	// Saved, it holds the next time the app starts.
	a.saved()
	if got := loadStore(a.path); !got.ignores(terminalApp) || got.ignores(chromeApp) {
		t.Errorf("the saved list is %+v", got.IgnoredApps)
	}

	a.recordApp(terminalApp)
	front = terminalApp
	a.takeCopy("ls -la", nil)
	if len(a.store.History) != 2 {
		t.Errorf("Terminal taken off the list is still left out: %v", ids(a.store.History))
	}
}

// TestTheFilterBarLeavesTheAppOut covers the way from the panel: the history
// narrowed to one app offers to leave it out, says it did with an undo, and
// then offers to record it again.
func TestTheFilterBarLeavesTheAppOut(t *testing.T) {
	a := sourcedApp(t)
	a.showFrom(terminalAppOf(a))
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	if err := tt.Click(locales.IgnoreThisApp()); err != nil {
		t.Fatalf("no way to leave the app out: %v %q", err, tt.Texts())
	}
	tt.Frame()
	tt.Frame()
	if !a.store.ignores(terminalApp) {
		t.Fatalf("the app is not left out: %+v", a.store.IgnoredApps)
	}
	if !tt.HasText(locales.AppIgnored("Terminal")) {
		t.Errorf("nothing says the app is left out: %q", tt.Texts())
	}
	if len(a.rows) != 2 {
		t.Errorf("the copies the app has are kept: rows %v", ids(a.rows))
	}
	if err := tt.Click(locales.Undo()); err != nil {
		t.Fatalf("no undo: %v %q", err, tt.Texts())
	}
	tt.Frame()
	if a.store.ignores(terminalApp) {
		t.Fatal("the undo did not record the app again")
	}
	tt.Frame()
	if err := tt.Click(locales.IgnoreThisApp()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if err := tt.Click(locales.RecordThisApp()); err != nil {
		t.Fatalf("no way to record the app again: %v %q", err, tt.Texts())
	}
	tt.Frame()
	if a.store.ignores(terminalApp) {
		t.Error("the app is still left out")
	}
}

func terminalAppOf(a *app) Source {
	for _, x := range a.store.History {
		if x.Source.ID == terminalApp.ID {
			return x.Source
		}
	}
	return Source{}
}

// TestTheSettingsListTheAppsNotRecorded covers the settings: the menu offers
// the apps the history has copies of, a row for each app left out takes it
// off, and an app chosen in the dialog is read from its bundle.
func TestTheSettingsListTheAppsNotRecorded(t *testing.T) {
	a := sourcedApp(t)
	a.store.SettingsPage = pageHistory
	tt := ui.NewTester(a.settingsView, 800, 1200)
	tt.Frame()
	if err := tt.Click(locales.IgnoreAppAdd()); err != nil {
		t.Fatalf("no menu of apps: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Terminal"); err != nil {
		t.Fatalf("Terminal is not offered: %v %q", err, tt.Texts())
	}
	tt.Frame()
	tt.Frame()
	if !a.store.ignores(terminalApp) {
		t.Fatalf("Terminal chosen is not left out: %+v", a.store.IgnoredApps)
	}
	if !tt.HasText("com.apple.Terminal") {
		t.Errorf("no row for Terminal: %q", tt.Texts())
	}
	if got := a.appsToIgnore(); len(got) != 1 || got[0].ID != chromeApp.ID {
		t.Errorf("the menu still offers %+v", got)
	}

	if runtime.GOOS == "darwin" {
		bundle := filepath.Join(t.TempDir(), "Bank.app")
		os.MkdirAll(filepath.Join(bundle, "Contents"), 0o755)
		os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.example.bank</string>
<key>CFBundleName</key><string>Bank</string>
</dict></plist>`), 0o644)
		a.chooseApp = func() (string, error) { return bundle, nil }
		if err := tt.Click(locales.IgnoreAppAdd()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click(locales.IgnoreAppOther()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		if !a.store.ignores(Source{ID: "com.example.bank"}) {
			t.Errorf("the app chosen in the dialog is not left out: %+v", a.store.IgnoredApps)
		}
	}

	r, ok := tt.Find("com.apple.Terminal")
	if !ok {
		t.Fatal("no Terminal row")
	}
	tt.ClickAt(800-50, r.Y)
	tt.Frame()
	tt.Frame()
	if a.store.ignores(terminalApp) {
		t.Errorf("removing Terminal left it out still: %+v %q", a.store.IgnoredApps, tt.Texts())
	}
}
