package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// flashFor is how long a row says it was copied. It is read, not studied: a
// copy is answered by the panel going away or by the paste it makes, and the
// mark is for the panel that stays open, where nothing else says the press
// did anything.
const flashFor = 450 * time.Millisecond

// flashSettle is how long the mark takes to come and go: the row already
// changed as it was copied, and the mark is the second half of one legible
// moment, not an arrival of its own.
const flashSettle = 110 * time.Millisecond

// tickFlash starts and ends a mark by the frame's clock, the one every
// animation is timed by: a copy is not a frame, so the mark is timed from the
// first frame that shows it rather than from the wall clock the copy ran on,
// which is another clock the window does not answer to.
//
// It goes by that clock rather than by a timer because the app is not asked
// for frames while it sits still: a timer would be one more thing to keep
// while the panel is open, and to drop when it is not.
func (a *app) tickFlash(now time.Time) {
	if a.flashID == "" {
		return
	}
	if a.flashFresh {
		// This frame is the one that shows it first.
		a.flashAt, a.flashFresh = now, false
		return
	}
	if now.Sub(a.flashAt) >= flashFor {
		a.flashID = ""
	}
}

// flashMark says the row was copied, in the room the row's actions leave
// beside the number: the row that was just copied is the one whose card or
// paste is on its way, and the mark is where the eye already is.
//
// It is drawn only while the panel stays open. When the copy puts the panel
// away the row is gone before a mark on it could be seen, and when the copy
// pastes, the paste is the answer.
func (a *app) flashMark(c *ui.Context, id string, t *ui.Theme) {
	// The mark comes in and goes out by the frame it is built in: a mark that
	// appeared whole would read as part of the row.
	fade := ui.ElementTransition{
		Duration:     flashSettle,
		Ease:         ui.EaseOut,
		Colors:       true,
		Position:     true,
		Size:         true,
		Enter:        &ui.Motion{Opacity: 0, Scale: .8},
		Exit:         &ui.Motion{Opacity: 0, Scale: .8},
		ExitDuration: flashSettle,
	}
	ui.Row(c).Key(flashKey(id)).Width(actionsWidth).Shrink(0).Justify(ui.End).
		AlignItems(ui.Center).Transition(fade).Children(func() {
		ui.Icon(c, checkIcon).Size(13, 13).TextColor(t.Accent)
	})
}

// flashKey keys the mark of a row: the same row copied twice in a row is one
// mark that stays, not two that cross.
type flashKey string

var checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m4 12.5 5 5L20 6.5"/></svg>`))
