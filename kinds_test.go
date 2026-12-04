package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestTheKindOfATextIsWhatItIs covers which texts are a colour, a link, JSON
// or a path, and which are texts: a kind is the whole copy's, and a path is one
// only to something that is there.
func TestTheKindOfATextIsWhatItIs(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"#3b82f6":                    groupColor,
		"  #FFF\n":                   groupColor,
		"rgb(59, 130, 246)":          groupColor,
		"rgba(59 130 246 / 50%)":     groupColor,
		"hsl(217, 91%, 60%)":         groupColor,
		"#3b82f6 is the blue":        groupText,
		"#12345":                     groupText,
		"https://example.com/a?b=1":  groupLink,
		`{"a": [1, 2], "b": null}`:   groupJSON,
		"[1, 2, 3]":                  groupJSON,
		"{not json}":                 groupText,
		dir:                          groupPath,
		"/api/v1/users":              groupText, // a path to nothing here
		"see /tmp":                   groupText,
		"a line of text":             groupText,
		"https://example.com and so": groupText,
	}
	for in, want := range cases {
		if got := textKind(in); got != want {
			t.Errorf("textKind(%q) = %s, want %s", in, got, want)
		}
	}
}

// TestAColourIsWrittenEachWay covers the colour's buttons: what each copies.
func TestAColourIsWrittenEachWay(t *testing.T) {
	c, ok := parseColor("#3b82f6")
	if !ok {
		t.Fatal("#3b82f6 is not read")
	}
	if c.hex() != "#3b82f6" || c.rgb() != "rgb(59, 130, 246)" || c.hsl() != "hsl(217, 91%, 60%)" {
		t.Fatalf("written as %s, %s, %s", c.hex(), c.rgb(), c.hsl())
	}
	back, ok := parseColor(c.hsl())
	if !ok || back.hex() != "#3c83f6" && back.hex() != "#3b82f6" && back.hex() != "#3b83f6" {
		t.Fatalf("hsl read back as %s", back.hex())
	}
	half, ok := parseColor("rgba(255, 0, 0, 0.5)")
	if !ok || half.hex() != "#ff000080" || half.rgb() != "rgba(255, 0, 0, 0.5)" {
		t.Fatalf("a colour half seen through is %s, %s", half.hex(), half.rgb())
	}
	if c, ok := parseColor("#abc"); !ok || c.hex() != "#aabbcc" {
		t.Fatalf("#abc is %s", c.hex())
	}

	// The row's buttons copy each.
	a := filesApp(t)
	a.takeCopy("#3b82f6", nil)
	a.selected = 0
	a.refresh()
	said := labels{}
	acts := a.rowActs(0, a.rows[0], &said, &ui.Theme{})
	if got := actKinds(acts); !slices.Equal(got, []string{actCopyHex, actCopyRGB, actCopyHSL, actPin, actDelete}) {
		t.Fatalf("a colour's row offers %q", got)
	}
	a.store.KeepOpen = true
	acts[1].run()
	a.flush()
	if a.copied != "rgb(59, 130, 246)" {
		t.Fatalf("the RGB button copied %q", a.copied)
	}
}

// TestJSONIsCopiedLaidOut covers JSON's buttons: indented, and on one line.
func TestJSONIsCopiedLaidOut(t *testing.T) {
	a := filesApp(t)
	a.takeCopy(`{"a":[1,2],"b":{"c":true}}`, nil)
	a.selected = 0
	a.store.KeepOpen = true
	a.refresh()
	a.copyJSON(prettyJSON)
	want := "{\n  \"a\": [\n    1,\n    2\n  ],\n  \"b\": {\n    \"c\": true\n  }\n}"
	if a.copied != want {
		t.Fatalf("formatted:\n%s", a.copied)
	}
	a.store.History[0].Body = want
	a.refresh()
	a.copyJSON(compactJSON)
	if a.copied != `{"a":[1,2],"b":{"c":true}}` {
		t.Fatalf("compact: %s", a.copied)
	}
}

// TestACopiedPathIsAFile covers a text that is the path of a file: its row is
// the file's, opened and shown as files are, and marked once it is gone.
func TestACopiedPathIsAFile(t *testing.T) {
	a := filesApp(t)
	p := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	a.takeCopy(p, nil)
	var opened, revealed []string
	a.shell = fileShell{
		open:   func(p string) error { opened = append(opened, p); return nil },
		reveal: func(p string) { revealed = append(revealed, p) },
	}
	a.pinned = true
	a.selected = 0
	a.refresh()
	if a.kindOf(a.rows[0]) != groupPath {
		t.Fatalf("a copied path is a %s", a.kindOf(a.rows[0]))
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText("notes.md") {
		t.Fatalf("a path's row does not say the file's name: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyR)
	tt.Frame()
	if !slices.Equal(opened, []string{p}) || !slices.Equal(revealed, []string{p}) {
		t.Fatalf("⌘O opened %q, ⌘R showed %q", opened, revealed)
	}
	os.Remove(p)
	a.refresh()
	tt.Frame()
	if !tt.HasText("已不在") {
		t.Fatalf("a path to a file that went is not marked: %q", tt.Texts())
	}
}

// TestALinkShowsItsPagesTitle covers a link's title: fetched once, beside the
// main thread, shown over the address and found by a search; never for a link
// that may carry a secret, nor when the settings say not to.
func TestALinkShowsItsPagesTitle(t *testing.T) {
	a := filesApp(t)
	asked := make(chan string, 4)
	a.titles.fetch = func(link string) string { asked <- link; return "Example Domain" }
	// The answer is sent to the main thread, which here is the test's: it runs
	// what is sent when it takes it.
	toMain := make(chan func(), 4)
	a.onMain = func(fn func()) { toMain <- fn }
	a.takeCopy("https://example.com/", nil)
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if got := <-asked; got != "https://example.com/" {
		t.Fatalf("asked about %q", got)
	}
	(<-toMain)()
	if a.store.History[0].LinkTitle != "Example Domain" {
		t.Fatalf("the link's title is %q", a.store.History[0].LinkTitle)
	}
	tt.Frame()
	if !tt.HasText("Example Domain") {
		t.Fatalf("the row does not show the title: %q", tt.Texts())
	}
	a.query = "example domain"
	a.refresh()
	if len(a.rows) != 1 {
		t.Fatal("a search for the title does not find the link")
	}
	tt.Frame()
	tt.Frame()
	select {
	case link := <-asked:
		t.Fatalf("the title was asked again, for %q", link)
	default:
	}

	for _, link := range []string{
		"https://example.com/login?token=abc",
		"https://example.com/reset?code=1",
		"https://user:pw@example.com/",
		"ftp://example.com/",
	} {
		if fetchable(link) {
			t.Errorf("%s would be fetched", link)
		}
	}
	if !fetchable("https://example.com/docs?page=2") {
		t.Error("a link with a harmless query is not fetched")
	}
	b := filesApp(t)
	b.store.NoLinkTitles = true
	b.titles.fetch = func(link string) string { t.Errorf("fetched %s with the setting off", link); return "" }
	b.wantTitle(Snippet{Body: "https://example.org/"})
}

// TestTheFilterHasTheTextsKinds covers the kinds' bar with kinds of text in
// the list: a colour is a kind of its own, and not a text.
func TestTheFilterHasTheTextsKinds(t *testing.T) {
	a := filesApp(t)
	a.takeCopy("#ff8800", nil)
	a.takeCopy(`{"ok":true}`, nil)
	a.refresh()
	if !slices.Contains(a.filterKinds, filterColors) || !slices.Contains(a.filterKinds, filterJSON) {
		t.Fatalf("the bar offers %v", a.filterKinds)
	}
	a.kind = filterText
	a.refresh()
	for _, x := range a.rows {
		if strings.HasPrefix(x.Body, "#") || strings.HasPrefix(x.Body, "{") {
			t.Fatalf("the texts' filter shows %q", x.Body)
		}
	}
	a.kind = filterColors
	a.refresh()
	if len(a.rows) != 1 || a.rows[0].Body != "#ff8800" {
		t.Fatalf("the colours' filter shows %+v", a.rows)
	}
}
