package main

import (
	"fmt"
	"math"
	"strings"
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
	want := int(math.Ceil(maxVisibleRows * lineText))
	if extra > want+maxVisibleRows*4 {
		t.Errorf("the two-line panel is %d taller than the single-line one, and a line is %.1f", extra, lineText)
	}
}

// TestTheRowsStayPutAsThePanelOpens covers the frame a panel opens on: whether
// a row's text was cut is known only once it is laid out, so the first frame
// draws the rows without the mark of a cut row. Where the mark took a line of
// its own, that frame's rows were shorter and the next pushed them down, a
// jump each time the panel opened.
func TestTheRowsStayPutAsThePanelOpens(t *testing.T) {
	make := func() *app {
		a := testApp(t)
		a.store.History = nil
		for i, b := range []string{
			"MARK0 short",
			"MARK1 " + strings.Repeat("long text ", 30),
			"MARK2 a\nMARK2 " + strings.Repeat("wide ", 40),
			"MARK3 a\nb\nc\nd",
			"MARK4 short",
		} {
			a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i), Body: b,
				Updated: time.Now().Add(-time.Duration(i) * time.Minute)})
		}
		a.store.PanelH = 0
		a.refresh()
		return a
	}
	places := func(a *app, tt *ui.Tester) []ui.Rect {
		var out []ui.Rect
		for i := range a.rows {
			r, _ := tt.Find(a.rowShapes[i].text)
			out = append(out, r)
		}
		return out
	}
	settled := make()
	ts := ui.NewTester(settled.view, panelWidth, settled.panelHeight())
	ts.Frame()

	// Every frame as the first: nothing known yet of what was cut. The key
	// changes each frame so the layout keeps nothing of the last.
	first, pass := make(), 0
	tf := ui.NewTester(func(c *ui.Context) {
		pass++
		first.cutRows = map[string]bool{}
		ui.Column(c).Key(fmt.Sprint("frame", pass)).Grow(1).Children(func() { first.view(c) })
		first.cutRows = map[string]bool{}
	}, panelWidth, first.panelHeight())
	tf.Frame()

	want, got := places(settled, ts), places(first, tf)
	for i := range want {
		if want[i].Y != got[i].Y || want[i].H != got[i].H {
			t.Errorf("row %d is at %.1f+%.1f as the panel opens and %.1f+%.1f after", i, got[i].Y, got[i].H, want[i].Y, want[i].H)
		}
	}
}
