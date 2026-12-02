package main

import (
	"path/filepath"
	"testing"
	"time"
)

// TestAddHistoryDeduplicates covers a copy made twice: the second is not
// kept, and the comparison is of what is kept — the trailing space a copy
// carries dropped, its indentation kept — so copying "line\n" twice is one
// copy, while " first" and "first" stay apart, as they read.
func TestAddHistoryDeduplicates(t *testing.T) {
	s := Store{}
	if !addHistory(&s, "first\n", 3) || !addHistory(&s, "second", 3) || addHistory(&s, "first", 3) {
		t.Fatalf("unexpected history additions: %#v", s.History)
	}
	if len(s.History) != 2 || s.History[0].Body != "second" || s.History[1].Body != "first" {
		t.Fatalf("history = %#v", s.History)
	}
	// An indented line is another line of text, not the same one.
	if !addHistory(&s, "  first", 3) {
		t.Fatal("an indented copy was taken for the unindented one")
	}
}

func TestFilterAndRoundtrip(t *testing.T) {
	s := Store{Snippets: seed()}
	got := filterByKind(s.Snippets, "ssh", filterAll)
	if len(got) != 1 || got[0].ID != "ssh-prod" {
		t.Fatal(got)
	}
	p := filepath.Join(t.TempDir(), "clips.json")
	if e := saveStore(p, s); e != nil {
		t.Fatal(e)
	}
	if len(loadStore(p).Snippets) != 3 {
		t.Fatal("roundtrip")
	}
}

func TestSearchIgnoresCase(t *testing.T) {
	xs := []Snippet{{ID: "a", Body: "Hello World"}, {ID: "b", Body: "hello there"}, {ID: "c", Body: "你好 ÉCOLE"}}
	if got := matching(xs, "HELLO"); len(got) != 2 {
		t.Fatalf("HELLO matched %d", len(got))
	}
	if got := matching(xs, "école"); len(got) != 1 || got[0].ID != "c" {
		t.Fatalf("école matched %v", got)
	}
}

// TestACopyKeepsItsIndentation covers the whitespace a copy is made of: the
// indentation a line of code begins with is what the code says, so it stays.
// Only the blank space a copy carries at its end — the newline that ends the
// last line, a stray tab — is dropped, and a copy of nothing but space is no
// copy at all.
func TestACopyKeepsItsIndentation(t *testing.T) {
	cases := []struct{ in, want string }{
		{"    indented first line\nsecond line\n", "    indented first line\nsecond line"},
		{"\tif x:\n\t\ty()\n", "\tif x:\n\t\ty()"},
		{"def f():\n    return 1\n", "def f():\n    return 1"},
		{"  trailing spaces   ", "  trailing spaces"},
		{"no indent\n", "no indent"},
		{"\n\nleading blank lines\n", "\n\nleading blank lines"},
		{"   \n\t\n", ""}, // nothing but space
		{"", ""},
	}
	for _, c := range cases {
		if got := trimCopy(c.in); got != c.want {
			t.Errorf("trimCopy(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	// Through the history: the indentation survives being recorded.
	var s Store
	if !addHistory(&s, "    indented first line\nsecond line\n", 10) {
		t.Fatal("the copy was not recorded")
	}
	if got := s.History[0].Body; got != "    indented first line\nsecond line" {
		t.Errorf("the history holds %q", got)
	}

	// And through a snippet.
	if !saveSnippet(&s, "  keep me\n  indented\n", time.Now()) {
		t.Fatal("the snippet was not saved")
	}
	if got := s.Snippets[0].Body; got != "  keep me\n  indented" {
		t.Errorf("the snippet holds %q", got)
	}
}

// TestTheHistoryStillRefusesSpace covers what the trimming is for: a copy of
// nothing but whitespace is not a copy.
func TestTheHistoryStillRefusesSpace(t *testing.T) {
	var s Store
	for _, blank := range []string{"", "   ", "\n\n", " \t\r\n "} {
		if addHistory(&s, blank, 10) {
			t.Errorf("%q was recorded as a copy", blank)
		}
		if saveSnippet(&s, blank, time.Now()) {
			t.Errorf("%q was saved as a snippet", blank)
		}
	}
	if len(s.History) != 0 || len(s.Snippets) != 0 {
		t.Errorf("blank copies were kept: %d history, %d snippets", len(s.History), len(s.Snippets))
	}
}
