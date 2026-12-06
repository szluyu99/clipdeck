package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A copy is remembered by when as often as by what: "the thing I copied
// yesterday". The filter bar narrows the history to a span of days, counted
// as the calendar counts them, from midnight: today, yesterday, the last
// seven days, the last thirty.
const (
	whenAll = iota
	whenToday
	whenYesterday
	whenWeek
	whenMonth
)

var whenChoices = []int{whenAll, whenToday, whenYesterday, whenWeek, whenMonth}

// whenLabel names a span as the filter bar shows it.
func whenLabel(w int) string {
	switch w {
	case whenToday:
		return locales.WhenToday()
	case whenYesterday:
		return locales.WhenYesterday()
	case whenWeek:
		return locales.WhenWeek()
	case whenMonth:
		return locales.WhenMonth()
	}
	return locales.WhenAll()
}

// whenSpan is the span w covers at now, from its start up to before its end.
func whenSpan(w int, now time.Time) (from, to time.Time) {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	tomorrow := today.AddDate(0, 0, 1)
	switch w {
	case whenToday:
		return today, tomorrow
	case whenYesterday:
		return today.AddDate(0, 0, -1), today
	case whenWeek:
		return today.AddDate(0, 0, -6), tomorrow
	case whenMonth:
		return today.AddDate(0, 0, -29), tomorrow
	}
	return time.Time{}, time.Time{}
}

// keepWhen keeps the copies of xs made within the span w at now.
func keepWhen(xs []Snippet, w int, now time.Time) []Snippet {
	if w == whenAll {
		return xs
	}
	from, to := whenSpan(w, now)
	kept := make([]Snippet, 0, len(xs))
	for _, x := range xs {
		if !x.Updated.Before(from) && x.Updated.Before(to) {
			kept = append(kept, x)
		}
	}
	return kept
}

// timed reports whether the history is narrowed to a span of days.
func (a *app) timed() bool { return a.tab == tabHistory && a.when != whenAll }

// narrowed reports whether the history is narrowed by more than the query
// and the kind: to an app, or to a span of days.
func (a *app) narrowed() bool { return a.filtering() || a.timed() }

// setWhen narrows the history to the span w.
func (a *app) setWhen(w int) {
	if a.when == w {
		return
	}
	a.when = w
	a.afterFrom()
}

// whenChip is the filter bar's choice of span: the span shown, which opens a
// menu of the others.
func (a *app) whenChip(c *ui.Context, t *ui.Theme) {
	if a.tab != tabHistory {
		return
	}
	label := whenLabel(a.when) + " ▾"
	color := t.TextMuted
	box := ui.Box(c).Height(20).Padding(0, 6).Radius(5).TabStop(false).Label(locales.WhenButton()).KeepFocus()
	if a.when != whenAll {
		color = t.Accent
		box = box.Background(t.Accent.Alpha(.12))
	}
	if box.Hovered() && a.when == whenAll {
		color = t.Text
	}
	box.Children(func() { ui.Text(c, label).FontSize(12).TextColor(color).SingleLine() })
	box.Menu(func(m *ui.Menu) {
		for _, w := range whenChoices {
			if m.Item(whenLabel(w)).Checked(a.when == w).Chosen() {
				a.later(func() { a.setWhen(w) })
			}
		}
	})
}
