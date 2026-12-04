package main

import (
	"strings"
	"testing"
)

// TestMovingASnippetMovesThatSnippet covers the list narrowed to one kind: the
// rows are no longer the snippets in order, so a row's place is not the
// snippet's place. Moving the second text up must move the text, not whatever
// snippet happens to sit at that place in the store.
func TestMovingASnippetMovesThatSnippet(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = []Snippet{
		{ID: "t1", Title: "one", Body: "one"},
		{ID: "i1", Title: "a picture", Image: "p.png", W: 2, H: 2},
		{ID: "t2", Title: "two", Body: "two"},
		{ID: "i2", Title: "another picture", Image: "q.png", W: 2, H: 2},
		{ID: "t3", Title: "three", Body: "three"},
	}
	a.tab = tabSnippets
	a.kind = filterText
	a.refresh()
	if got := rowIDs(a); got != "t1 t2 t3" {
		t.Fatalf("the filtered rows are %q, not %q", got, "t1 t2 t3")
	}

	// The second row is "two": up it goes, over "one".
	a.selected = 1
	a.moveSnippet(-1)
	if got := storeIDs(a); got != "t2 t1 i1 i2 t3" {
		t.Errorf("the store is %q, not %q: the text moved over its neighbour, and the pictures, which the filter does not show, kept their places", got, "t2 t1 i1 i2 t3")
	}
	if a.rows[a.selected].ID != "t2" {
		t.Errorf("the choice is on %q after the move, not on the text that moved", a.rows[a.selected].ID)
	}

	// And down again, past the picture it left behind in the store but not in
	// the rows: "two" goes under "one" without touching the picture.
	a.moveSnippet(1)
	if got := storeIDs(a); got != "t1 t2 i1 i2 t3" {
		t.Errorf("the store is %q, not %q", got, "t1 t2 i1 i2 t3")
	}
}

// TestMovingASnippetStopsAtTheEndOfWhatShows covers the move at the ends of a
// filtered list: the last text cannot go under a picture it does not show, and
// the first cannot go over one.
func TestMovingASnippetStopsAtTheEndOfWhatShows(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = []Snippet{
		{ID: "i1", Title: "a picture", Image: "p.png", W: 2, H: 2},
		{ID: "t1", Title: "one", Body: "one"},
		{ID: "i2", Title: "another picture", Image: "q.png", W: 2, H: 2},
	}
	a.tab = tabSnippets
	a.kind = filterText
	a.refresh()
	before := storeIDs(a)

	a.selected = 0
	a.moveSnippet(-1) // over the picture at the top, which is not a row here
	if got := storeIDs(a); got != before {
		t.Errorf("the first text went over a picture it does not show: the store is %q, not %q", got, before)
	}
	a.moveSnippet(1) // under the picture at the bottom, likewise
	if got := storeIDs(a); got != before {
		t.Errorf("the last text went under a picture it does not show: the store is %q, not %q", got, before)
	}
}

// TestDraggingSnippetsUnderAKindFilter covers the same for a drag: the rows it
// moves are rows, and the store it writes is the store.
func TestDraggingSnippetsUnderAKindFilter(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = []Snippet{
		{ID: "t1", Title: "one", Body: "one"},
		{ID: "i1", Title: "a picture", Image: "p.png", W: 2, H: 2},
		{ID: "t2", Title: "two", Body: "two"},
		{ID: "t3", Title: "three", Body: "three"},
	}
	a.tab = tabSnippets
	a.kind = filterText
	a.refresh()
	if got := rowIDs(a); got != "t1 t2 t3" {
		t.Fatalf("the filtered rows are %q, not %q", got, "t1 t2 t3")
	}

	// The third row, "three", dragged to the top.
	a.reorder([]int{2}, 0)
	if got := storeIDs(a); got != "t3 t1 i1 t2" {
		t.Errorf("the store is %q, not %q: the text the row showed was moved", got, "t3 t1 i1 t2")
	}
	if a.rows[a.selected].ID != "t3" {
		t.Errorf("the choice is on %q after the drag, not on the text that moved", a.rows[a.selected].ID)
	}
}

// TestDraggingInTheHistoryDoesNothing covers the tab with no order of its own:
// the history is sorted as it is drawn, and a drag has nowhere to put it.
func TestDraggingInTheHistoryDoesNothing(t *testing.T) {
	a := testApp(t)
	a.tab = tabHistory
	a.refresh()
	before := storeIDs(a)
	a.reorder([]int{1}, 0)
	if got := storeIDs(a); got != before {
		t.Errorf("a drag in the history changed its order: %q, not %q", got, before)
	}
}

// storeIDs says the snippets in the order they are kept.
func storeIDs(a *app) string {
	var xs []string
	for _, s := range a.store.Snippets {
		xs = append(xs, s.ID)
	}
	return strings.Join(xs, " ")
}

// rowIDs says the rows in the order they are shown, which under a filter is
// not the order they are kept in.
func rowIDs(a *app) string {
	var xs []string
	for _, s := range a.rows {
		xs = append(xs, s.ID)
	}
	return strings.Join(xs, " ")
}
