package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// chosenMark is the identity the chosen row's colour shares with itself from
// row to row: the same element, showing somewhere else.
type chosenMark struct{}

// choiceGlide is how the chosen row's colour goes from the row it was on to
// the row the choice reached. It is a curve and not a spring: a mark that
// overshoots and comes back says the choice arrived somewhere it did not.
// Short, because the keys are pressed again before it lands, and the mark
// should be where the next press starts from.
var choiceGlide = ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut}

// chosenHighlight draws the colour of the chosen row, inside the row and
// under what it draws.
//
// It is one element that goes from row to row (ElementTransition's Match)
// rather than a colour on each row, which fades out of the row the choice
// left while it fades into the row it reached: pressed twice quickly, that
// leaves two half-lit rows with no mark between them. One element sliding
// keeps the eye on the choice wherever it goes.
//
// It takes no room: it is absolute, filling the row it is in, and under the
// row's own children. Under them, the text keeps the contrast it has on the
// panel, and the mark only says where the choice is.
func chosenHighlight(c *ui.Context, t *ui.Theme) {
	ui.Box(c).
		Absolute().Left(0).Top(0).Right(0).Bottom(0).
		// Under the row's children: a negative z-index paints an element
		// under its siblings, which the text, the number and the buttons are.
		ZIndex(-1).
		Radius(6).
		Background(t.Accent.Alpha(.14))
}

// tabKey is what the list is keyed by: the tab it shows, so that turning to
// the other tab is the list coming in rather than the same one's rows
// changing.
type tabKey int

// tabGlide is how one list gives way to the other. It is short and it moves
// a little: the panel is a place to read, and a list that flew in would be
// read after it stopped rather than as it came.
var tabGlide = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}

// tabSlide is how the list of the tab being shown comes in, and how the one
// it replaces goes: from the side the tab lies on, as the tab's own row is
// read left to right, so that turning to the snippets comes from the right
// and turning back from the left. The two lists are one element in the same
// place, keyed by the tab, so the one replaced leaves as the other arrives.
func tabSlide(dir int) ui.ElementTransition {
	if dir == 0 {
		// The tab did not change: the rows changed under it, which is not
		// the list coming in. A negative Duration is the one that moves
		// nothing: the zero Transition is how a change animates by default.
		return ui.ElementTransition{Duration: -1}
	}
	// The tabs are drawn history then snippets, left to right: turning to
	// the snippets, the list comes in from the right and the one it replaces
	// leaves to the left, as turning a page does; turning back, the other
	// way.
	from, to := float32(10), float32(-10)
	if dir < 0 {
		from, to = to, from
	}
	return ui.ElementTransition{
		Animation: &tabGlide,
		Enter:     &ui.Motion{X: from, Opacity: 0},
		Exit:      &ui.Motion{X: to, Opacity: 0},
	}
}

// rowGlide is how the rows go to their places as rows come, go or move
// around them. A curve, not a spring: a row that overshoots and settles
// again draws a list that wobbles when a copy is deleted. Short, because the
// rows are jumping to their places once and the list should be still before
// the next key.
var rowGlide = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
