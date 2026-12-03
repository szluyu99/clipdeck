package main

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestTheChoiceSlides covers the chosen row's colour as one mark that goes
// from row to row: a colour fading out of one row while another fades in
// leaves no mark between them when the keys are pressed twice quickly, where
// one mark that travels tells the eye where the choice went.
func TestTheChoiceSlides(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	// Rows of one line each and of one height, so that where the mark is says
	// which row it is on without measuring the text.
	for i := 0; i < 6; i++ {
		a.store.History = append(a.store.History, Snippet{
			ID:      string(rune('a' + i)),
			Body:    "一行 " + string(rune('a'+i)),
			Updated: time.Now().Add(-time.Duration(i) * time.Minute)})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()

	// The colours of a chosen row and of one that is not, read from the frame
	// the panel opens on, where the first row is chosen.
	chosen, plain, ok := markColors(tt)
	if !ok {
		t.Fatal("the chosen row and the plain one are not told apart")
	}
	band := func() (lo, hi int) { return markBand(tt, chosen, plain) }

	lo, hi := band()
	if lo < 0 {
		t.Fatal("no row is lit")
	}
	first, ok := tt.Find("一行 a")
	if !ok {
		t.Fatal("the first row is not drawn")
	}
	// The mark fills its row, above and below the text it draws.
	if float32(lo) > first.Y || first.Y-float32(lo) > 24 {
		t.Errorf("the mark starts at y=%d, the first row's text at %d", lo, int(first.Y))
	}
	firstTop := float32(lo)

	// Down: the mark is on its way between the two rows, in one piece.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.selected != 1 {
		t.Fatalf("the choice is %d, want 1", a.selected)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	lo, _ = band()
	if lo < 0 || float32(lo) <= firstTop {
		t.Errorf("halfway, the mark is at y=%d, not below where it was, %d", lo, int(firstTop))
	}

	// Once over, it is the row the choice reached, and nothing else is lit.
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	lo, hi = band()
	if lo < 0 {
		t.Fatal("once over, no row is lit")
	}
	row, found := tt.Find("一行 b")
	if !found {
		t.Fatal("the second row is not drawn")
	}
	if float32(lo) < row.Y-14 || float32(lo) > row.Y+14 {
		t.Errorf("once over, the mark is at y=%d, the chosen row at %d", lo, int(row.Y))
	}
	if held := hi - lo; held > 60 {
		t.Errorf("the mark covers %d points, more than one row", held)
	}

	// Pressed again quickly, it is one mark still: not two half-lit rows with
	// nothing between them.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	bands := markBands(tt, chosen, plain)
	if len(bands) != 1 {
		t.Errorf("two presses leave %d lit bands, want 1: %v", len(bands), bands)
	}
	// And what is lit is as lit as a row at rest: a colour going out of one
	// row and into another shows both at half strength, where a mark that
	// travels keeps its own.
	if !litAtFull(tt, chosen, plain) {
		t.Error("the mark on its way is drawn paler than a chosen row")
	}
}

// litAtFull reports whether the mark shows somewhere at the strength it rests
// at.
func litAtFull(tt *ui.Tester, chosen, plain color.RGBA) bool {
	img := tt.Image()
	_, h := img.Bounds().Max.X, img.Bounds().Max.Y
	for y := 0; y < h; y++ {
		if nearColor(img.RGBAAt(17, y), chosen) && !nearColor(img.RGBAAt(17, y), plain) {
			return true
		}
	}
	return false
}

// markColors reads the colour a chosen row shows at the left of its text,
// and that of one that is not chosen, from the frame the panel opens on.
func markColors(tt *ui.Tester) (chosen, plain color.RGBA, ok bool) {
	img := tt.Image()
	first, found := tt.Find("一行 a")
	if !found {
		return chosen, plain, false
	}
	fourth, found := tt.Find("一行 d")
	if !found {
		return chosen, plain, false
	}
	chosen = img.RGBAAt(17, int(first.Y)+6)
	plain = img.RGBAAt(17, int(fourth.Y)+6)
	return chosen, plain, chosen != plain
}

// markBand is the room at the left of the rows, inside their box and left of
// their numbers, that the chosen colour fills in this frame: y from lo to hi,
// or -1 when nothing is lit.
func markBand(tt *ui.Tester, chosen, plain color.RGBA) (lo, hi int) {
	bands := markBands(tt, chosen, plain)
	if len(bands) == 0 {
		return -1, -1
	}
	return bands[0][0], bands[0][1]
}

// markBands is every band of the chosen colour down that column, each as its
// first and last y.
func markBands(tt *ui.Tester, chosen, plain color.RGBA) [][2]int {
	img := tt.Image()
	_, h := img.Bounds().Max.X, img.Bounds().Max.Y
	var bands [][2]int
	open := -1
	for y := 0; y < h; y++ {
		p := img.RGBAAt(17, y)
		lit := nearColor(p, chosen) && !nearColor(p, plain)
		switch {
		case lit && open < 0:
			open = y
		case !lit && open >= 0:
			bands = append(bands, [2]int{open, y - 1})
			open = -1
		}
	}
	if open >= 0 {
		bands = append(bands, [2]int{open, h - 1})
	}
	// The lines between the rows cross the mark, and the edges of what it
	// fills are drawn a shade off: bands a few points apart are one mark.
	merged := bands[:0]
	for _, b := range bands {
		if n := len(merged); n > 0 && b[0]-merged[n-1][1] <= 4 {
			merged[n-1][1] = b[1]
			continue
		}
		merged = append(merged, b)
	}
	return merged
}

// nearColor says whether two colours are within a step of each other, which
// the antialiasing of one band's edges and a colour read as it was drawn are.
func nearColor(a, b color.RGBA) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= 3 && d(a.G, b.G) <= 3 && d(a.B, b.B) <= 3
}
