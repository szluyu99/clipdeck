package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestThePanelComesIn covers the frame the panel is called up on: it comes
// in over 120 ms rather than appearing whole, and a panel that is already up
// stays still as it is resized or its rows change.
func TestThePanelComesIn(t *testing.T) {
	a := testApp(t)
	show := func(tt *ui.Tester) {
		// As show does when the shortcut or the menu bar calls the panel up:
		// a new frame, keyed anew, and the rows made again.
		tt.SetWindowHidden(true)
		tt.Frame()
		a.opens++
		a.resetSearch()
		a.refresh()
		tt.SetWindowHidden(false)
		tt.Frame()
	}
	// Where the text of a row shows: the frame coming in is smaller, so the
	// text is narrower and nearer the middle.
	width := func(tt *ui.Tester) (w, x float32, ok bool) {
		r, ok := tt.Find("第三条")
		return r.W, r.X, ok
	}

	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	restW, restX, ok := width(tt)
	if !ok {
		t.Fatal("the row is not drawn")
	}

	show(tt)
	if !tt.FramePending() {
		t.Error("the panel came in whole: nothing asked for the frames of the way in")
	}
	inW, inX, ok := width(tt)
	if !ok {
		t.Fatal("the row is not drawn as the panel comes in")
	}
	if !(inW < restW && inX > restX) {
		t.Errorf("coming in, the row is %v wide at %v, not smaller about the middle than %v at %v",
			inW, inX, restW, restX)
	}

	// Halfway, it is between the two.
	tt.Advance(60 * time.Millisecond)
	halfW, _, _ := width(tt)
	if !(halfW > inW && halfW < restW) {
		t.Errorf("halfway in, the row is %v wide, between %v and %v", halfW, inW, restW)
	}

	// Once over, it is still.
	tt.Advance(300 * time.Millisecond)
	if w, x, _ := width(tt); !near(w, restW) || !near(x, restX) {
		t.Errorf("once in, the row is %v wide at %v, not %v at %v", w, x, restW, restX)
	}
	if tt.FramePending() {
		t.Error("the panel still asks for frames once it is in")
	}

	// Resized while it is up, it is at the size it now has at once: a panel
	// that animated its size would trail the edge it is dragged by.
	wider := panelWidth + 40
	tt.SetSize(wider, 420)
	tt.Frame()
	resized, _, _ := width(tt)
	still := ui.NewTesterWith(a.view, wider, 420,
		ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	still.Frame()
	want, _, ok := width(still)
	if !ok {
		t.Fatal("the row is not drawn at the wider size")
	}
	if !near(resized, want) {
		t.Errorf("resized, the row is %v wide, not %v: the panel is on its way somewhere", resized, want)
	}
	if tt.FramePending() {
		t.Error("the resize started an animation")
	}
}

// TestThePanelComesInWithoutMotion covers the desktop asking for less motion:
// the panel is there at its size at once.
func TestThePanelComesInWithoutMotion(t *testing.T) {
	a := testApp(t)
	settle := func(tt *ui.Tester) {
		for i := 0; i < 20 && tt.FramePending(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	still := ui.NewTesterWith(a.view, panelWidth, 420,
		ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	still.Frame()
	settle(still)
	restW, _, ok := rectOf(still, "第三条")
	if !ok {
		t.Fatal("the row is not drawn")
	}

	still.SetWindowHidden(true)
	still.Frame()
	a.opens++
	still.SetWindowHidden(false)
	still.Frame()
	if w, _, _ := rectOf(still, "第三条"); !near(w, restW) {
		t.Errorf("without motion, the panel comes in at %v wide, not %v", w, restW)
	}
}

// near says whether two measurements are the same to the point, which is
// what a frame at rest shows and what a scaled one is a fraction of.
func near(a, b float32) bool {
	d := a - b
	return d < 1 && d > -1
}

// rectOf is the width and place of the text s, in the window's DIPs.
func rectOf(tt *ui.Tester, s string) (w, x float32, ok bool) {
	r, ok := tt.Find(s)
	return r.W, r.X, ok
}
