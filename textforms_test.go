package main

import (
	"net/url"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// formOf is what textForms gives s as label, or "" when it is not offered.
func formOf(s, label string) string {
	for _, f := range textForms(s, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)) {
		if f.label == label {
			return f.text
		}
	}
	return ""
}

// TestATextIsOfferedTheFormsThatMeanSomething covers the forms: each one for
// the text it applies to, and not for the others.
func TestATextIsOfferedTheFormsThatMeanSomething(t *testing.T) {
	ts := time.Unix(1764979200, 0).Local().Format("2006-01-02 15:04:05")
	for _, c := range []struct{ in, label, want string }{
		{"1764979200", locales.FormDate(), ts},
		{"1764979200000", locales.FormDate(), ts},
		{"a=%E4%B8%AD%E6%96%87&b=1", locales.FormURLDecode(), "a=中文&b=1"},
		{"https://example.com/a?utm_source=x&utm_medium=y&id=3#top", locales.FormCleanLink(), "https://example.com/a?id=3#top"},
		{"https://b23.tv/a?spm_id_from=333.999&vd_source=abc", locales.FormCleanLink(), "https://b23.tv/a"},
		{"https://example.com/?fbclid=1", locales.FormCleanLink(), "https://example.com/"},
		{"中文 a&b", locales.FormURLEncode(), "%E4%B8%AD%E6%96%87+a%26b"},
		{`"line\nnext \"q\""`, locales.FormJSONUnescape(), "line\nnext \"q\""},
		{"say \"hi\"\n", locales.FormJSONEscape(), `"say \"hi\"\n"`},
		{"aGVsbG8g5LiW55WM", locales.FormBase64Decode(), "hello 世界"},
		{"hello", locales.FormBase64Encode(), "aGVsbG8="},
		{"Hello", locales.FormUpper(), "HELLO"},
		{"a\n\n  \nb", locales.FormNoBlankLines(), "a\nb"},
		{"a\n  b\nc", locales.FormOneLine(), "a b c"},
	} {
		if got := formOf(c.in, c.label); got != c.want {
			t.Errorf("%q as %s is %q, want %q", c.in, c.label, got, c.want)
		}
	}
	if got := formOf("2026-12-06 08:00:00", locales.FormTimestamp()); got != "1796544000" {
		t.Errorf("a date is the timestamp %q", got)
	}
	for _, c := range []struct{ in, label string }{
		{"12345", locales.FormDate()},                           // not a time of today's logs
		{"no percent here", locales.FormURLDecode()},            // nothing to decode
		{"password", locales.FormBase64Decode()},                // Base64 of no text
		{"one line", locales.FormOneLine()},                     // one line already
		{"UPPER", locales.FormUpper()},                          // the same text
		{"plain words", locales.FormJSONUnescape()},             // no JSON string
		{"https://example.com/a?id=3", locales.FormCleanLink()}, // no tracking tag
		{"not a link?utm_source=x", locales.FormCleanLink()},    // not a link
	} {
		if got := formOf(c.in, c.label); got != "" {
			t.Errorf("%q is offered %s: %q", c.in, c.label, got)
		}
	}
}

// ⌘K opens the chosen row's Copy As menu, and the arrows choose from it:
// Down goes to the first form, Enter copies it.
func TestCmdKOpensTheCopyAsMenu(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame() // the search field takes the focus as the panel opens
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if want := url.QueryEscape(longBody); a.copied != want {
		t.Fatalf("the first form copied %q, want %q; the menu has %q", a.copied, want, tt.Menu())
	}
}

// A row whose Copy As button the settings hide has no menu for ⌘K: the key
// opens nothing, and leaves nothing for the next button to open.
func TestCmdKOpensNothingWithoutTheButton(t *testing.T) {
	a := testApp(t)
	a.store.RowButtons = map[string][]string{groupText: {"-" + actCopyAs}}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Frame()
	if a.copyMenu != nil && *a.copyMenu {
		t.Fatal("⌘K asked for a menu of a row without the button")
	}
}

func TestATextIsCopiedAsAForm(t *testing.T) {
	a := testApp(t)
	a.pinned = true
	a.takeCopy("a=%E4%B8%AD", nil)
	a.refresh()
	a.selected = 0
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if err := tt.Click(locales.CopyAsMenu()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(locales.FormURLDecode()); err != nil {
		t.Fatalf("%v: the menu has %q", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if a.copied != "a=中" {
		t.Fatalf("the decoded text copied as %q", a.copied)
	}
}
