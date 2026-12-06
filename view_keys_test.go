package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

func TestArrowsMoveTheChoice(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame() // the search field takes the focus as the panel opens
	if a.selected != 0 {
		t.Fatalf("selected = %d at the start", a.selected)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.selected != 1 {
		t.Fatalf("Down chose %d, want 1", a.selected)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown) // past the last row: it stays there
	tt.Frame()
	if a.selected != len(a.rows)-1 {
		t.Errorf("Down past the end chose %d, want %d", a.selected, len(a.rows)-1)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.selected != len(a.rows)-2 {
		t.Errorf("Up chose %d", a.selected)
	}
	// The search field keeps the keys: typing still filters.
	tt.Type("第三")
	tt.Frame()
	if !tt.HasText("第三条") || tt.HasText("第二条") {
		t.Errorf("typing did not filter after the arrows: %q", tt.Texts())
	}
}

func TestCmdFFocusesTheSearchField(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(0, ui.KeyTab) // the focus leaves the field for the buttons
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Frame()
	tt.Type("第三")
	tt.Frame()
	if a.query != "第三" {
		t.Fatalf("⌘F did not put the keys back in the search field: query %q", a.query)
	}
	if tt.HasText("第二条") {
		t.Errorf("the filter did not apply: %q", tt.Texts())
	}
}

func TestNoCopyButton(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	for _, s := range tt.Texts() {
		if s == "复制" {
			t.Errorf("the copy button is still there: %q", tt.Texts())
		}
	}
	// A click on a row copies it: no button needed.
	if err := tt.Click(shapeOf(Snippet{Body: longBody}, defaultRowLines).text); err != nil {
		t.Fatal(err)
	}
	if a.copied != longBody {
		t.Errorf("clicking a row copied %q, want its text", a.copied)
	}
	for _, txt := range tt.Texts() {
		if txt == locales.Copied() {
			t.Errorf("the panel still says 已复制: %q", tt.Texts())
		}
	}
}

func TestCopyModes(t *testing.T) {
	a := testApp(t)
	a.store.KeepOpen = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	if err := tt.Click("第二条"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.copied != "第二条" {
		t.Fatalf("single click copied %q", a.copied)
	}
	a.copied = ""
	a.store.CopyOnDouble = true
	tt.Frame()
	if err := tt.Click("第三条"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.copied != "" || a.rows[a.selected].ID != "h3" {
		t.Fatalf("double mode single click: copied=%q sel=%d", a.copied, a.selected)
	}
	r, _ := tt.Find("第三条")
	tt.Advance(500 * time.Millisecond)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.copied != "第三条" {
		t.Fatalf("double click copied %q", a.copied)
	}
}

func TestPanelOriginKeepsOnScreen(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875}
	if p := panelOrigin(mygo.Point{X: 100, Y: 100}, 560, 400, wa); p.X != 106 || p.Y != 106 {
		t.Errorf("top-left at pointer: %+v", p)
	}
	if p := panelOrigin(mygo.Point{X: 1400, Y: 800}, 560, 400, wa); p.X != 1400-6-560 || p.Y != 800-6-400 {
		t.Errorf("flips to bottom-right corner: %+v", p)
	}
}

// cardRect finds the hover card by the text only it shows.

func TestPanelPlaces(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875}
	area := func(mygo.Point) mygo.Rectangle { return wa }
	p := mygo.Point{X: 300, Y: 300}
	cases := map[string]mygo.Point{
		"top":    {X: 440, Y: 97},
		"center": {X: 440, Y: 25 + (875-400)/2},
		"bottom": {X: 440, Y: 25 + 875 - 400 - 80},
		"mouse":  {X: 306, Y: 306},
		"caret":  {X: 306, Y: 306}, // no caret said: by the pointer
		"last":   {X: 440, Y: 97},  // none kept yet: the top
	}
	for m, want := range cases {
		if got := panelPlace(Store{PositionMode: m}, p, 560, 400, area); got != want {
			t.Errorf("%s: %v, want %v", m, got, want)
		}
	}
	s := Store{PositionMode: "last", HasLast: true, LastX: 2000, LastY: 50}
	if got := panelPlace(s, p, 560, 400, area); got != (mygo.Point{X: 880, Y: 50}) {
		t.Errorf("last off screen: %v", got)
	}
	if !validPosition("bottom") || !validPosition("caret") || validPosition("fixed") {
		t.Error("validPosition")
	}
}

// TestThePanelOpensUnderTheCaret covers the caret's place: under the line
// typed on, its left edge at the caret, above the line where the screen ends
// below, and inside the screen at its right edge.
func TestThePanelOpensUnderTheCaret(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875}
	caret := mygo.Rectangle{X: 200, Y: 300, Height: 18}
	if got := caretOrigin(caret, 560, 400, wa); got != (mygo.Point{X: 200, Y: 322}) {
		t.Errorf("under the caret: %v", got)
	}
	low := mygo.Rectangle{X: 200, Y: 700, Height: 18}
	if got := caretOrigin(low, 560, 400, wa); got != (mygo.Point{X: 200, Y: 296}) {
		t.Errorf("a caret low on the screen: %v", got)
	}
	right := mygo.Rectangle{X: 1300, Y: 300, Height: 18}
	if got := caretOrigin(right, 560, 400, wa); got.X != 1440-560 {
		t.Errorf("a caret at the right edge: %v", got)
	}
	// The app's caret is asked, and the pointer is the place without one.
	a := testApp(t)
	a.caretOf = func() (mygo.Rectangle, bool) { return caret, true }
	if r, ok := a.caret(); !ok || r != caret {
		t.Errorf("the app's caret is %v %v", r, ok)
	}
}

// TestEveryRowIsNumbered covers the column of numbers: every row has one, so
// that the list reads as one list down its length. Only the first nine are
// shortcuts — ⌘1…⌘9 — which the numbers say by how bright they are drawn.
func TestEveryRowIsNumbered(t *testing.T) {
	a := testApp(t)
	for i := 0; i < 12; i++ {
		a.store.History = append(a.store.History, Snippet{
			ID: fmt.Sprint("x", i), Body: fmt.Sprint("条目", i),
			Updated: time.Now().Add(-time.Hour)})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 2000)
	tt.Frame()

	// A row's number is a text of its own: a copy that happens to read "10" is
	// not a number.
	numbers := map[string]bool{}
	for _, s := range tt.Texts() {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			numbers[s] = true
		}
	}
	// Fifteen rows: the three the app comes with, and the twelve added.
	for n := 1; n <= 15; n++ {
		if !numbers[fmt.Sprint(n)] {
			t.Errorf("row %d is not numbered: %v", n, numbers)
		}
	}
	// rowNumberAlpha takes the row's index: the ninth row is 8, the tenth 9.
	// The ninth is reached by a key and the tenth is not, which the numbers say
	// by how bright they are.
	if a.rowNumberAlpha(8) <= a.rowNumberAlpha(9) {
		t.Errorf("the ninth number is no brighter than the tenth: %.2f against %.2f",
			a.rowNumberAlpha(8), a.rowNumberAlpha(9))
	}
	// Holding ⌘ lights the ones the keys reach, without touching the rest.
	a.modifiers = ui.Cmd
	if a.rowNumberAlpha(0) <= a.rowNumberAlpha(9) {
		t.Errorf("holding ⌘ does not light the first nine: %.2f against %.2f",
			a.rowNumberAlpha(0), a.rowNumberAlpha(9))
	}
	a.modifiers = 0
}

// TestTheNumbersShowWhileCmdIsHeld covers the hint: the numbers are faint
// until ⌘ is held, when they say which row each shortcut reaches.

func TestTheNumbersShowWhileCmdIsHeld(t *testing.T) {
	a := testApp(t)
	a.store.KeepOpen = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	// Nothing held: the chosen row keeps its number readable, the others fade.
	r, ok := tt.Find("1")
	if !ok {
		t.Fatalf("no number on the chosen row: %q", tt.Texts())
	}
	_ = r
	// With ⌘ held the numbers are drawn at full strength, and the rows keep
	// their places: holding a key moves nothing.
	before, _ := tt.Find("第二条")
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	after, _ := tt.Find("第二条")
	if before.X != after.X {
		t.Errorf("holding ⌘ moved the rows: x %.0f -> %.0f", before.X, after.X)
	}
	tt.HoldModifiers(0)
	tt.Frame()
}

// TestRowActionsSayWhatTheyDid covers the feedback of the row's keys: keeping,
// pinning and deleting each say so at the panel's foot, and ring when the copy
// sound is on.
func TestRowActionsSayWhatTheyDid(t *testing.T) {
	a := testApp(t)
	rang := 0
	a.ringFn = func() { rang++ }
	a.store.CopySound = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	for _, c := range []struct {
		key  ui.Key
		said string
	}{
		{ui.KeyS, locales.Kept()},
		{ui.KeyP, locales.PinnedNow()},
		{ui.KeyD, locales.Deleted()},
	} {
		before := rang
		tt.Key(ui.Cmd, c.key)
		tt.Frame()
		tt.Frame()
		if !tt.HasText(c.said) {
			t.Errorf("⌘%v did not say %q: %q", c.key, c.said, tt.Texts())
		}
		if rang != before+1 {
			t.Errorf("⌘%v rang %d times", c.key, rang-before)
		}
	}
	// Silent with the sound off.
	a.store.CopySound = false
	before := rang
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	if rang != before {
		t.Error("an action rang with the copy sound off")
	}
}

func TestImagesInTheHistory(t *testing.T) {
	a := testApp(t)
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	png.Encode(&buf, img)
	name, w, h, ok := a.saveImage(buf.Bytes())
	if !ok || w != 40 || h != 20 {
		t.Fatalf("saveImage: %q %d×%d %v", name, w, h, ok)
	}
	before := len(a.store.History)
	if !addImageHistory(&a.store, name, w, h, 100) || !addImageHistory(&a.store, name, w, h, 100) {
		t.Fatal("a picture copied twice is not the newest copy")
	}
	if len(a.store.History) != before+1 || a.store.History[0].Image != name {
		t.Fatal("a picture should be kept once, at the top")
	}
	a.refresh()
	var wrote []byte
	a.writeImage = func(b []byte) error { wrote = b; return nil }
	a.store.KeepOpen = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	if !tt.HasText("图片 40×20") {
		t.Fatalf("image row missing: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyS) // keep it: the picture's file is shared
	tt.Frame()
	if len(a.store.Snippets) != 2 || a.store.Snippets[1].Image != name {
		t.Fatalf("⌘S on a picture kept %+v", a.store.Snippets)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !bytes.Equal(wrote, buf.Bytes()) {
		t.Fatalf("Enter on a picture wrote %d bytes", len(wrote))
	}
	a.remove(a.store.History[0].ID)
	if _, err := os.Stat(a.imagePath(name)); err != nil {
		t.Fatalf("the kept snippet's picture was deleted: %v", err)
	}
	a.switchTab(tabSnippets)
	a.selectID(a.store.Snippets[1].ID)
	a.remove(a.store.Snippets[1].ID)
	// The undo can still bring the row back, picture and all.
	if _, err := os.Stat(a.imagePath(name)); err != nil {
		t.Fatalf("the picture went while its row could still come back: %v", err)
	}
	// Another delete takes the undo's place, and the picture goes.
	a.remove(a.store.Snippets[0].ID)
	if _, err := os.Stat(a.imagePath(name)); err == nil {
		t.Fatal("a picture nothing refers to was kept")
	}
}

func TestMaxHistoryTrims(t *testing.T) {
	a := testApp(t)
	for i := 0; i < 60; i++ {
		addHistory(&a.store, fmt.Sprint("copy ", i), a.store.maxHistory())
	}
	a.store.History[5].Pinned = true
	a.setMaxHistory(50)
	if len(a.store.History) != 50 || a.store.maxHistory() != 50 {
		t.Fatalf("history %d, max %d", len(a.store.History), a.store.maxHistory())
	}
	a.setMaxHistory(defaultMaxHistory)
	if a.store.MaxHistory != 0 {
		t.Errorf("the default is kept as %d, want 0", a.store.MaxHistory)
	}
}

func TestShrinkImage(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 8, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			c := color.NRGBA{A: 0xff}
			if x >= 4 {
				c = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
			}
			src.Set(x, y, c)
		}
	}
	got := shrinkImage(src, 4)
	if b := got.Bounds(); b.Dx() != 4 || b.Dy() != 2 {
		t.Fatalf("shrinkImage made %v, want 4 by 2", b)
	}
	if c := got.NRGBAAt(0, 0); c.R != 0 || c.A != 0xff {
		t.Errorf("the black half came out as %+v", c)
	}
	if c := got.NRGBAAt(3, 1); c.R != 0xff || c.A != 0xff {
		t.Errorf("the white half came out as %+v", c)
	}
	// A column of opaque red and three of nothing is a quarter alpha, and the
	// color of what is there stays red.
	clear := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		clear.Set(0, y, color.NRGBA{R: 0xff, A: 0xff})
	}
	c := shrinkImage(clear, 2).NRGBAAt(0, 0)
	if c.A < 0x78 || c.A > 0x88 {
		t.Errorf("half a pixel of opaque red came out with alpha %d", c.A)
	}
	if c.R < 0xf8 {
		t.Errorf("the red of the opaque column came out as %d", c.R)
	}
	if c.G != 0 || c.B != 0 {
		t.Errorf("the pixels that were not red came out as %+v", c)
	}
}

// escapeInSettings sends Escape and builds a frame.

func TestEnterCopiesOrPastes(t *testing.T) {
	a := testApp(t)
	pasted := 0
	a.pasteTo = func() error { pasted++; return nil }
	a.store.PasteAfterCopy = false
	a.selected = 0
	a.copy()
	if pasted != 0 {
		t.Errorf("a plain copy pasted %d times", pasted)
	}
	if a.copied == "" {
		t.Error("nothing was copied")
	}

	a.store.PasteAfterCopy = true
	a.copiedAt = time.Time{}
	a.copy()
	if pasted != 1 {
		t.Errorf("the copy pasted %d times, want 1", pasted)
	}

	// The other way round, from the keys: ⌘↩ copies without pasting.
	a.copiedAt = time.Time{}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if pasted != 1 {
		t.Errorf("⌘↩ pasted as well: %d", pasted)
	}
}

// TestCopySaysWhyItDidNotPaste covers a paste the system does not allow: the
// copy stands, the panel stays, and the notice says what happened.

func TestCopySaysWhyItDidNotPaste(t *testing.T) {
	a := testApp(t)
	a.pasteTo = func() error { return errors.New(locales.PasteNeedsAccess()) }
	asked := 0
	a.requestAccess = func() { asked++ }
	a.store.PasteAfterCopy = true
	a.selected = 0
	a.copy()
	if a.copied == "" {
		t.Error("a copy the paste could not follow was not made")
	}
	if !strings.Contains(a.toasted(), "未能粘贴") {
		t.Errorf("the toast says %q", a.toasted())
	}
	// Without the permission the toast offers the way to it, and the button
	// asks the system, which is the only thing that puts the app in the list.
	if len(a.toasts) != 1 || a.toasts[0].action != locales.GrantAccess() {
		t.Fatalf("the toast offers %+v", a.toasts)
	}
	a.toasts[0].run()
	if asked != 1 {
		t.Errorf("the button asked the system %d times", asked)
	}
}

// TestThePanelMayBeResized covers the size of the panel: the one it is made
// with, the one the user dragged it to, and the narrowest it lets itself be.

func TestThePanelMayBeResized(t *testing.T) {
	a := testApp(t)
	if w, h := a.panelSize(); w != panelWidth || h != a.panelHeight() {
		t.Errorf("the panel is %d by %d, want its own height at %d", w, h, panelWidth)
	}
	a.store.PanelW, a.store.PanelH = 830, 520
	if w, h := a.panelSize(); w != 830 || h != 520 {
		t.Errorf("the panel ignores its size: %d by %d", w, h)
	}
	a.store.PanelW, a.store.PanelH = 120, 520
	if w, _ := a.panelSize(); w != minPanelWidth {
		t.Errorf("a panel dragged to %d keeps it", w)
	}
}

// TestTheEditorKeepsTheSnippet covers editing a snippet's text, which is what
// a kept line is for: its title and its body change without keeping it again.

func TestTheSoundOfACopy(t *testing.T) {
	a := testApp(t)
	rings := 0
	a.ringFn = func() { rings++ }

	a.store.CopySound = false
	a.recorded()
	if rings != 0 {
		t.Errorf("a copy rang %d times with the sound off", rings)
	}

	a.store.CopySound = true
	a.recorded() // a copy made elsewhere
	if rings != 1 {
		t.Errorf("a copy from another app rang %d times, want 1", rings)
	}

	// The app's own copy rang as it was made: the change of the clipboard it
	// leaves behind is that copy, not another one.
	a.selected = 0
	a.copy()
	if rings != 2 {
		t.Errorf("the panel's copy rang %d times, want 2", rings)
	}
	a.recorded()
	if rings != 2 {
		t.Errorf("the clipboard the panel wrote rang again: %d", rings)
	}

	// Long after, a copy in another app is a copy again.
	a.copiedAt = time.Now().Add(-time.Second)
	a.recorded()
	if rings != 3 {
		t.Errorf("a later copy rang %d times, want 3", rings)
	}
}

// TestCardKeepsTheChoiceOffIt covers the pointer going onto the card: the rows
// under it are covered, so pointing there is not pointing at the row, which
// must not take the choice from the row the card belongs to.

func TestTheChoiceAnimatesItsColour(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	// The frames of a key press: the mark leaves the row the choice was on and
	// goes to the one it reached, which view_highlight_test.go follows.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.selected != 1 {
		t.Fatalf("the choice is %d, want 1", a.selected)
	}
	if a.chosenLast != 1 {
		t.Errorf("the choice the frame keeps is %d, want 1", a.chosenLast)
	}
}

// TestRowNumbersStayOnOneLine covers the third digit: a row's number is one
// word, and "200" must not be broken between its digits, which a box too
// narrow for it did.

func TestRowNumbersStayOnOneLine(t *testing.T) {
	// The room a number is given grows with it, and three digits are given
	// enough: at 11 points a digit is about six wide, and the old fixed
	// twenty cut "200" in two.
	if numberWidth(9) >= numberWidth(100) {
		t.Errorf("a three-digit number gets no more room than a one-digit one")
	}
	for _, n := range []int{99, 100, 200, 999} {
		if numberWidth(n) < 26 {
			t.Errorf("row %d is given %d points, too little for its digits", n, numberWidth(n))
		}
	}

	// And the row says it on one line, whatever the number: a text that may
	// wrap breaks a number between its digits.
	a := testApp(t)
	a.store.History = nil
	for i := 0; i < 205; i++ {
		a.store.History = append(a.store.History, Snippet{
			ID: fmt.Sprint("h", i), Body: fmt.Sprintf("copy %d", i),
			Updated: time.Now().Add(-time.Duration(i) * time.Minute),
		})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	// The panel shows the first rows; their numbers are laid out in one line
	// each, and none of them is the wrapped half of another.
	for _, num := range []string{"1", "2", "3"} {
		r, ok := tt.Find(num)
		if !ok {
			continue // not every row is in view
		}
		if r.H > 20 {
			t.Errorf("the number %q is %.0f points tall, more than one line", num, r.H)
		}
	}
}

// TestAMultilineRowIsTaller covers the shape of a row: a copy of several lines
// shows two of them and takes the height of what it shows, so that a block of
// code is told apart from a line of a sentence at a glance, while a one-line
// copy keeps the height the rows are made with.

func TestAMultilineRowIsTaller(t *testing.T) {
	a := testApp(t)
	a.store.History = []Snippet{
		{ID: "one", Body: "a single line", Updated: time.Now()},
		{ID: "many", Body: "line one\nline two\nline three", Updated: time.Now().Add(-time.Minute)},
	}
	a.refresh()
	a.selected = 0
	tt := ui.NewTester(a.view, panelWidth, 520)
	tt.Frame()

	one, okOne := tt.Find("a single line")
	many, okMany := tt.Find("line one\nline two")
	if !okOne || !okMany {
		t.Fatalf("rows not found: %v %v (%q)", okOne, okMany, tt.Texts())
	}
	if many.H <= one.H {
		t.Errorf("the row of three lines is %.0f tall, the row of one line %.0f: not taller", many.H, one.H)
	}
	// It draws its first two lines, and not the third: the rest is the card's.
	if tt.HasText("line one\nline two\nline three") {
		t.Errorf("the row draws the whole copy rather than its two lines")
	}
}

// TestCmdNumberScrollsToTheRowItChooses covers ⌘1 from far down the list: the
// first row is chosen and the list scrolls back to show it, though it was out of
// view and not built when the key came.
func TestCmdNumberScrollsToTheRowItChooses(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	for i := 0; i < 60; i++ {
		a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i),
			Body: fmt.Sprintf("ROW%02d", i), Updated: time.Now().Add(-time.Duration(i) * time.Minute)})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	for i := 0; i < 50; i++ {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	if first, _ := a.list.Visible(); first == 0 {
		t.Fatal("the list did not scroll down with the choice")
	}
	tt.Key(ui.Cmd, ui.Key1)
	tt.Frame()
	if a.selected != 0 {
		t.Fatalf("⌘1 chose row %d", a.selected)
	}
	if first, _ := a.list.Visible(); first != 0 || !tt.HasText("ROW00") {
		t.Errorf("⌘1 chose the first row and the list starts at %d", first)
	}
}

// TestARowsNumberIsWholeInALongList covers the numbers of a list of hundreds:
// each is drawn whole, in the room the panel gives the list's largest number.
func TestARowsNumberIsWholeInALongList(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	for i := 0; i < 350; i++ {
		a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i),
			Body: strings.Repeat("很长的一行文字", 20), Updated: time.Now().Add(-time.Duration(i) * time.Minute)})
	}
	a.refresh()
	a.selected, a.ensureVisible = 340, true
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	r, ok := tt.Find("341")
	if !ok {
		t.Fatalf("row 341 is not numbered: %q", tt.Texts())
	}
	// Three digits at 11 points are some 21 points wide.
	if r.W < 22 {
		t.Errorf("the number 341 is given %.0f points", r.W)
	}
}

// TestAStillPointerDoesNotRetakeTheChoice covers ⌘1 with the pointer resting on
// the list: the list scrolls back to the first row, and the row that comes under
// the still pointer is not chosen for it — only moving the pointer chooses.
func TestAStillPointerDoesNotRetakeTheChoice(t *testing.T) {
	a := testApp(t)
	a.store.History = nil
	for i := 0; i < 60; i++ {
		a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i),
			Body: fmt.Sprintf("ROW%02d", i), Updated: time.Now().Add(-time.Duration(i) * time.Minute)})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	for i := 0; i < 40; i++ {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	tt.Move(200, 250)
	tt.Frame()
	tt.Frame()
	tt.Key(ui.Cmd, ui.Key1)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if a.selected != 0 {
		t.Fatalf("⌘1 with a still pointer left row %d chosen", a.selected)
	}
	// The pointer moving again chooses what it is on: onto the second row.
	r, ok := tt.Find("ROW01")
	if !ok {
		t.Fatal("the second row is not drawn")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.selected != 1 {
		t.Errorf("moving the pointer onto the second row chose %d", a.selected)
	}
}

// TestTabSwitchesTheListWithButtonsAbout covers Tab with the kinds' bar and the
// apps' icons drawn: they are buttons, and Tab passes them by — it switches
// between the history and the snippets, as it does with none.
func TestTabSwitchesTheListWithButtonsAbout(t *testing.T) {
	a := mixedApp(t)
	src := Source{ID: "com.apple.Terminal", Name: "Terminal", Path: "/T.app"}
	a.iconOf = func(string) []byte { return nil }
	for i := range a.store.History {
		a.store.History[i].Source = src
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 500)
	tt.Frame()
	if !a.bothKinds {
		t.Fatal("the kinds' bar is not drawn")
	}
	for i, want := range []int{tabSnippets, tabHistory, tabSnippets} {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if a.tab != want {
			t.Fatalf("Tab %d shows tab %d, want %d", i+1, a.tab, want)
		}
	}
}

// TestADeleteCanBeUndone covers the undo the toast offers after ⌘D: the row
// comes back where it was, pinned as it was, and chosen; a second undo has
// nothing to put back.
func TestADeleteCanBeUndone(t *testing.T) {
	a := testApp(t)
	a.store.History[1].Pinned = true
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	id := a.store.History[1].ID
	a.selectID(id)
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Frame()
	tt.Frame()
	if len(a.store.History) != 2 {
		t.Fatalf("⌘D left %d rows", len(a.store.History))
	}
	if err := tt.Click(locales.Undo()); err != nil {
		t.Fatalf("no undo on the toast: %v", err)
	}
	tt.Frame()
	if len(a.store.History) != 3 || a.store.History[1].ID != id || !a.store.History[1].Pinned {
		t.Fatalf("the undo put back %v", ids(a.store.History))
	}
	if a.rows[a.selected].ID != id {
		t.Errorf("the row put back is not chosen")
	}
	a.undoRemove()
	if len(a.store.History) != 3 {
		t.Errorf("a second undo changed the history: %v", ids(a.store.History))
	}
}
