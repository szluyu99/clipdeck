package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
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
	if a.cardItem.ID != "" && x.ID == a.cardItem.ID {
		// Back on the row the card shows, from the card: the card is still its
		// own, with nothing to wait for.
		a.drawCard(c, said)
		return
	}
	if a.cardItem.ID != "" {
		// Another row: the card sits on its own row with no gap, so the
		// pointer going to it is never on another. It has gone elsewhere, and
		// the card goes at once.
		a.cardItem, a.cardHovered, a.cardRect = Snippet{}, false, ui.Rect{}
	}
	if wait := a.hoverDelay() - now.Sub(a.hoverSince); wait > 0 {
		c.After(wait)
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

// hideCard puts the hover card away.
func (a *app) hideCard() {
	a.hoverKey, a.cardHovered = "", false
	a.cardItem = Snippet{}
	a.cardJSON = cardJSON{}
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
					if len(x.Files) > 0 {
						size = locales.CardFiles(len(x.Files))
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
					switch a.kindOf(x) {
					case groupColor:
						if col, ok := parseColor(x.Body); ok {
							ui.Box(c).Height(72).Radius(8).Background(ui.RGBA(col.r, col.g, col.b, float32(col.a))).Border(1, t.Text.Alpha(.15))
							for _, v := range []string{col.hex(), col.rgb(), col.hsl()} {
								ui.Text(c, v).Font("monospace").FontSize(12).Selectable()
							}
							return
						}
					case groupJSON:
						// Laid out once for the card, not every frame it draws.
						if a.cardJSON.id != x.ID || a.cardJSON.body != x.Body {
							pretty, err := prettyJSON(x.Body)
							if err != nil {
								pretty = x.Body
							}
							a.cardJSON = cardJSON{x.ID, x.Body, pretty}
						}
						body, cut := previewText(a.cardJSON.pretty, a.store.previewChars())
						ui.Text(c, body).Font("monospace").FontSize(12).LineHeight(1.35).Selectable()
						if cut {
							ui.Text(c, said.cardCut).FontSize(11).TextColor(t.TextMuted)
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
		was := a.cardHovered
		a.cardHovered = card.Hovered()
		a.cardRect = card.Bounds()
		if !a.cardHovered {
			// The pointer may be over the card a frame before it says so: the
			// bounds answer now, where the hover lags behind a frame.
			a.cardHovered = a.pointerOn(a.cardRect)
		}
		if was && !a.cardHovered {
			// The pointer left the card. The rows built this frame still took
			// it for on the card, and passed it by: the next frame, now, has
			// the row under it take the choice and the card go, rather than
			// whenever the pointer moves again.
			c.Invalidate()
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

// onCard says whether the pointer is on the card now: where the panel has a
// window, by where the pointer is, which does not lag a frame as the card's
// hover does; under a test, by the hover.
func (a *app) onCard() bool {
	if a.cardItem.ID == "" {
		return false
	}
	if a.win != nil {
		return a.pointerOn(a.cardRect)
	}
	return a.cardHovered
}

// cardJSON is the JSON the card shows, laid out: the copy it was made from,
// and the text.
type cardJSON struct {
	id, body, pretty string
}
