package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestTheRowSaysItWasCopied covers the answer a copy gets on a panel that
// stays open: the row says so where its actions were, for a moment, and
// nothing is said at the panel's foot.
func TestTheRowSaysItWasCopied(t *testing.T) {
	a := testApp(t)
	a.store.KeepOpen = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	a.selected = 1
	id := a.rows[1].ID

	a.copy()
	tt.Frame()
	if a.flashID != id {
		t.Fatalf("the row copied is %q, the one that says so %q", id, a.flashID)
	}
	if said := a.toasted(); said != "" {
		t.Errorf("the copy also said %q at the panel's foot", said)
	}

	// The mark stays for a moment, and goes on its own: the panel is not
	// asked for a frame while it sits still, so the mark is timed by the
	// clock rather than by a timer kept running.
	tt.Advance(flashFor / 2)
	tt.Frame()
	if a.flashID != id {
		t.Errorf("halfway through, the mark is gone")
	}
	tt.Advance(flashFor)
	tt.Frame()
	if a.flashID != "" {
		t.Errorf("the mark stays past its time: %q", a.flashID)
	}

	// The same row copied again says so again.
	a.copy()
	tt.Frame()
	if a.flashID != id {
		t.Errorf("copied again, the row says %q", a.flashID)
	}
}

// TestACopyThatClosesThePanelSaysNothing covers the marks that would be
// drawn for nobody: the copy that puts the panel away, and the copy that
// pastes, are answered by what happens next.
func TestACopyThatClosesThePanelSaysNothing(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	a.selected = 1
	a.copyWith(false)
	if a.flashID != "" {
		t.Errorf("a copy that closes the panel marks the row %q", a.flashID)
	}

	b := testApp(t)
	b.store.PasteAfterCopy = true
	bt := ui.NewTester(b.view, panelWidth, 420)
	bt.Frame()
	b.selected = 1
	b.pasteTo = func() error { return nil }
	b.copy()
	bt.Frame()
	if b.flashID != "" {
		t.Errorf("a copy that pastes marks the row %q", b.flashID)
	}
}
