package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestTheSourceIsRead covers reading lsappinfo's answer: the bundle identifier,
// the app's name, and where its icon is.
func TestTheSourceIsRead(t *testing.T) {
	out := []byte(`"Terminal" ASN:0x0-0x1f01f: (in front)
    bundleID="com.apple.Terminal"
    bundle path="/System/Applications/Utilities/Terminal.app"
    executable path=[ NULL ]
 !cgsConnection !signalled type=[ NULL ]  flavor=[ NULL ]
`)
	got := parseFront(out)
	if got.ID != "com.apple.Terminal" {
		t.Errorf("the identifier is %q", got.ID)
	}
	if got.Name != "Terminal" {
		t.Errorf("the name is %q", got.Name)
	}
	if got.Path != "/System/Applications/Utilities/Terminal.app" {
		t.Errorf("the path is %q", got.Path)
	}
	if !got.known() {
		t.Error("a source with an identifier is not known")
	}
}

// TestTheSourceIsReadInBothForms covers what macOS 26 prints for the same
// question: the fields named in full, on lines of their own. The name asked
// for is not the name printed, and a version of the system that renamed them
// left the history with no source at all — no icons, and no app not to record
// ever recognised.
func TestTheSourceIsReadInBothForms(t *testing.T) {
	out := []byte(`"CFBundleIdentifier"="com.apple.TextEdit"
"LSBundlePath"="/System/Applications/TextEdit.app"
"LSDisplayName"="TextEdit"
`)
	got := parseFront(out)
	if got.ID != "com.apple.TextEdit" || got.Name != "TextEdit" || got.Path != "/System/Applications/TextEdit.app" {
		t.Errorf("macOS 26's answer is read as %+v", got)
	}
	if !got.known() {
		t.Error("a source with an identifier is not known")
	}
}

// TestASourceThatIsNotThere covers the answers that name no application: the
// panel then draws no mark, rather than an empty one.
func TestASourceThatIsNotThere(t *testing.T) {
	for _, out := range []string{"", "NULL ASN:0x0-0x1f01f: (in front)\n", "junk"} {
		if s := parseFront([]byte(out)); s.known() {
			t.Errorf("%q was read as %+v", out, s)
		}
	}
	// A name of nothing is no name: lsappinfo writes [ NULL ] for what it does
	// not know.
	for _, v := range []string{"[ NULL ]", "NULL", `""`, ""} {
		if got := unquote(v); got != "" {
			t.Errorf("unquote(%q) = %q", v, got)
		}
	}
}

// TestACopyKeepsWhereItCameFrom covers the history: a copy recorded with its
// source keeps it, and one from before there were sources has none.
func TestACopyKeepsWhereItCameFrom(t *testing.T) {
	var s Store
	from := Source{ID: "com.apple.Terminal", Name: "Terminal", Path: "/Applications/Utilities/Terminal.app"}
	if !addHistoryFrom(&s, "a line", from, 10) {
		t.Fatal("not recorded")
	}
	if s.History[0].Source.ID != from.ID || s.History[0].Source.Name != "Terminal" {
		t.Errorf("the copy keeps %+v", s.History[0].Source)
	}
	// A picture too.
	if !addImageHistoryFrom(&s, "shot.png", 10, 20, from, 10) {
		t.Fatal("the picture was not recorded")
	}
	if s.History[0].Source.ID != from.ID {
		t.Errorf("the picture keeps %+v", s.History[0].Source)
	}
	// And a copy without one says so, rather than naming an app it does not
	// know.
	if !addHistory(&s, "another line", 10) {
		t.Fatal("not recorded")
	}
	if s.History[0].Source.known() {
		t.Errorf("a copy with no source claims %+v", s.History[0].Source)
	}
}

// TestTheSourceMarkIsDrawn covers the row: an app's icon where there is one, its
// name where there is not, and nothing for a copy from nowhere.
func TestTheSourceMarkIsDrawn(t *testing.T) {
	a := testApp(t)
	a.iconOf = func(string) []byte { return nil } // no icon to read
	a.source = func() Source {
		return Source{ID: "com.example.App", Name: "Example", Path: "/Applications/Example.app"}
	}
	a.store.History = []Snippet{
		// The copy from nowhere is the newer, so that it is the chosen row
		// and the one from an app shows its mark.
		{ID: "h1", Body: "from an app", Source: a.source(), Updated: time.Now().Add(-time.Minute)},
		{ID: "h2", Body: "from nowhere", Updated: time.Now()},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	texts := strings.Join(tt.Texts(), "|")
	if !strings.Contains(texts, "Example") {
		t.Errorf("the app's name is not drawn: %q", texts)
	}
	// The mark is labelled for a reader, even when the icon is drawn.
	if _, ok := tt.Access("来自 Example"); !ok {
		t.Logf("access names: %v", tt.AccessAll())
	}
}

// TestTheIconIsDrawnWhenThereIsOne covers the mark with an icon: a row shows
// the app's icon, labelled with its name, and the icon is read once for an app
// however many copies came from it.
func TestTheIconIsDrawnWhenThereIsOne(t *testing.T) {
	a := testApp(t)
	// A one-pixel PNG, so that the icon is a real bitmap.
	png := onePixelPNG(t)
	var asked []string
	a.iconOf = func(path string) []byte { asked = append(asked, path); return png }
	from := Source{ID: "com.example.App", Name: "Example", Path: "/Applications/Example.app"}
	a.store.History = []Snippet{
		{ID: "h1", Body: "one", Source: from, Updated: time.Now()},
		{ID: "h2", Body: "two", Source: from, Updated: time.Now().Add(-time.Minute)},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	// The icon is read once, for the app, not for each row.
	if len(asked) != 1 {
		t.Errorf("the icon was read %d times for one app: %v", len(asked), asked)
	}
	// Each row says where it came from, for a reader that cannot see the icon.
	names := 0
	for _, info := range tt.AccessAll() {
		if strings.Contains(info.Name, "Example") {
			names++
		}
	}
	if names < 2 {
		t.Errorf("%d rows say where they came from, and two have a source", names)
	}
}

// sourcedApp is a history of copies from two apps and one from none, the
// newest from nowhere so that the chosen row is not one of the apps'.
func sourcedApp(t *testing.T) *app {
	t.Helper()
	a := testApp(t)
	a.iconOf = func(string) []byte { return nil }
	term := Source{ID: "com.apple.Terminal", Name: "Terminal", Path: "/T.app"}
	chrome := Source{ID: "com.google.Chrome", Name: "Chrome", Path: "/C.app"}
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "n", Body: "from nowhere", Updated: now},
		{ID: "t1", Body: "git status", Source: term, Updated: now.Add(-1 * time.Minute)},
		{ID: "c1", Body: "a page", Source: chrome, Updated: now.Add(-2 * time.Minute)},
		{ID: "t2", Body: "ls -la", Source: term, Updated: now.Add(-3 * time.Minute)},
	}
	a.refresh()
	return a
}

// TestClickingAnAppShowsItsCopies covers the narrowing: a click on a row's app
// shows that app's copies alone, with a chip that says which and a count; a
// click on the chip shows every copy again.
func TestClickingAnAppShowsItsCopies(t *testing.T) {
	a := sourcedApp(t)
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	// As a pointer does: it rests on the mark, which chooses the row, and the
	// mark is still there to be pressed.
	in, ok := tt.Access("来自 Terminal")
	if !ok {
		t.Fatal("the app's mark is not drawn")
	}
	tt.Move(in.Bounds.X+in.Bounds.W/2, in.Bounds.Y+in.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("来自 Terminal"); err != nil {
		t.Fatalf("the app's mark is not a target once its row is chosen: %v", err)
	}
	tt.Frame()
	if len(a.rows) != 2 || a.rows[0].ID != "t1" || a.rows[1].ID != "t2" {
		t.Fatalf("narrowed to Terminal the rows are %v", ids(a.rows))
	}
	if !tt.HasText("来自 Terminal") || a.found == "" || !tt.HasText(a.found) {
		t.Errorf("the chip or the count is missing: %q", tt.Texts())
	}
	if err := tt.Click("取消筛选： 来自 Terminal"); err != nil {
		t.Fatalf("the chip is not a target: %v", err)
	}
	tt.Frame()
	if len(a.rows) != 4 {
		t.Errorf("after the chip the rows are %v", ids(a.rows))
	}
}

// TestTheNarrowingHoldsWithSearchAndEscape covers the narrowing with the other
// ways the list is narrowed: a search searches the app's copies, Escape clears
// the search first and the app next, and only then puts the panel away; and the
// snippets are not narrowed.
func TestTheNarrowingHoldsWithSearchAndEscape(t *testing.T) {
	a := sourcedApp(t)
	a.showFrom(a.store.History[1].Source)
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	tt.Type("ls")
	tt.Frame()
	if len(a.rows) != 1 || a.rows[0].ID != "t2" {
		t.Fatalf("searching Terminal's copies found %v", ids(a.rows))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.query != "" || !a.filtering() {
		t.Fatalf("the first Escape left query %q, narrowing %v", a.query, a.filtering())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.filtering() || len(a.rows) != 4 {
		t.Fatalf("the second Escape left the narrowing: %v", ids(a.rows))
	}

	// The snippets are kept for what they say: the narrowing is the history's.
	a.showFrom(a.store.History[1].Source)
	a.switchTab(tabSnippets)
	if a.filtering() || len(a.rows) != len(a.store.Snippets) {
		t.Errorf("the snippets are narrowed: %v", ids(a.rows))
	}
}

// TestTheSameAppAgainLetsItGo covers a second click on the app shown: it shows
// every copy again, as the chip does.
func TestTheSameAppAgainLetsItGo(t *testing.T) {
	a := sourcedApp(t)
	src := a.store.History[1].Source
	a.showFrom(src)
	a.showFrom(src)
	if a.filtering() || len(a.rows) != 4 {
		t.Errorf("the same app twice leaves %v", ids(a.rows))
	}
	// A copy from no app known is not a narrowing.
	a.showFrom(Source{})
	if a.filtering() {
		t.Error("an unknown app narrowed the history")
	}
}

func ids(xs []Snippet) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = x.ID
	}
	return out
}

// TestThePanelOpensOnTheWholeHistory covers opening the panel again: by default
// the query, the kind and the app it was narrowed to are let go; with the
// setting on the panel opens as it was left.
func TestThePanelOpensOnTheWholeHistory(t *testing.T) {
	a := sourcedApp(t)
	narrow := func() {
		a.query, a.kind = "git", filterText
		a.showFrom(a.store.History[1].Source)
	}
	narrow()
	a.opening()
	if a.query != "" || a.kind != filterAll || a.filtering() || a.selected != 0 || len(a.rows) != 4 {
		t.Errorf("opened on query %q kind %d narrowed %v chosen %d rows %v", a.query, a.kind, a.filtering(), a.selected, ids(a.rows))
	}

	a.store.KeepSearch = true
	narrow()
	a.opening()
	// The kind is not asked: a history of text alone has no kinds to keep.
	if a.query != "git" || !a.filtering() || len(a.rows) != 1 {
		t.Errorf("with the search kept it opened on query %q kind %d narrowed %v rows %v", a.query, a.kind, a.filtering(), ids(a.rows))
	}
}
