package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestOneTabGivesWayToTheOther covers turning from the history to the
// snippets and back: the list that comes in slides from the side its tab is
// drawn on, short and a little, and the one it replaces goes the other way.
func TestOneTabGivesWayToTheOther(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	rest, ok := tt.Find("第二条")
	if !ok {
		t.Fatal("the history is not drawn")
	}

	// The snippets lie right of the history in the tabs: turning to them, the
	// list comes in from the right, which is where it is as it arrives.
	a.switchTab(tabSnippets)
	tt.Frame()
	if !tt.FramePending() {
		t.Error("the list changed with nothing on its way")
	}
	coming, ok := tt.Find("Git status")
	if !ok {
		t.Fatal("the snippets are not drawn")
	}
	if !(coming.X > rest.X) {
		t.Errorf("the snippets come in at %v, not right of where the history was, %v", coming.X, rest.X)
	}

	// Halfway, it is nearer its place and still to the right of it.
	tt.Advance(70 * time.Millisecond)
	half, ok := tt.Find("Git status")
	if !ok {
		t.Fatal("the snippets are not drawn halfway")
	}
	if !(half.X < coming.X && half.X > rest.X) {
		t.Errorf("halfway, the list is at %v, between %v and %v", half.X, coming.X, rest.X)
	}

	// Once over, it is where the panel puts it.
	tt.Advance(300 * time.Millisecond)
	settled, _ := tt.Find("Git status")
	if settled.X != rest.X {
		t.Errorf("the snippets rest at %v, not where the panel puts a list, %v", settled.X, rest.X)
	}
	if tt.FramePending() {
		t.Error("the list still asks for frames once it is in")
	}

	// And back the other way.
	a.switchTab(tabHistory)
	tt.Frame()
	back, ok := tt.Find("第二条")
	if !ok {
		t.Fatal("the history is not drawn coming back")
	}
	if !(back.X < settled.X) {
		t.Errorf("the history comes back at %v, not left of where the snippets were, %v", back.X, settled.X)
	}
	tt.Advance(300 * time.Millisecond)
	if once, _ := tt.Find("第二条"); once.X != rest.X {
		t.Errorf("the history rests at %v, not %v", once.X, rest.X)
	}
}

// TestTheListStaysPutWhenARowChanges covers the frames that are not a tab
// turning: a copy deleted, a search, a pin. The list is where it is, and
// nothing slides.
func TestTheListStaysPutWhenARowChanges(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	rest, _ := tt.Find("第二条")

	// A search narrows the rows under the list.
	a.query = "第二"
	a.refresh()
	tt.Frame()
	if tt.FramePending() {
		t.Error("a search set the list on its way somewhere")
	}
	if r, ok := tt.Find("第二条"); !ok || r.X != rest.X {
		t.Errorf("after a search the row is at %v, not %v", r.X, rest.X)
	}

	// And a copy deleted from the top of the history, whose rows glide up
	// under the list, which stays where it is.
	a.query = ""
	a.refresh()
	a.selected = 0
	a.remove(a.rows[0].ID)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Error("a delete set the list on its way somewhere")
	}
	if r, ok := tt.Find("第二条"); !ok || r.X != rest.X {
		t.Errorf("after a delete the row is at %v, not %v", r.X, rest.X)
	}
}
