package main

import (
	"path/filepath"
	"testing"
)

func TestAddHistoryDeduplicatesAndTrims(t *testing.T) {
	s := Store{}
	if !addHistory(&s, " first ", 2) || !addHistory(&s, "second", 2) || addHistory(&s, "first", 2) {
		t.Fatalf("unexpected history additions: %#v", s.History)
	}
	if len(s.History) != 2 || s.History[0].Body != "second" || s.History[1].Body != "first" {
		t.Fatalf("history = %#v", s.History)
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
