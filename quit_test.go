package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// TestQuitLetsGoInOrderAndKeepsTheLastCopy walks what ⌘Q does once the quit
// goes ahead: the clipboard is let go before the last save, so no copy comes
// in after it; the keys are let go, for the next instance to have; and the
// copy made just before the quit is in the file when the app is gone.
func TestQuitLetsGoInOrderAndKeepsTheLastCopy(t *testing.T) {
	a := testApp(t)
	a.source = func() Source { return Source{} }
	var did []string
	a.offClipboard = func() { did = append(did, "clipboard") }
	a.unregisterKeys = func() { did = append(did, "keys") }

	a.takeCopy("the last thing copied", nil)
	a.beforeQuit()
	a.willQuit()

	if !slices.Equal(did, []string{"clipboard", "keys"}) {
		t.Fatalf("the quit let go of %q, in that order", did)
	}
	if a.offClipboard != nil {
		t.Error("the clipboard is still heard after the quit")
	}
	b, err := os.ReadFile(a.path)
	if err != nil {
		t.Fatalf("the quit left no store: %v", err)
	}
	var s Store
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.History) == 0 || s.History[0].Body != "the last thing copied" {
		t.Fatalf("the file after the quit begins with %+v", s.History[:min(1, len(s.History))])
	}

	// A second quit, as the menu's Quit after ⌘Q, does not let go twice.
	a.willQuit()
	if len(did) != 3 || did[2] != "keys" {
		t.Fatalf("a second quit did %q", did)
	}
}

// TestTheSettingsCloseOnlyAsTheAppQuits covers the settings' window, which
// hides when it is closed so that it opens again, and must close as the app
// quits: a window that will not close keeps the app from quitting, which made
// ⌘Q do nothing. A quit another listener cancels leaves it hiding again.
func TestTheSettingsCloseOnlyAsTheAppQuits(t *testing.T) {
	a := testApp(t)
	if a.settingsMayClose() {
		t.Fatal("the settings close, and cannot be opened again, before any quit")
	}
	a.beforeQuit()
	if !a.settingsMayClose() {
		t.Fatal("the settings keep the app from quitting")
	}
	a.quitCanceled()
	if a.settingsMayClose() {
		t.Fatal("a quit that was canceled left the settings closing for good")
	}
}

// TestAQuitWithNothingCopiedWritesTheStore covers a quit right after launch:
// nothing was saved yet, and the store the app started with is still written.
func TestAQuitWithNothingCopiedWritesTheStore(t *testing.T) {
	a := testApp(t)
	a.unregisterKeys = func() {}
	a.willQuit()
	if _, err := os.Stat(a.path); err != nil {
		t.Fatalf("a quit with nothing copied wrote no store: %v", err)
	}
}
