package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// mixedApp is an app whose history holds text and a picture both, which is
// when the kinds are worth choosing between.
func mixedApp(t *testing.T) *app {
	t.Helper()
	a := testApp(t)
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "t1", Body: "a line of text", Updated: now},
		{ID: "i1", Image: "shot.png", W: 800, H: 600, Updated: now.Add(-time.Minute)},
		{ID: "t2", Body: "another line", Updated: now.Add(-2 * time.Minute)},
		{ID: "i2", Image: "other.png", W: 100, H: 50, Updated: now.Add(-3 * time.Minute)},
	}
	a.refresh()
	return a
}

// TestTheKindsFilterTheList covers each choice: all of them, the text alone,
// the pictures alone.
func TestTheKindsFilterTheList(t *testing.T) {
	a := mixedApp(t)
	if !a.bothKinds {
		t.Fatal("the list holds both kinds and does not say so")
	}
	if len(a.rows) != 4 {
		t.Errorf("%d rows with no filter, want 4", len(a.rows))
	}

	a.setFilterChoice(1) // text
	if len(a.rows) != 2 {
		t.Errorf("%d rows of text, want 2", len(a.rows))
	}
	for _, x := range a.rows {
		if x.Image != "" {
			t.Errorf("a picture is among the text: %q", x.Image)
		}
	}

	a.setFilterChoice(2) // pictures
	if len(a.rows) != 2 {
		t.Errorf("%d rows of pictures, want 2", len(a.rows))
	}
	for _, x := range a.rows {
		if x.Image == "" {
			t.Errorf("a line of text is among the pictures: %q", x.Body)
		}
	}

	a.setFilterChoice(0) // all
	if len(a.rows) != 4 {
		t.Errorf("%d rows with no filter again, want 4", len(a.rows))
	}
}

// TestTheFilterKeepsTheSearch covers the two together: a search narrows the
// kind, rather than one replacing the other.
func TestTheFilterKeepsTheSearch(t *testing.T) {
	a := mixedApp(t)
	// A picture is searched by its label ("Picture 100×50"), not by its file.
	a.query = "100×50"
	a.kind = filterImages
	a.refresh()
	if len(a.rows) != 1 || a.rows[0].Image != "other.png" {
		t.Errorf("search and kind together gave %d rows", len(a.rows))
	}
	// The same search among the text alone finds nothing.
	a.kind = filterText
	a.refresh()
	if len(a.rows) != 0 {
		t.Errorf("%d rows of text match a picture's size", len(a.rows))
	}
}

// TestOneKindAloneHidesTheFilter covers a list of one kind: the bar has nothing
// to say there, since every choice shows the same rows, so it stays out of the
// panel and the panel keeps its height.
func TestOneKindAloneHidesTheFilter(t *testing.T) {
	a := testApp(t) // text alone
	if a.bothKinds {
		t.Fatal("a list of text alone says it holds both kinds")
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	for _, name := range []string{"全部", "文字", "图片"} {
		if tt.HasText(name) {
			t.Errorf("the kinds are offered over a list of one kind: %q", name)
		}
	}

	mixed := mixedApp(t)
	tt2 := ui.NewTester(mixed.view, panelWidth, 460)
	tt2.Frame()
	for _, name := range []string{"全部", "文字", "图片"} {
		if !tt2.HasText(name) {
			t.Errorf("a list of both kinds does not offer %q: %q", name, tt2.Texts())
		}
	}
}

// TestChoosingAKindWithThePointer covers the bar as the user meets it: a click
// narrows the list, and the choice starts over at the first row.
func TestChoosingAKindWithThePointer(t *testing.T) {
	a := mixedApp(t)
	tt := ui.NewTester(a.view, panelWidth, 460)
	tt.Frame()
	if err := tt.Click("图片"); err != nil {
		t.Fatalf("no pictures in the bar: %v", err)
	}
	tt.Frame()
	if a.kind != filterImages {
		t.Errorf("the click chose kind %d, want the pictures", a.kind)
	}
	if len(a.rows) != 2 || a.selected != 0 {
		t.Errorf("%d rows and choice %d after the click", len(a.rows), a.selected)
	}
	// The rows are only the pictures.
	for _, x := range a.rows {
		if x.Image == "" {
			t.Errorf("a line of text stayed: %q", x.Body)
		}
	}
	if tt.HasText("a line of text") {
		t.Error("a line of text is still drawn")
	}
}

// TestTheFilterIsNotInTheEmptyText covers what a narrowed list says when it
// holds nothing: not the words of a list that has never had anything.
func TestTheFilterIsNotInTheEmptyText(t *testing.T) {
	a := mixedApp(t)
	a.kind = filterImages
	a.query = "a line of text" // text, searched for while the pictures are shown
	a.refresh()
	if len(a.rows) != 0 {
		t.Fatalf("%d rows, want none", len(a.rows))
	}
	said := a.said(nil)
	text := a.emptyText(said)
	if strings.Contains(text, "复制点什么") {
		t.Errorf("a narrowed list with nothing in it says %q", text)
	}
}
