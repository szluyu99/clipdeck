package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
	"strings"
	"time"
)

// defaultHoverDelay is how long the pointer rests on a row before its card
// shows, unless the settings say otherwise.
const defaultHoverDelay = 300 * time.Millisecond

// hoverDelay is the wait before a preview shows; negative: no preview.
func (a *app) hoverDelay() time.Duration {
	switch ms := a.store.HoverDelayMs; {
	case ms < 0:
		return -1
	case ms == 0:
		return defaultHoverDelay
	default:
		return time.Duration(ms) * time.Millisecond
	}
}

// hoverCard shows the whole of the row the pointer rests on, in a card at
// the right of the panel, next to the row and never on it: above it where
// there is room, below it otherwise. Where it is depends on the row alone,
// not on where the pointer is on it, so it does not move as the pointer does.
// Once shown, it stays while the pointer crosses other rows on its way to
// it, until one of them is rested on as long; on the card it stays, to be
// read and scrolled.
//
// A row whose text shows whole, as most copies are short, has nothing more
// to show: resting on it puts the card away instead (wants false).
func (a *app) hoverCard(c *ui.Context, said *labels, x Snippet, wants bool) {
	now := c.Now()
	if x.ID != a.hoverKey {
		a.hoverKey, a.hoverSince = x.ID, now
		a.pendingRect = a.rowRect
	}
	if a.cardItem.ID != "" && x.ID != a.cardItem.ID && !a.inCorridor(a.hoverX, a.hoverY) {
		// Another row, away from the way to the card: the pointer went
		// somewhere else, and the card goes at once.
		a.cardItem, a.cardHovered, a.cardRect = Snippet{}, false, ui.Rect{}
		a.selectID(x.ID)
	}
	if a.cardItem.ID != "" && x.ID == a.cardItem.ID {
		// Back on the row the card shows, from the card or the way to it: the
		// card is still its own, with nothing to wait for. Waiting again, as
		// for a row newly rested on, left the card away until it came back.
		a.drawCard(c, said)
		return
	}
	if wait := a.hoverDelay() - now.Sub(a.hoverSince); wait > 0 {
		c.After(wait)
		if a.cardItem.ID != "" {
			// The pointer is crossing another row on the way to the card: the
			// card stays where it is, and the row has not taken the choice,
			// until the pointer rests on it.
			a.drawCard(c, said)
		}
		return
	}
	// Rested on: the row is the one pointed at, card or not.
	a.selectID(x.ID)
	if !wants {
		a.cardItem, a.cardHovered = Snippet{}, false
		return
	} else if a.cardItem.ID != x.ID || a.cardAnchor != a.pendingRect {
		a.cardItem, a.cardAnchor = x, a.pendingRect
	}
	a.drawCard(c, said)
}

// needsPreview reports whether the card has more to show than the row:
// a picture, text of several lines, or a line the row cut short.
func needsPreview(x Snippet, cut bool) bool {
	return x.Image != "" || cut || strings.Contains(strings.TrimSpace(x.Body), "\n")
}

// hideCard puts the hover card away.
func (a *app) hideCard() {
	a.hoverKey, a.cardHovered = "", false
	a.cardItem = Snippet{}
	// The big picture of the card is up to 4 MB decoded: it goes with it.
	a.pictures = nil
}

func (a *app) drawCard(c *ui.Context, said *labels) {
	x, r := a.cardItem, a.cardAnchor
	t := c.Theme()
	w, h := c.Size()
	// No gap between the card and its row: the pointer going from one to the
	// other is never on neither.
	const cardW, gap, margin = float32(340), float32(0), float32(8)
	left := w - cardW - margin
	above, below := r.Y-gap-margin, h-(r.Y+r.H)-gap-margin
	fromBottom := above >= below
	slide := float32(6)
	if !fromBottom {
		slide = -6
	}
	ui.Overlay(c, func() {
		card := ui.Column(c.Key("hover-" + x.ID)).Absolute().Left(left).Width(cardW)
		if fromBottom {
			card = card.Bottom(h - r.Y + gap).MaxHeight(above)
		} else {
			card = card.Top(r.Y + r.H + gap).MaxHeight(below)
		}
		card.Padding(12, 14).Gap(6).Radius(10).
			Background(t.Surface).Border(1, t.Border).
			Shadow(0, 6, 22, 0, ui.RGBA(0, 0, 0, 0.18)).
			AttachedOrigin().
			Transition(ui.ElementTransition{
				Duration: 150 * time.Millisecond, ExitDuration: 100 * time.Millisecond,
				Enter: &ui.Motion{Y: slide, Scale: 0.98},
				Exit:  &ui.Motion{Y: slide, Scale: 0.98},
			}).
			Children(func() {
				ui.Row(c).Gap(8).Shrink(0).Children(func() {
					title, size := x.Title, locales.CardChars(len([]rune(x.Body)))
					if x.Image != "" {
						title, size = said.cardPicture, locales.CardPictureSize(x.W, x.H)
					}
					ui.Text(c, title).FontSize(11).TextColor(t.TextMuted).MaxLines(1).Grow(1)
					ui.Text(c, size).FontSize(11).TextColor(t.TextMuted)
				})
				ui.Scroll(c).Shrink(1).Scrollbars(true).Children(func() {
					if x.Image != "" {
						if b := a.picture(x.Image); b != nil {
							ui.Image(c, b).Width(cardW - 28).Fit(ui.Contain)
						}
						return
					}
					body, cut := previewText(x.Body, a.store.previewChars())
					ui.Text(c, body).FontSize(12.5).LineHeight(1.4).Selectable()
					if cut {
						ui.Text(c, said.cardCut).FontSize(11).TextColor(t.TextMuted)
					}
				})
			})
		a.cardHovered = card.Hovered()
		a.cardRect = card.Bounds()
		if !a.cardHovered {
			// The pointer may be over the card a frame before it says so: the
			// bounds answer now, where the hover lags behind a frame.
			a.cardHovered = a.pointerOn(a.cardRect)
		}
	})
}

// pointerOn says whether the pointer is over r, a rectangle of the panel.
func (a *app) pointerOn(r ui.Rect) bool {
	if a.win == nil || r.W <= 0 || r.H <= 0 {
		return false
	}
	b := a.win.Bounds()
	p := mygo.Screen.CursorScreenPoint()
	x, y := float32(p.X-b.X), float32(p.Y-b.Y)
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// corridorSlack is how far past the card's sides the way to it reaches, in
// points: a hand moving up or down to the card does not keep to its edges.
const corridorSlack = float32(24)

// inCorridor reports whether a point in the panel is on the way between the row
// the card previews and the card. Beside the card it is the card's width, a
// little wider; on the row it is the row; across the rows between them its
// sides slant from the card's to the row's, as a rubber band round the two.
// Going to the card the hand aims at the card, coming back it aims at the
// row's text on the left, and both stay inside. Round the card's side, or past
// the two, the pointer has gone elsewhere.
func (a *app) inCorridor(x, y float32) bool {
	card, row := a.cardRect, a.cardAnchor
	if card.W <= 0 || row.H <= 0 {
		return false
	}
	if y >= row.Y && y <= row.Y+row.H {
		return x >= row.X && x <= row.X+row.W
	}
	cl, cr := card.X-corridorSlack, card.X+card.W+corridorSlack
	// The card's far edge, and the row's edge facing the card: the way's sides
	// slant from the card's at the one to the row's at the other. A card that
	// sits on its row starts the slant beside it; one apart from its row has
	// the card's width beside it and slants across the rows between.
	far, near := card.Y, row.Y
	if card.Y > row.Y {
		far, near = card.Y+card.H, row.Y+row.H
	}
	if (y-far)*(y-near) > 0 {
		return false // past the two
	}
	f := (y - far) / (near - far)
	// Beside the card, the hand leaving its side heads for the row: half the
	// card's height, near the row, slants; the half far from it keeps to the
	// card's width, so going round the card's side is still going elsewhere.
	f = min(max((f-0.5)*2, 0), 1)
	return x >= cl+f*(row.X-cl) && x <= cr+f*(row.X+row.W-cr)
}

// pointerInPanel is where the pointer is, in the panel's points, and whether
// the panel has a window to ask.
func (a *app) pointerInPanel() (x, y float32, ok bool) {
	if a.win == nil {
		return 0, 0, false
	}
	b := a.win.Bounds()
	p := mygo.Screen.CursorScreenPoint()
	return float32(p.X - b.X), float32(p.Y - b.Y), true
}
