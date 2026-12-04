package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestABuildOfTheSourceIsAnotherApp covers what makes the two ClipDecks able to
// run at once: the name is the key of the single instance lock, the name of the
// menu bar icon and the mark macOS knows the app by, and the store's directory
// is the other half, so that the copies made while the source is tried are not
// the ones the user keeps.
func TestABuildOfTheSourceIsAnotherApp(t *testing.T) {
	name, dir := appIdentity(false)
	if name != "ClipDeck" || dir != "" {
		t.Errorf("the installed app is %q in %q, and should be ClipDeck where the system puts it", name, dir)
	}

	dev, devDir := appIdentity(true)
	if dev == name {
		t.Fatalf("a build of the source is called %q, as the installed app is: one of them would find the other's lock", dev)
	}
	if devDir == "" {
		t.Fatal("a build of the source keeps no store of its own: it would write into the user's")
	}
	if filepath.Base(devDir) != dev {
		t.Errorf("a build of the source keeps its store in %q, which is not under its own name %q", devDir, dev)
	}
	if !strings.HasPrefix(devDir, string(filepath.Separator)) && !filepath.IsAbs(devDir) {
		t.Errorf("the store's directory %q is not a path of its own", devDir)
	}
}

// TestTheTwoOpenOnDifferentKeys covers the last thing the two would fight over:
// the system gives a shortcut to one application, so a fresh build of the
// source starts on keys the installed app does not hold.
func TestTheTwoOpenOnDifferentKeys(t *testing.T) {
	var installed Store
	if installed.hotkey() == devHotkey {
		t.Fatalf("a build of the source and the installed app both open on %q", devHotkey)
	}
	if devHotkey == "" {
		t.Error("a build of the source starts with no shortcut at all")
	}
}
