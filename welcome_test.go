package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestTheFirstLaunchWelcomes covers who is welcomed: a store made at the first
// launch, and not one the app was already using, which has no mark of it.
func TestTheFirstLaunchWelcomes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snippets.json")
	if !loadStore(path).Welcome {
		t.Fatal("the first launch is not welcomed")
	}
	if err := os.WriteFile(path, []byte(`{"snippets":[],"history":[{"ID":"h","Body":"x"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if loadStore(path).Welcome {
		t.Fatal("an app already in use is welcomed again")
	}
}

// TestTheWelcomeSaysTheKeysAndGoesForGood covers the welcome itself: it says
// the keys the panel is called up with, as they are set, and once put away it
// stays away, in the file too.
func TestTheWelcomeSaysTheKeysAndGoesForGood(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	a.store.Welcome = true
	a.store.Hotkey = "CmdOrCtrl+Shift+B"
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, a.panelHeight())
	tt.Frame()
	if !tt.HasText("欢迎使用 ClipDeck") {
		t.Fatalf("the first panel says %q", tt.Texts())
	}
	keys := hotkeyText("CmdOrCtrl+Shift+B")
	found := false
	for _, s := range tt.Texts() {
		if containsFold(s, keys) {
			found = true
		}
	}
	if !found {
		t.Fatalf("the welcome does not say the keys %q: %q", keys, tt.Texts())
	}

	if !tt.HasText("开始使用") {
		t.Fatalf("no way to put the welcome away: %q", tt.Texts())
	}
	tt.Click("开始使用")
	tt.Frame()
	tt.Frame()
	if a.store.Welcome || tt.HasText("欢迎使用 ClipDeck") {
		t.Fatal("the welcome stayed after it was put away")
	}
	a.saved()
	if loadStore(a.path).Welcome {
		t.Fatal("the welcome comes back at the next launch")
	}
}

// TestThePanelIsTallEnoughForTheWelcome covers the height the welcome adds: the
// panel sizes itself, and a welcome counted short pushes the rows, or its own
// buttons, out of the window.
func TestThePanelIsTallEnoughForTheWelcome(t *testing.T) {
	for _, n := range []int{0, 1, 3} {
		a := testApp(t)
		a.store.History = nil
		for i := 0; i < n; i++ {
			a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i), Body: fmt.Sprint("ROW", i), Updated: time.Now()})
		}
		a.store.Welcome = true
		a.refresh()
		h := a.panelHeight()
		tt := ui.NewTester(a.view, panelWidth, h)
		tt.Frame()
		r, ok := tt.Find("开始使用")
		if !ok || r.Y+r.H > float32(h) {
			t.Errorf("%d rows: the welcome's button is at %+v in a panel %d high", n, r, h)
		}
		if n > 0 {
			last, ok := tt.Find(fmt.Sprint("ROW", n-1))
			if !ok || last.Y+last.H > float32(h) {
				t.Errorf("%d rows: the last row is at %+v in a panel %d high", n, last, h)
			}
		}
	}
}
