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
	got := filterSnippets(s.Snippets, "ssh")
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
