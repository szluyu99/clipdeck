package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestAddHistoryDeduplicates covers a copy made twice: it is kept once, at the
// top, as the newest copy; and the comparison is of what is kept — the trailing
// space a copy carries dropped, its indentation kept — so copying "line\n"
// twice is one copy, while " first" and "first" stay apart, as they read.
func TestAddHistoryDeduplicates(t *testing.T) {
	s := Store{}
	if !addHistory(&s, "first\n", 3) || !addHistory(&s, "second", 3) {
		t.Fatalf("unexpected history additions: %#v", s.History)
	}
	firstID := s.History[1].ID
	s.History[1].Pinned = true
	if !addHistory(&s, "first", 3) {
		t.Fatal("copying a text again did not move it")
	}
	if len(s.History) != 2 || s.History[0].Body != "first" || s.History[1].Body != "second" {
		t.Fatalf("history = %#v", s.History)
	}
	// The row is the same row, pin and all.
	if s.History[0].ID != firstID || !s.History[0].Pinned {
		t.Errorf("the copy moved as another row: %#v", s.History[0])
	}
	if !s.History[0].Updated.After(s.History[1].Updated) {
		t.Error("the copy moved to the top is not the newest")
	}
	// An indented line is another line of text, not the same one.
	if !addHistory(&s, "  first", 3) {
		t.Fatal("an indented copy was taken for the unindented one")
	}
}

func TestFilterAndRoundtrip(t *testing.T) {
	s := Store{Snippets: seed()}
	got := filterByKind(s.Snippets, "ssh", filterAll, nil, (&app{}).kindOf)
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

// TestACopyIsKeptForSoManyDays covers the age limit: a copy older than the
// store keeps goes, a pinned one stays whatever its age, and no limit keeps
// everything.
func TestACopyIsKeptForSoManyDays(t *testing.T) {
	now := time.Now()
	fresh := Snippet{ID: "fresh", Body: "today", Updated: now}
	old := Snippet{ID: "old", Body: "a month ago", Updated: now.AddDate(0, 0, -30)}
	pinnedOld := Snippet{ID: "pinned", Body: "old but kept", Pinned: true, Updated: now.AddDate(0, 0, -30)}

	s := Store{History: []Snippet{fresh, old, pinnedOld}, KeepDays: 7}
	trimHistoryByAge(&s, now)
	if len(s.History) != 2 {
		t.Fatalf("%d copies kept, want the fresh one and the pinned one: %v", len(s.History), s.History)
	}
	for _, x := range s.History {
		if x.ID == "old" {
			t.Error("a copy from a month ago was kept with a week's limit")
		}
	}

	// No limit keeps everything, however old.
	s = Store{History: []Snippet{fresh, old}, KeepDays: 0}
	trimHistoryByAge(&s, now)
	if len(s.History) != 2 {
		t.Errorf("%d copies kept with no limit, want both", len(s.History))
	}
	// A negative setting is no limit too, rather than a limit that keeps
	// nothing.
	s = Store{History: []Snippet{fresh, old}, KeepDays: -3}
	trimHistoryByAge(&s, now)
	if len(s.History) != 2 {
		t.Errorf("%d copies kept with a negative limit, want both", len(s.History))
	}

	// The edge: a copy exactly at the limit is old enough to go, and one a
	// second newer stays.
	s = Store{History: []Snippet{
		{ID: "edge", Updated: now.AddDate(0, 0, -7)},
		{ID: "just", Updated: now.AddDate(0, 0, -7).Add(time.Second)},
	}, KeepDays: 7}
	trimHistoryByAge(&s, now)
	if len(s.History) != 1 || s.History[0].ID != "just" {
		t.Errorf("the edge kept %v, want only the one a second newer", s.History)
	}
}

// TestTheAgeLimitRunsWithTheLengthLimit covers where the age is applied: a copy
// recorded goes through both limits, so a history that is short but old does
// not grow a copy a day older forever.
func TestTheAgeLimitRunsWithTheLengthLimit(t *testing.T) {
	var s Store
	s.KeepDays = 1
	// A copy from two days ago, put in by hand as an earlier run would have.
	s.History = []Snippet{{ID: "old", Body: "two days ago", Updated: time.Now().AddDate(0, 0, -2)}}
	if !addHistory(&s, "today", 10) {
		t.Fatal("the copy was not recorded")
	}
	for _, x := range s.History {
		if x.ID == "old" {
			t.Error("the copy from two days ago survived a copy made today")
		}
	}
}

// TestTheKeepDaysChoiceIsTheSetting covers the segmented control's index for the
// age limit, and that choosing an age applies it at once.
func TestTheKeepDaysChoiceIsTheSetting(t *testing.T) {
	a := testApp(t)
	for i, days := range keepDaysChoices {
		a.store.KeepDays = days
		if got := a.keepDaysChoice(); got != i {
			t.Errorf("%d days is choice %d, want %d", days, got, i)
		}
	}
	a.store.KeepDays = 42 // an age the settings do not offer reads as "always"
	if got := a.keepDaysChoice(); got != 3 {
		t.Errorf("an unknown age is choice %d, want the last", got)
	}
	// Choosing an age applies it there and then: an old copy goes without
	// waiting for the next copy to trigger a trim.
	a.store.History = []Snippet{
		{ID: "old", Body: "a month ago", Updated: time.Now().AddDate(0, 0, -30)},
		{ID: "new", Body: "today", Updated: time.Now()},
	}
	a.setKeepDaysChoice(0) // 7 days
	if len(a.store.History) != 1 || a.store.History[0].ID != "new" {
		t.Errorf("choosing a week kept %v", a.store.History)
	}
}

// TestATextPastTheLimitIsTooLong covers the limit on a copy's length: it counts
// characters, not bytes, so a page of Chinese is not cut at a third of it; no
// setting is the default; and a negative setting has no limit.
func TestATextPastTheLimitIsTooLong(t *testing.T) {
	s := Store{MaxText: 10}
	if s.tooLong("一二三四五六七八九十") { // ten characters, thirty bytes
		t.Error("ten characters are too long for a limit of ten")
	}
	if !s.tooLong("一二三四五六七八九十一") {
		t.Error("eleven characters are not too long for a limit of ten")
	}
	if (Store{}).maxText() != defaultMaxText {
		t.Errorf("no setting limits at %d, want %d", (Store{}).maxText(), defaultMaxText)
	}
	if (Store{}).tooLong(strings.Repeat("a", defaultMaxText)) {
		t.Error("a text at the default limit is too long")
	}
	if !(Store{}).tooLong(strings.Repeat("a", defaultMaxText+1)) {
		t.Error("a text past the default limit is not too long")
	}
	if (Store{MaxText: -1}).tooLong(strings.Repeat("a", 3*defaultMaxText)) {
		t.Error("no limit still limits")
	}
}

// TestTheTextLimitChoiceIsTheSetting covers the settings' select: no setting
// reads as the default choice.
func TestTheTextLimitChoiceIsTheSetting(t *testing.T) {
	a := testApp(t)
	for i, n := range maxTextChoices {
		a.store.MaxText = n
		if got := a.maxTextChoice(); got != i {
			t.Errorf("limit %d is choice %d, want %d", n, got, i)
		}
	}
	a.store.MaxText = 0
	if got := a.maxTextChoice(); got != 1 {
		t.Errorf("no setting is choice %d, want the default's", got)
	}
	if len(maxTextLabels()) != len(maxTextChoices) {
		t.Error("a choice without a label")
	}
}

// TestACopyAgainTakesItsNewSource covers the app a copy came from: copied again
// in another app it says the new one, and copied again from nowhere known it
// keeps the one it had.
func TestACopyAgainTakesItsNewSource(t *testing.T) {
	var s Store
	term := Source{ID: "com.apple.Terminal", Name: "Terminal"}
	chrome := Source{ID: "com.google.Chrome", Name: "Chrome"}
	addHistoryFrom(&s, "git status", term, 10)
	addHistoryFrom(&s, "other", term, 10)
	addHistoryFrom(&s, "git status", chrome, 10)
	if s.History[0].Body != "git status" || s.History[0].Source.ID != chrome.ID {
		t.Errorf("copied again in Chrome: %#v", s.History[0])
	}
	addHistoryFrom(&s, "other", Source{}, 10)
	if s.History[0].Body != "other" || s.History[0].Source.ID != term.ID {
		t.Errorf("copied again from an unknown app: %#v", s.History[0])
	}
	if len(s.History) != 2 {
		t.Errorf("%d copies of two texts", len(s.History))
	}
}

// TestSearchKeysMatchAsTheTextDoes covers the folded texts a search keeps
// between keystrokes: a search with them finds what one without them finds,
// over and over as the query grows and the copies change, and a copy deleted
// goes from them at the next search.
func TestSearchKeysMatchAsTheTextDoes(t *testing.T) {
	xs := []Snippet{
		{ID: "a", Body: "Git PUSH origin\n  main"},
		{ID: "b", Body: "kubectl get   pods\n-A"},
		{ID: "c", Body: "校准器 运行时：取什么数"},
		{ID: "d", Body: "İstanbul ǅemal ẞtraße"},
		{ID: "e", Title: "Docker", Body: "docker login"},
	}
	var keys searchKeys
	for _, q := range []string{"g", "gi", "git push", "push origin main", "get pods -a", "校准", "运行时：", "istanbul", "straße", "docker", "x"} {
		want := ids(matching(xs, q))
		got := ids(matchingWith(xs, q, &keys))
		keys.done()
		if strings.Join(want, ",") != strings.Join(got, ",") {
			t.Errorf("%q: found %v with the keys, %v without", q, got, want)
		}
	}
	xs = xs[:2]
	matchingWith(xs, "z", &keys)
	keys.done()
	if len(keys.kept) != 2 {
		t.Errorf("%d texts kept for two copies", len(keys.kept))
	}
}

// TestTheHistoryLengthChoices covers the lengths the settings offer: no setting
// keeps the default, two thousand; unlimited keeps every copy, the pinned or
// not, however many; and a length keeps as many.
func TestTheHistoryLengthChoices(t *testing.T) {
	if (Store{}).maxHistory() != 2000 {
		t.Errorf("no setting keeps %d", (Store{}).maxHistory())
	}
	var s Store
	s.MaxHistory = -1
	for i := 0; i < 3000; i++ {
		addHistory(&s, strings.Repeat("x", 1)+strconv.Itoa(i), s.maxHistory())
	}
	if len(s.History) != 3000 {
		t.Errorf("unlimited kept %d of 3000", len(s.History))
	}
	s.MaxHistory = 1000
	trimHistory(&s, s.maxHistory())
	if len(s.History) != 1000 {
		t.Errorf("a thousand kept %d", len(s.History))
	}
	a := testApp(t)
	a.store.MaxHistory = 0
	if got := a.maxHistoryChoiceValue(); got != 2000 {
		t.Errorf("no setting shows as %d", got)
	}
}

// TestTrimmingKeepsThePinnedWhereTheyAre covers the length limit: the oldest
// copies go, the pinned stay, and one pinned in the middle does not drag the
// ones under it along with it.
func TestTrimmingKeepsThePinnedWhereTheyAre(t *testing.T) {
	s := Store{}
	for i := 0; i < 10; i++ {
		s.History = append(s.History, Snippet{ID: fmt.Sprint(i), Updated: time.Now()})
	}
	s.History[2].Pinned = true
	s.History[7].Pinned = true
	trimHistory(&s, 5)

	// Five go, the oldest of the unpinned: 9, 8, 6, 5 and 4, which leaves the
	// two pinned where they were, 2 and 7 among 0, 1 and 3.
	want := "0 1 2 3 7"
	if got := ids(s.History); strings.Join(got, " ") != want {
		t.Errorf("the history is %q, not %q", strings.Join(got, " "), want)
	}

	// A history of pinned copies alone keeps them all, whatever the length.
	s = Store{}
	for i := 0; i < 4; i++ {
		s.History = append(s.History, Snippet{ID: fmt.Sprint(i), Pinned: true, Updated: time.Now()})
	}
	trimHistory(&s, 2)
	if len(s.History) != 4 {
		t.Errorf("%d pinned copies kept of four, with a length of two", len(s.History))
	}

	// And a length past the history drops nothing.
	s = Store{}
	for i := 0; i < 3; i++ {
		s.History = append(s.History, Snippet{ID: fmt.Sprint(i), Updated: time.Now()})
	}
	trimHistory(&s, 10)
	if len(s.History) != 3 {
		t.Errorf("%d copies kept of three, with a length of ten", len(s.History))
	}
}

// TestTheSearchCacheFollowsTheCopies covers what the fold is kept by: the copy,
// not its text, so that a copy edited is searched as it is now and not as it
// was, and a copy that has gone leaves nothing behind.
func TestTheSearchCacheFollowsTheCopies(t *testing.T) {
	xs := []Snippet{
		{ID: "a", Title: "Git", Body: "git status\n--short"},
		{ID: "b", Title: "Docker", Body: "docker login"},
	}
	var keys searchKeys
	if got := ids(matchingWith(xs, "status --short", &keys)); len(got) != 1 {
		t.Fatalf("the copy was found %d times, not once", len(got))
	}
	keys.done()

	// The same copy, edited: the search sees what it says now.
	xs[0].Body = "git diff --stat"
	if got := ids(matchingWith(xs, "status", &keys)); len(got) != 0 {
		t.Errorf("the old text is still searched: found %v", got)
	}
	keys.done()
	if got := ids(matchingWith(xs, "diff --stat", &keys)); len(got) != 1 {
		t.Errorf("the new text is not searched: found %v", got)
	}
	keys.done()

	// A copy that has gone is not kept.
	xs = xs[:1]
	matchingWith(xs, "x", &keys)
	keys.done()
	if _, ok := keys.kept["b"]; ok {
		t.Error("a copy that has gone is still folded")
	}
	if len(keys.kept) != 1 {
		t.Errorf("%d copies folded of the one left", len(keys.kept))
	}
}
