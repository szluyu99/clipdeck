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
// Every row is numbered: the column is what tells one row from the next as the
// eye runs down the list, and the numbers of the first nine are the shortcuts
// ⌘1…⌘9, which holding ⌘ says by darkening them. A row past the ninth has no
// shortcut and is drawn faintly, so that the column still reads as one list
// rather than stopping halfway.
func (a *app) rowNumber(c *ui.Context, i int, t *ui.Theme) {
	width := float32(numberWidth(a.numberWidth()))
	alpha := a.rowNumberAlpha(i)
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

// rowNumberAlpha is how bright the number of row i is drawn: the tests ask it,
// and the rule lives in one place.
func (a *app) rowNumberAlpha(i int) float32 {
	held := a.modifiers&ui.Cmd != 0
	switch {
	case i >= firstNumbers:
		return .3
	case held:
		return 1
	case i == a.selected:
		return .8
	}
	return .55
}
