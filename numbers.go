package main

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// firstNumbers is how many rows ⌘1…⌘9 reach: past the ninth there is no
// shortcut, and a number would be a decoration that says nothing.
const firstNumbers = 9

// rowNumber draws the number of row i, which is also its shortcut while it has
// one.
//
// The numbers are a hint, not a label: they show while ⌘ is held, when the user
// is about to pick a row by its number, and stay faintly out of the way
// otherwise. Their place is kept either way, as wide as the widest number the
// list can show, so that holding ⌘ moves nothing.
func (a *app) rowNumber(c *ui.Context, i int, t *ui.Theme) {
	width := float32(numberWidth(a.numberWidth()))
	// A row past the ninth has no shortcut: its place stays, its number does
	// not, so that the column ends where the shortcuts do.
	if i >= firstNumbers {
		ui.Box(c).Width(width).Height(1).Shrink(0)
		return
	}
	held := a.modifiers&ui.Cmd != 0
	alpha := float32(0)
	if held {
		alpha = 1
	} else if i == a.selected {
		// The chosen row keeps its number readable: it is the one the user is
		// looking at, and ⌘⏎ on it is worth knowing.
		alpha = .45
	}
	// The number is keyed by the row it numbers, so a frame that only moves the
	// pointer reuses its element rather than building a new one.
	ui.Text(c, strconv.Itoa(i+1)).FontSize(11).TextColor(t.TextMuted).
		SingleLine().Width(width).Shrink(0).Opacity(alpha)
}

// numberWidth is the room the numbers take, as many digits as the list can
// number: a list of a hundred rows needs three.
func (a *app) numberWidth() int {
	return len(strconv.Itoa(len(a.rows)))
}
