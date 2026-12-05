package main

import (
	"github.com/szluyu99/clipdeck/locales"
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
	r, ok := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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
	a.store.History[1].Body = "第二条\n中\n尾"
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	r, ok := tt.Find(shapeOf(Snippet{Body: "第二条\n中\n尾"}, defaultRowLines).text)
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
	if !tt.HasText("7 字") {
		t.Fatalf("no preview of the hovered row: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if a.selected != 2 {
		t.Errorf("Down with the pointer resting chose %d, want 2", a.selected)
	}
	if tt.HasText("7 字") {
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
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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
		r, _ := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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
	a.store.History[2].Body = "第三条\n中\n尾"
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: "第三条\n中\n尾"}, defaultRowLines).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	c, ok := tt.Find("7 字")
	if !ok {
		t.Fatalf("no card: %q", tt.Texts())
	}
	// Onto the card, across whatever rows lie between.
	tt.Move(c.X, c.Y+c.H/2)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("7 字") {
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
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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
	if (rowShape{lines: 1, total: 1}).whole(true) || !(rowShape{lines: 1, total: 1}).whole(false) || (rowShape{lines: 2, total: 3}).whole(false) {
		t.Errorf("whole is wrong")
	}
}

// The pin keeps the panel as the user goes elsewhere, and after a copy.

func TestCardKeepsTheChoiceOffIt(t *testing.T) {
	a := testApp(t)
	a.store.History[0].Body = longBody
	a.store.History = append(a.store.History, Snippet{ID: "h4", Title: "四", Body: "covered row\nalso covered", Updated: time.Now().Add(-3 * time.Minute)})
	a.version++
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}, defaultRowLines).text)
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

// TestTheCardGoesOffItsRowAndItself covers the rule now that the card sits on
// its row: the pointer leaving the row for the card keeps it, the card keeps
// it, and any other row puts it away at once, choosing that row.
func TestTheCardGoesOffItsRowAndItself(t *testing.T) {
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
	if card.Y+card.H != row.Y && card.Y != row.Y+row.H {
		t.Fatalf("the card does not sit on its row: card %v row %v", card, row)
	}
	// Up from the row onto the card: straight, no row between.
	x := card.X + card.W/2
	for y := row.Y + row.H/2; y > card.Y+card.H/2; y -= 6 {
		tt.Move(x, y)
		tt.Frame()
		if !cardShown(a) {
			t.Fatalf("the card went at y=%.0f on the way to it", y)
		}
	}
	// Round its side, onto the row above the long one: the card goes, and
	// that row is chosen.
	r4, _ := tt.Find("短四")
	tt.Move(r4.X+10, r4.Y+r4.H/2)
	tt.Frame()
	if cardShown(a) || a.cardItem.ID != "" {
		t.Errorf("the card stayed with the pointer on another row")
	}
	if a.rows[a.selected].ID != "s4" {
		t.Errorf("the row the pointer went to was not chosen: %q", a.rows[a.selected].ID)
	}
}

// TestLeavingTheCardBySideChoosesTheRow covers the pointer going off the card
// through its side onto a row beside it: the card goes in that frame, and the
// row is chosen, with no further move of the pointer.
func TestLeavingTheCardBySideChoosesTheRow(t *testing.T) {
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
	card := a.cardRect
	tt.Move(card.X+card.W/2, card.Y+card.H/2)
	tt.Frame()
	r3, _ := tt.Find("短三")
	tt.Move(card.X-6, r3.Y+r3.H/2)
	tt.Frame()
	if cardShown(a) || a.rows[a.selected].ID != "s3" {
		t.Errorf("off the card's side onto a row: card %q, chosen %q", a.cardItem.ID, a.rows[a.selected].ID)
	}
}

// TestAShortCopyShowsWholeWithNoCard covers the rows' lines: a copy of no more
// lines than the row draws is shown whole, with no mark and no card; a longer
// one says how many lines it has, and has a card; a single line cut at the
// row's end says how long it is; and drawing more lines makes the rows taller.
func TestAShortCopyShowsWholeWithNoCard(t *testing.T) {
	a := testApp(t)
	now := time.Now()
	long := strings.Repeat("很长的一行没有换行", 20)
	a.store.History = []Snippet{
		{ID: "two", Body: "TWO-a\nTWO-b", Updated: now},
		{ID: "four", Body: "FOUR-a\nFOUR-b\nFOUR-c\nFOUR-d", Updated: now.Add(-time.Minute)},
		{ID: "wide", Body: long, Updated: now.Add(-2 * time.Minute)},
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	tt.Frame() // the mark of a row cut at its end follows a frame on
	if tt.HasText(locales.LineCount(2)) {
		t.Errorf("a copy of two lines, drawn whole, is marked: %q", tt.Texts())
	}
	if !tt.HasText(locales.LineCount(4)) {
		t.Errorf("a copy of four lines, drawn in two, is not marked: %q", tt.Texts())
	}
	if !tt.HasText(locales.CardChars(utf8.RuneCountInString(long))) {
		t.Errorf("a line cut at the row's end does not say how long it is: %q", tt.Texts())
	}
	wants := func(body string) bool {
		r, ok := tt.Find(body)
		if !ok {
			t.Fatalf("row %q not drawn: %q", body, tt.Texts())
		}
		tt.Move(r.X+10, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(defaultHoverDelay + 50*time.Millisecond)
		tt.Frame()
		return cardShown(a)
	}
	if wants("TWO-a\nTWO-b") {
		t.Error("a copy drawn whole has a card")
	}
	if !wants("FOUR-a\nFOUR-b") {
		t.Error("a copy not drawn whole has no card")
	}

	// Four lines in a row: the copy of four is whole, and its row taller.
	before := a.panelHeight()
	a.store.RowLines = 5
	a.refresh()
	tt.Frame()
	tt.Frame()
	if tt.HasText(locales.LineCount(4)) {
		t.Errorf("a copy of four lines, drawn whole in five, is marked: %q", tt.Texts())
	}
	if got := a.panelHeight(); got <= before {
		t.Errorf("five lines a row: the panel is %d, two lines %d", got, before)
	}
}

// TestThePanelOpensOnTheNewestUnderAStillPointer covers a panel that comes up
// under a pointer resting where its rows land: the row under it was not
// pointed at, and ⏎ copies the newest copy, not that one. Moving onto another
// row chooses it, as ever.
func TestThePanelOpensOnTheNewestUnderAStillPointer(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	second, ok := tt.Find(a.rows[1].Body)
	if !ok {
		t.Fatalf("second row missing: %q", tt.Texts())
	}
	third, ok := tt.Find(a.rows[2].Body)
	if !ok {
		t.Fatalf("third row missing: %q", tt.Texts())
	}
	// The panel was up before with the pointer elsewhere; it opens again
	// with the pointer already resting on the second row.
	tt.Move(5, 5)
	tt.Frame()
	a.opening()
	tt.Move(second.X+second.W/2, second.Y+second.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	if a.selected != 0 {
		t.Fatalf("the panel opened on row %d under a still pointer, want 0", a.selected)
	}
	if cardShown(a) {
		t.Errorf("a card shows for a row the pointer did not move to")
	}
	tt.Move(third.X+third.W/2, third.Y+third.H/2)
	tt.Frame()
	if a.selected != 2 {
		t.Errorf("moving onto the third row chose %d, want 2", a.selected)
	}
}

// TestThePanelOpensOnTheNewestCopy covers copies made while the panel is
// away: the choice left on a row follows it down as they come in, and the
// panel opening again is on the newest, which ⏎ copies.
func TestThePanelOpensOnTheNewestCopy(t *testing.T) {
	a := testApp(t)
	a.selected = 1
	a.takeCopy("新复制的一条", nil)
	if a.rows[a.selected].Body != "第二条" {
		t.Fatalf("while the panel was away the choice moved to %q", a.rows[a.selected].Body)
	}
	a.opening()
	if a.selected != 0 || a.rows[0].Body != "新复制的一条" {
		t.Errorf("the panel opened on %q, want the newest copy", a.rows[a.selected].Body)
	}
	// Kept as it was left, when the settings say so.
	a.store.KeepSearch = true
	a.selected = 2
	a.opening()
	if a.selected != 2 {
		t.Errorf("with the search kept the panel opened on row %d, want 2", a.selected)
	}
}
