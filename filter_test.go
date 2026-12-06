package main

import (
	"github.com/szluyu99/clipdeck/locales"
	"slices"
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

	a.setKind(filterKinds[1]) // text
	if len(a.rows) != 2 {
		t.Errorf("%d rows of text, want 2", len(a.rows))
	}
	for _, x := range a.rows {
		if x.Image != "" {
			t.Errorf("a picture is among the text: %q", x.Image)
		}
	}

	a.setKind(filterKinds[2]) // pictures
	if len(a.rows) != 2 {
		t.Errorf("%d rows of pictures, want 2", len(a.rows))
	}
	for _, x := range a.rows {
		if x.Image == "" {
			t.Errorf("a line of text is among the pictures: %q", x.Body)
		}
	}

	a.setKind(filterKinds[0]) // all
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
	// The bar is there, for the span of days a history can be narrowed to;
	// the kinds are not.
	for _, name := range []string{"全部", "文字", "图片"} {
		if slices.Contains(tt.Texts(), name) {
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
	if strings.Contains(text, locales.EmptyHistory()) {
		t.Errorf("a narrowed list with nothing in it says %q", text)
	}
}

// TestSearchSeesWhatTheRowsShow covers searching a text of several lines: the
// row draws its copy as one line, the newlines between the lines becoming
// spaces, so a search for what is drawn must find it. A search for the line
// break itself finds it too, as typing across two lines leaves one.
func TestSearchSeesWhatTheRowsShow(t *testing.T) {
	body := "first line here\nsecond line has needle"
	one := []Snippet{{ID: "a", Body: body, Updated: time.Now()}}

	// What the row shows, searched for: across the break, where the row has a
	// space.
	for _, q := range []string{"here second", "here  second", "second line", "needle"} {
		if got := matching(one, q); len(got) != 1 {
			t.Errorf("%q found nothing in the row's own line %q", q, rowLine(body))
		}
	}
	// The break itself: a query with the newline, and one with the whitespace a
	// paste of two lines carries.
	for _, q := range []string{"here\nsecond", "here\r\nsecond", "here \n second"} {
		if got := matching(one, q); len(got) != 1 {
			t.Errorf("%q found nothing in a text of two lines", q)
		}
	}
	// A run of spaces in the query is not a run of spaces to match: searching
	// "here   second" is searching the two words.
	if got := matching(one, "here     second"); len(got) != 1 {
		t.Errorf("a query with a run of spaces found nothing")
	}
	// And a query that is not there still finds nothing.
	if got := matching(one, "here third"); len(got) != 0 {
		t.Errorf("%q found %d items", "here third", len(got))
	}
}

// TestASearchSaysHowMuchItFound covers the count beside the search: a query
// that reached some rows says how many, and one that reached none says nothing
// there — the empty list has its own words.
func TestASearchSaysHowMuchItFound(t *testing.T) {
	a := mixedApp(t)
	a.query = "line"
	a.refresh()
	if a.found == "" {
		t.Fatal("a search found rows and does not say how many")
	}
	if !strings.Contains(a.found, "2") {
		t.Errorf("the count says %q, and two rows match", a.found)
	}
	tt := ui.NewTester(a.view, panelWidth, 460)
	tt.Frame()
	if !tt.HasText(a.found) {
		t.Errorf("the count is not drawn: %q", tt.Texts())
	}

	// No query, no count: the tabs already say how much the list holds.
	a.query = ""
	a.refresh()
	if a.found != "" {
		t.Errorf("the count is shown without a search: %q", a.found)
	}

	// A query that reached nothing leaves the count to the empty list's words.
	a.query = "nothing matches this"
	a.refresh()
	if a.found != "" {
		t.Errorf("a search that found nothing says %q", a.found)
	}
}

// TestDeletingTheLastOfAKindLeavesNoFilter covers the panel when the kind it
// shows runs out: the filter bar goes, because a list of one kind has nothing
// to filter, and the choice with it — otherwise the list is empty with no way
// back, and the panel says it holds nothing while it holds the other kind.
func TestDeletingTheLastOfAKindLeavesNoFilter(t *testing.T) {
	a := testApp(t)
	a.tab = tabSnippets
	a.store.Snippets = []Snippet{
		{ID: "s1", Title: "text", Body: "text", Updated: time.Now()},
		{ID: "s2", Title: "pic", Image: "shot.png", W: 10, H: 10, Updated: time.Now()},
	}
	a.refresh()
	a.setKind(filterKinds[2]) // pictures
	if len(a.rows) != 1 {
		t.Fatalf("%d rows of pictures, want 1", len(a.rows))
	}

	a.remove("s2")

	// The kind chosen went with the last picture: the list shows what is left,
	// rather than nothing at all.
	if a.kind != filterAll {
		t.Errorf("the filter is %d and there is nothing of that kind left", a.kind)
	}
	if len(a.rows) != 1 || a.rows[0].Body != "text" {
		t.Errorf("the list holds %d rows, and one line of text is left", len(a.rows))
	}
	// And the panel does not claim to be empty.
	said := a.said(nil)
	tt := ui.NewTester(a.view, panelWidth, 460)
	tt.Frame()
	if tt.HasText(said.emptySnippets) || tt.HasText(said.emptyHistory) {
		t.Errorf("the panel says it is empty: %q", tt.Texts())
	}
	if !tt.HasText("text") {
		t.Errorf("the line of text is not drawn: %q", tt.Texts())
	}
}

// TestTheKindFallsBackWhenTheListHasOneAgain covers the choice itself: a list
// that holds one kind again drops a choice that no longer says anything.
func TestTheKindFallsBackWhenTheListHasOneAgain(t *testing.T) {
	a := mixedApp(t)
	a.setKind(filterKinds[2]) // pictures
	if a.kind != filterImages {
		t.Fatal("the pictures were not chosen")
	}
	// The pictures leave, by another road than delete: the list is rebuilt.
	a.store.History = []Snippet{
		{ID: "t1", Body: "a line of text", Updated: time.Now()},
		{ID: "t2", Body: "another line", Updated: time.Now().Add(-time.Minute)},
	}
	a.refresh()
	if a.kind != filterAll {
		t.Errorf("the filter is %d and every row is text", a.kind)
	}
	if len(a.rows) != 2 {
		t.Errorf("the list holds %d rows, want the 2 lines of text", len(a.rows))
	}
}

// TestTheCountSharesTheKindsBar covers the line above the rows while searching
// a list of text and pictures: the count of what was found is at the end of the
// kinds' bar, so a query does not add a line and push the rows down.
func TestTheCountSharesTheKindsBar(t *testing.T) {
	a := mixedApp(t)
	before := a.panelHeight()
	tt := ui.NewTester(a.view, panelWidth, 600)
	tt.Frame()
	tt.Type("a")
	tt.Frame()
	if a.found == "" {
		t.Fatalf("the search found nothing: %d rows", len(a.rows))
	}
	if !tt.HasText(a.found) {
		t.Errorf("the count %q is not drawn: %q", a.found, tt.Texts())
	}
	// The bar is the one line above the rows: the panel is no taller for the
	// query than the rows it found make it.
	a.query = ""
	a.refresh()
	if got := a.panelHeight(); got != before {
		t.Errorf("the panel is %d without a query, %d before", got, before)
	}
}

// TestTheCountHasALineWhenThereIsNoBar covers a list of one kind with no bar:
// the snippets, which are not narrowed by time. The count has a line of its
// own, and the panel's height counts it.
func TestTheCountHasALineWhenThereIsNoBar(t *testing.T) {
	a := testApp(t) // text only
	a.store.PanelH = 0
	a.switchTab(tabSnippets)
	a.refresh()
	plain := a.panelHeight()
	a.query = "git"
	a.refresh()
	if a.bothKinds || a.found == "" || a.showsFilterBar() {
		t.Fatalf("bothKinds=%v found=%q bar=%v", a.bothKinds, a.found, a.showsFilterBar())
	}
	rows, all := 0, 0
	for i := range a.rows {
		rows += a.rowHeight(i)
	}
	all = rows // the one snippet is found
	if got, want := a.panelHeight(), plain-all+rows+filterBarHeight; got != want {
		t.Errorf("the panel with a count is %d, want %d", got, want)
	}
}
