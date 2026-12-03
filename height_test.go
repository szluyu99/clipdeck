package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestThePanelIsTallEnoughForItsRows covers the panel against the rows it
// draws: for every kind of copy a row can be, the height the panel asks for is
// at least the height the rows and the chrome take. A panel that counts every
// row as one line cuts the last one short, which is what the rows of several
// lines caught.
func TestThePanelIsTallEnoughForItsRows(t *testing.T) {
	cases := []struct {
		name string
		body func(i int) string
	}{
		{"one line", func(i int) string { return fmt.Sprintf("MARK%d-a", i) }},
		{"two lines", func(i int) string { return fmt.Sprintf("MARK%d-a\nMARK%d-b", i, i) }},
		{"every row tall", func(i int) string { return fmt.Sprintf("MARK%d-a\nMARK%d-b", i, i) }},
	}
	for _, c := range cases {
		for _, n := range []int{1, 3, 8, 20} {
			a := testApp(t)
			a.store.History = nil
			for i := 0; i < n; i++ {
				a.store.History = append(a.store.History, Snippet{
					ID: fmt.Sprint("h", i), Body: c.body(i), Updated: time.Now()})
			}
			a.store.PanelH = 0
			a.refresh()

			h := a.panelHeight()
			tt := ui.NewTester(a.view, panelWidth, h)
			tt.Frame()

			// The rows the panel chooses to show must all be drawn: a panel
			// sized for fewer rows than it fills leaves one half drawn, which
			// is what it did while it counted each row as one line.
			shown := 0
			var first, last ui.Rect
			for i := 0; i < n; i++ {
				r, ok := tt.Find(c.body(i))
				if !ok {
					continue // above or below the list's window
				}
				if shown == 0 {
					first = r
				}
				last = r
				shown++
			}
			want := n
			if want > maxVisibleRows {
				want = maxVisibleRows
			}
			if shown < want {
				t.Errorf("%s, %d rows: %d of the %d in view are drawn at height %d",
					c.name, n, shown, want, h)
			}
			if shown > 0 {
				// A point of slack: the layout measures in fractions and the
				// panel's height is whole points.
				span := first.Y - last.Y + last.H
				if span > float32(h)+1 {
					t.Errorf("%s, %d rows: the rows take %.1f and the panel is %d",
						c.name, n, span, h)
				}
			}
		}
	}
}

// TestTheHeightFollowsWhatTheRowsDraw covers the sum itself: a panel of tall
// rows is taller than the same panel of short ones.
func TestTheHeightFollowsWhatTheRowsDraw(t *testing.T) {
	build := func(body func(i int) string) int {
		a := testApp(t)
		a.store.History = nil
		for i := 0; i < maxVisibleRows; i++ {
			a.store.History = append(a.store.History, Snippet{
				ID: fmt.Sprint("h", i), Body: body(i), Updated: time.Now()})
		}
		a.store.PanelH = 0
		a.refresh()
		return a.panelHeight()
	}
	short := build(func(i int) string { return fmt.Sprintf("MARK%d", i) })
	tall := build(func(i int) string { return fmt.Sprintf("MARK%d\nmore", i) })
	if tall <= short {
		t.Errorf("a panel of two-line rows is %d tall, one of single lines %d: not taller", tall, short)
	}
	// The extra is what the second line of each row needs, no more.
	extra := tall - short
	want := maxVisibleRows * lineText
	if extra > want+maxVisibleRows*4 {
		t.Errorf("the two-line panel is %d taller than the single-line one, and a line is %d", extra, lineText)
	}
}
