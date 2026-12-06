package main

import (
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
		{"12345", locales.FormDate()},                // not a time of today's logs
		{"no percent here", locales.FormURLDecode()}, // nothing to decode
		{"password", locales.FormBase64Decode()},     // Base64 of no text
		{"one line", locales.FormOneLine()},          // one line already
		{"UPPER", locales.FormUpper()},               // the same text
		{"plain words", locales.FormJSONUnescape()},  // no JSON string
	} {
		if got := formOf(c.in, c.label); got != "" {
			t.Errorf("%q is offered %s: %q", c.in, c.label, got)
		}
	}
}

// TestATextIsCopiedAsAForm covers the menu of a text's row.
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
