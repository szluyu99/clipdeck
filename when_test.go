package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// TestSpansAreCalendarDays covers the spans' edges: today from midnight,
// yesterday the day before it, seven days today and the six before.
func TestSpansAreCalendarDays(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 30, 0, 0, time.Local)
	xs := []Snippet{
		{ID: "now", Updated: now},
		{ID: "late-yesterday", Updated: now.Add(-31 * time.Minute)},
		{ID: "six-days", Updated: time.Date(2026, 11, 30, 9, 0, 0, 0, time.Local)},
		{ID: "seven-days", Updated: time.Date(2026, 11, 29, 23, 59, 0, 0, time.Local)},
	}
	ids := func(w int) (out []string) {
		for _, x := range keepWhen(xs, w, now) {
			out = append(out, x.ID)
		}
		return out
	}
	for w, want := range map[int][]string{
		whenToday:     {"now"},
		whenYesterday: {"late-yesterday"},
		whenWeek:      {"now", "late-yesterday", "six-days"},
		whenMonth:     {"now", "late-yesterday", "six-days", "seven-days"},
		whenAll:       {"now", "late-yesterday", "six-days", "seven-days"},
	} {
		if got := ids(w); len(got) != len(want) || got[0] != want[0] || got[len(got)-1] != want[len(want)-1] {
			t.Errorf("%s keeps %q, want %q", whenLabel(w), got, want)
		}
	}
}

// TestTheHistoryIsNarrowedToADay covers the filter bar's time chip: its menu
// narrows the history, the panel opens on all of it again, and Escape lets
// the span go before it puts the panel away.
func TestTheHistoryIsNarrowedToADay(t *testing.T) {
	a := testApp(t)
	a.store.History = append(a.store.History, Snippet{ID: "old", Body: "前天的", Updated: time.Now().AddDate(0, 0, -2)})
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if err := tt.Click(locales.WhenButton()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(locales.WhenToday()); err != nil {
		t.Fatalf("%v: the menu has %q", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if a.when != whenToday || len(a.rows) != 3 || tt.HasText("前天的") {
		t.Fatalf("today shows %d rows, when %d", len(a.rows), a.when)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.when != whenAll || len(a.rows) != 4 {
		t.Fatalf("Escape left the span %d, %d rows", a.when, len(a.rows))
	}
	a.setWhen(whenYesterday)
	a.resetSearch()
	if a.when != whenAll {
		t.Error("the panel opens narrowed to a span")
	}
}
