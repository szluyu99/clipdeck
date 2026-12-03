package main

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// cardRect is where the card is, found by the copy it shows.
func cardRect(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	r, ok := tt.Find(longBody)
	if !ok {
		t.Fatalf("card missing: %q", tt.Texts())
	}
	return r
}

func TestHoverCardShowsAboveThePointer(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	if cardShown(a) {
		t.Fatal("card shows before any hover")
	}
	r, ok := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	if !ok {
		t.Fatalf("row missing: %q", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if cardShown(a) {
		t.Fatal("card shows at once; want it after the delay")
	}
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	if !cardShown(a) || !tt.HasText("字") {
		t.Fatalf("card missing after the hover delay: %q", tt.Texts())
	}
	// The card sits above the pointer, so the rows below it stay in sight.
	box, ok := tt.Find("结尾标记XYZ")
	if ok && box.Y > r.Y+r.H/2 {
		t.Errorf("the card starts at y=%.0f, below the pointer at y=%.0f", box.Y, r.Y+r.H/2)
	}
	tt.Move(5, 5)
	tt.Advance(400 * time.Millisecond)
	if cardShown(a) {
		t.Errorf("card stays after the pointer left: %q", tt.Texts())
	}
}

func TestPointerChoosesAndKeysHideThePreview(t *testing.T) {
	a := testApp(t)
	a.store.History[1].Body = "第二条\n尾"
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	r, ok := tt.Find(shapeOf(Snippet{Body: "第二条\n尾"}).text)
	if !ok {
		t.Fatalf("row missing: %q", tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.selected != 1 {
		t.Fatalf("the pointer on the second row chose %d", a.selected)
	}
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("5 字") {
		t.Fatalf("no preview of the hovered row: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if a.selected != 2 {
		t.Errorf("Down with the pointer resting chose %d, want 2", a.selected)
	}
	if tt.HasText("5 字") {
		t.Errorf("the preview stayed after the keys moved: %q", tt.Texts())
	}
	// The pointer resting where it is does not take the choice back.
	tt.Frame()
	if a.selected != 2 {
		t.Errorf("the resting pointer took the choice back: %d", a.selected)
	}
}

// TestEditASnippetInThePanel covers ⌘E: the panel becomes the editor of the
// snippet, its title and its text, and comes back to its rows after.

func TestCardStaysPutWhilePointerMovesOnRow(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	tt.Move(r.X+20, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	before := cardRect(t, tt)
	tt.Move(r.X+200, r.Y+r.H/2+3)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if after := cardRect(t, tt); after != before {
		t.Fatalf("card moved with the pointer: %v → %v", before, after)
	}
}

func TestRowsKeepTheirPlaceAsTheChoiceMoves(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	r1, _ := tt.Find("第二条")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if r2, _ := tt.Find("第二条"); r2.Y != r1.Y || r2.X != r1.X {
		t.Fatalf("row moved when chosen: %v → %v", r1, r2)
	}
}

func TestCardSitsRightWhereverThePointerIs(t *testing.T) {
	for _, dx := range []float32{20, 200} {
		a := testApp(t)
		tt := ui.NewTester(a.view, panelWidth, 420)
		r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
		tt.Move(r.X+dx, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(defaultHoverDelay + 50*time.Millisecond)
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		c := cardRect(t, tt)
		if c.X < panelWidth-340-20 {
			t.Errorf("pointer at +%.0f: card at x=%.0f, want it on the right", dx, c.X)
		}
	}
}

func TestCardStaysWhenThePointerGoesOntoIt(t *testing.T) {
	a := testApp(t)
	a.store.History[2].Body = "第三条\n尾"
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: "第三条\n尾"}).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	c, ok := tt.Find("5 字")
	if !ok {
		t.Fatalf("no card: %q", tt.Texts())
	}
	// Onto the card, across whatever rows lie between.
	tt.Move(c.X, c.Y+c.H/2)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("5 字") {
		t.Fatalf("the card went as the pointer came onto it: %q", tt.Texts())
	}
}

func TestLongCopiesAreCutForTheScreen(t *testing.T) {
	long := strings.Repeat("长", 100000)
	if r := rowLine(long); len(r) > 400 || !utf8.ValidString(r) {
		t.Fatalf("row line of %d bytes, valid %v", len(r), utf8.ValidString(r))
	}
	if p, cut := previewText(long, 5000); !cut || utf8.RuneCountInString(p) != 5000 || !utf8.ValidString(p) {
		t.Fatalf("preview of %d characters, cut %v", utf8.RuneCountInString(p), cut)
	}
	if p, cut := previewText("short", 5000); cut || p != "short" {
		t.Fatalf("short preview %q %v", p, cut)
	}
}

// A short copy shows whole in its row: resting on it brings no card, and
// it puts away the card of a long one the pointer came from.

func TestShortRowsHaveNoPreview(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Frame()
	if !cardShown(a) {
		t.Fatalf("no card for the long row: %q", tt.Texts())
	}
	// The card lies over the right of the rows below: the pointer goes
	// to the left of the next row.
	r, _ = tt.Find("第二条")
	tt.Move(r.X+4, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.HasText("3 字") || cardShown(a) {
		t.Errorf("a short row has a card: %q", tt.Texts())
	}
	if !needsPreview(Snippet{Image: "x.png"}, false) || !needsPreview(Snippet{Body: "a"}, true) || needsPreview(Snippet{Body: "short"}, false) {
		t.Errorf("needsPreview is wrong")
	}
}

// The pin keeps the panel as the user goes elsewhere, and after a copy.

func TestCardKeepsTheChoiceOffIt(t *testing.T) {
	a := testApp(t)
	a.store.History[0].Body = longBody
	a.store.History = append(a.store.History, Snippet{ID: "h4", Title: "四", Body: "covered row\nalso covered", Updated: time.Now().Add(-3 * time.Minute)})
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.selected != 0 {
		t.Fatalf("the hovered row is %d, want 0", a.selected)
	}
	c := cardRect(t, tt)
	// Onto the card, where a row lies beneath it.
	tt.Move(c.X+c.W/2, c.Y+c.H/2)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if a.selected != 0 {
		t.Errorf("the pointer on the card chose row %d", a.selected)
	}
	if a.cardItem.ID != a.rows[0].ID {
		t.Errorf("the card shows %q, the choice is %q", a.cardItem.ID, a.rows[a.selected].ID)
	}
}

// showCard rests the pointer on the long row until its card shows.
func showCard(t *testing.T, a *app, tt *ui.Tester) {
	t.Helper()
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !cardShown(a) {
		t.Fatalf("no card: %q", tt.Texts())
	}
}

// TestAnotherRowPutsTheCardAway covers the pointer going to another row away
// from the card — round its side, on the left of the rows: it has gone
// elsewhere, so the card goes at once and the row takes the choice.
func TestAnotherRowPutsTheCardAway(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	showCard(t, a, tt)
	r2, ok := tt.Find("第二条")
	if !ok {
		t.Fatalf("no second row: %q", tt.Texts())
	}
	tt.Move(r2.X+10, r2.Y+r2.H/2)
	tt.Frame()
	if cardShown(a) || a.cardItem.ID != "" {
		t.Errorf("the card stayed as the pointer went to a row away from it: %q", a.cardItem.ID)
	}
	if a.rows[a.selected].Body != "第二条" {
		t.Errorf("the row the pointer went to did not take the choice: %q", a.rows[a.selected].Body)
	}
}

// TestTheCardSurvivesTheWayToIt covers the way between a row and its card: a
// row crossed there, under the card, leaves the card and the choice as they
// are, and the pointer reaches the card.
func TestTheCardSurvivesTheWayToIt(t *testing.T) {
	a := testApp(t)
	// The long copy low in the list, so that its card is above it with other
	// rows between.
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "s1", Body: "短一", Updated: now},
		{ID: "s2", Body: "短二", Updated: now.Add(-1 * time.Minute)},
		{ID: "s3", Body: "短三", Updated: now.Add(-2 * time.Minute)},
		{ID: "s4", Body: "短四", Updated: now.Add(-3 * time.Minute)},
		{ID: "long", Body: longBody, Updated: now.Add(-4 * time.Minute)},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	showCard(t, a, tt)
	card, row := a.cardRect, a.cardAnchor
	if card.Y >= row.Y {
		t.Fatalf("the card is not above its row: card %v row %v", card, row)
	}
	// The card sits on its row with no gap, and covers the rows above it on
	// its width: the way to it crosses them only beside it. Up from the row
	// a little left of the card's side, onto the row above.
	x := card.X - corridorSlack/2
	tt.Move(x, row.Y-6)
	tt.Frame()
	if a.hoverKey == "long" || a.hoverKey == "" {
		t.Fatalf("the pointer is not on a row between: %q", a.hoverKey)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if !cardShown(a) || a.cardItem.ID != "long" || a.rows[a.selected].ID != "long" {
		t.Fatalf("crossing toward the card: shown %v item %q chosen %q", cardShown(a), a.cardItem.ID, a.rows[a.selected].ID)
	}
	tt.Move(card.X+card.W/2, card.Y+card.H/2)
	tt.Frame()
	tt.Frame()
	if !cardShown(a) || a.cardItem.ID != "long" || !a.cardHovered {
		t.Errorf("the card did not survive the way to it: shown %v item %q on it %v", cardShown(a), a.cardItem.ID, a.cardHovered)
	}
}

// TestACorridorRunsFromTheRowToTheCard covers its geometry: under the card's
// width, give or take, between the row and the card's far edge; not on the
// left of the rows, and not past the card.
func TestACorridorRunsFromTheRowToTheCard(t *testing.T) {
	a := &app{cardRect: ui.Rect{X: 200, Y: 40, W: 340, H: 200}, cardAnchor: ui.Rect{X: 14, Y: 300, W: 532, H: 42}}
	for _, c := range []struct {
		x, y float32
		want bool
	}{
		{370, 270, true},  // between the card and its row, under the card
		{370, 320, true},  // on the row, under the card
		{60, 320, true},   // on the row, on its text, away from the card's side
		{190, 60, true},   // a little past the card's left
		{120, 290, true},  // coming back to the row's text, the way widening to it
		{120, 250, true},  // between the card and its row, heading for the text
		{120, 120, false}, // round the card's side, its upper half
		{120, 60, false},  // round the card's side, near its far edge
		{370, 360, false}, // past the row, away from the card
		{370, 20, false},  // past the card's far edge
	} {
		if got := a.inCorridor(c.x, c.y); got != c.want {
			t.Errorf("(%v, %v) in the way: %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// TestTheChoiceAnimatesItsColour covers what the row transition is for: the
// chosen row's background fades in, and the row the choice came from fades out,
// which only those two rows animate; the other rows, whose background does not
// change, would pay for a transition every frame and show nothing for it.

// TestThePreviewLengthIsTheSetting covers the card's length: no setting shows
// the default, a choice shows that many characters — counted as characters,
// so a page of Chinese is not a third of what it says — and the settings' index
// reads back the choice.
func TestThePreviewLengthIsTheSetting(t *testing.T) {
	if (Store{}).previewChars() != defaultPreviewChars {
		t.Errorf("no setting shows %d, want %d", (Store{}).previewChars(), defaultPreviewChars)
	}
	long := strings.Repeat("长", 30000)
	for _, n := range previewChoices {
		s := Store{PreviewChars: n}
		p, cut := previewText(long, s.previewChars())
		if !cut || utf8.RuneCountInString(p) != n {
			t.Errorf("a limit of %d shows %d characters, cut %v", n, utf8.RuneCountInString(p), cut)
		}
	}
	a := testApp(t)
	for i, n := range previewChoices {
		a.store.PreviewChars = n
		if got := a.previewChoice(); got != i {
			t.Errorf("%d characters is choice %d, want %d", n, got, i)
		}
	}
	a.store.PreviewChars = 0
	if got := a.previewChoice(); got != 1 {
		t.Errorf("no setting is choice %d, want the default's", got)
	}
}

// TestTheWayBackFromTheCard covers the pointer going back from the card to its
// row's text: it leaves the card through its side, low down, and crosses the
// left of the rows beside the card on the way; the card stays, and the row
// keeps the choice.
func TestTheWayBackFromTheCard(t *testing.T) {
	a := testApp(t)
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "s1", Body: "短一", Updated: now},
		{ID: "s2", Body: "短二", Updated: now.Add(-1 * time.Minute)},
		{ID: "s3", Body: "短三", Updated: now.Add(-2 * time.Minute)},
		{ID: "s4", Body: "短四", Updated: now.Add(-3 * time.Minute)},
		{ID: "long", Body: longBody, Updated: now.Add(-4 * time.Minute)},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	showCard(t, a, tt)
	card, row := a.cardRect, a.cardAnchor
	if card.Y >= row.Y {
		t.Fatalf("the card is not above its row: card %v row %v", card, row)
	}
	tt.Move(card.X+card.W/2, card.Y+card.H/2)
	tt.Frame()
	// Out through the card's left side, low down — onto the row beside the
	// card, within the way's slack of its side — then to the row's text.
	from := [2]float32{card.X - corridorSlack/2, card.Y + card.H - 8}
	to := [2]float32{row.X + 50, row.Y + row.H/2}
	crossed := false
	for i := 1; i <= 8; i++ {
		f := float32(i) / 8
		x, y := from[0]+f*(to[0]-from[0]), from[1]+f*(to[1]-from[1])
		tt.Move(x, y)
		tt.Frame()
		tt.Advance(15 * time.Millisecond)
		if a.hoverKey != "long" && a.hoverKey != "" {
			crossed = true
		}
		if !cardShown(a) || a.cardItem.ID != "long" {
			t.Fatalf("the card went on the way back, step %d at (%.0f, %.0f) on %q", i, x, y, a.hoverKey)
		}
	}
	if !crossed {
		t.Fatal("the way back crossed no other row: the test asks nothing")
	}
	if a.rows[a.selected].ID != "long" {
		t.Errorf("the way back chose %q", a.rows[a.selected].ID)
	}
}

// TestTheCardStaysBackOnItsRow covers the pointer coming straight back from the
// card to the row it previews, across the row between: the card is drawn every
// frame of the way, and on its row, without waiting for a preview's delay again.
func TestTheCardStaysBackOnItsRow(t *testing.T) {
	a := testApp(t)
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "s1", Body: "短一", Updated: now},
		{ID: "s2", Body: "短二", Updated: now.Add(-1 * time.Minute)},
		{ID: "s3", Body: "短三", Updated: now.Add(-2 * time.Minute)},
		{ID: "s4", Body: "短四", Updated: now.Add(-3 * time.Minute)},
		{ID: "long", Body: longBody, Updated: now.Add(-4 * time.Minute)},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	showCard(t, a, tt)
	card, row := a.cardRect, a.cardAnchor
	x := card.X + card.W/2
	tail := "第三行 zeta eta theta 结尾标记XYZ"
	for y := row.Y + row.H/2; y > card.Y+card.H/2; y -= 10 {
		tt.Move(x, y)
		tt.Frame()
	}
	for y := card.Y + card.H/2; y <= row.Y+row.H/2; y += 10 {
		tt.Move(x, y)
		tt.Frame()
		if !tt.HasText(tail) {
			t.Fatalf("the card is not drawn at y=%.0f on the way back, on %q", y, a.hoverKey)
		}
	}
}
