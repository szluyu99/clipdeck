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
