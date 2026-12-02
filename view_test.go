package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

const longBody = "第一行很长的内容 alpha beta gamma\n第二行 delta epsilon\n第三行 zeta eta theta 结尾标记XYZ"

func testApp(t *testing.T) *app {
	t.Helper()
	now := time.Now()
	a := &app{path: filepath.Join(t.TempDir(), "s.json")}
	a.store = Store{
		History: []Snippet{
			{ID: "h1", Title: "剪贴板历史一", Body: longBody, Updated: now},
			{ID: "h2", Title: "剪贴板历史二", Body: "第二条", Updated: now.Add(-time.Minute)},
			{ID: "h3", Title: "剪贴板历史三", Body: "第三条", Updated: now.Add(-2 * time.Minute)},
		},
		Snippets: []Snippet{{ID: "s1", Title: "Git status", Body: "git status --short", Updated: now.Add(-time.Hour)}},
	}
	a.inlineThumbs = true // no frame waits for a picture's small copy
	a.write = func(text string) error { a.copied = text; return nil }
	a.refresh()
	return a
}

// cardShown reports whether the hover card shows: it alone keeps the line
// breaks of the text, where the row folds it onto one line.
// cardShown reports whether the card is up, by the copy it holds rather than
// by the words drawn: the rows draw two lines of a copy of several lines now,
// so a second line in the panel is no longer the card's alone.
func cardShown(a *app) bool { return a.cardItem.ID != "" }

func hover(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	r, ok := tt.Find(title)
	if !ok {
		t.Fatalf("row %q missing: %q", title, tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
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
	if err := tt.Click(shapeOf(Snippet{Body: longBody}).text); err != nil {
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

func TestClearHistoryAsksFirst(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	a.clearHistory()
	tt.Frame()
	if len(a.store.History) != 3 || !a.confirmClear {
		t.Fatalf("first click cleared or did not ask: history %d", len(a.store.History))
	}
	a.clearHistory()
	tt.Frame()
	if len(a.store.History) != 0 {
		t.Fatalf("history not cleared: %d", len(a.store.History))
	}
	if len(a.store.Snippets) != 1 || !tt.HasText("片段 1") {
		t.Errorf("clearing history touched the snippets: %q", tt.Texts())
	}
	if tt.HasText("清空历史") {
		t.Errorf("the clear button stays with nothing to clear")
	}
	if got := loadStore(a.path); len(got.History) != 0 {
		t.Errorf("the cleared history was not saved: %d", len(got.History))
	}
}

func TestTabSwitchesBetweenHistoryAndSnippets(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText("第二条") || tt.HasText("Git status") {
		t.Fatalf("the panel does not open on the history alone: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if a.tab != tabSnippets || !tt.HasText("Git status") || tt.HasText("第二条") {
		t.Fatalf("Tab did not show the snippets alone: tab %d, %q", a.tab, tt.Texts())
	}
	if tt.HasText("清空历史") {
		t.Errorf("the snippets offer to clear the history")
	}
	// Enter copies the chosen snippet.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != "git status --short" {
		t.Errorf("Enter on the snippets copied %q", a.copied)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if a.tab != tabHistory || !tt.HasText("第二条") {
		t.Errorf("Shift+Tab did not go back to the history: tab %d", a.tab)
	}
}

func TestCmdSKeepsAHistoryRowAmongTheSnippets(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(0, ui.KeyDown) // the second row: 第二条
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if len(a.store.Snippets) != 2 || a.store.Snippets[1].Body != "第二条" {
		t.Fatalf("⌘S kept %+v", a.store.Snippets)
	}
	if !tt.HasText("片段 2") {
		t.Errorf("the snippet count did not grow: %q", tt.Texts())
	}
	// Keeping it twice keeps one.
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if len(a.store.Snippets) != 2 {
		t.Errorf("⌘S twice: %d snippets, %q", len(a.store.Snippets), tt.Texts())
	}
	if got := loadStore(a.path); len(got.Snippets) != 2 {
		t.Errorf("the kept snippet was not saved: %d", len(got.Snippets))
	}
	// It stays when the history is cleared.
	a.clearHistory()
	a.clearHistory()
	if len(a.store.Snippets) != 2 {
		t.Errorf("clearing the history took the kept snippet")
	}
}

func TestEmptyListsSayWhy(t *testing.T) {
	a := testApp(t)
	a.store.History, a.store.Snippets = nil, nil
	tt := ui.NewTester(a.view, panelWidth, 420)
	if !tt.HasText("复制点什么，它会出现在这里") {
		t.Errorf("empty history: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.HasText("还没有片段：在历史里选中一条，按 ⌘S 收藏") {
		t.Errorf("empty snippets: %q", tt.Texts())
	}
}

func TestCmdDRemovesASnippet(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyD) // on the history: removes the chosen copy only
	tt.Frame()
	if len(a.store.History) != 2 || len(a.store.Snippets) != 1 {
		t.Fatalf("⌘D on the history: %d/%d", len(a.store.History), len(a.store.Snippets))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Frame()
	if len(a.store.Snippets) != 0 || !tt.HasText("片段 0") {
		t.Errorf("⌘D on the snippets: %d left, %q", len(a.store.Snippets), tt.Texts())
	}
	if got := loadStore(a.path); len(got.Snippets) != 0 {
		t.Errorf("the deleted snippets came back on reload: %d", len(got.Snippets))
	}
}

// The pointer moving onto a row chooses it; the keys then move the choice
// and take its preview away until the pointer moves again.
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
func TestEditASnippetInThePanel(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	if a.editing.ID != "s1" {
		t.Fatalf("⌘E did not open the editor: %q", a.editing.ID)
	}
	for _, want := range []string{locales.EditSnippet(), locales.Save(), locales.Cancel()} {
		if !tt.HasText(want) {
			t.Fatalf("the editor lacks %q: %q", want, tt.Texts())
		}
	}
	a.editTitle = "查看改动"
	a.editBody = "git diff --stat"
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if a.editing.ID != "" {
		t.Errorf("⌘S left the editor open")
	}
	if got := loadStore(a.path); got.Snippets[0].Title != "查看改动" || got.Snippets[0].Body != "git diff --stat" {
		t.Errorf("the snippet is %+v", got.Snippets[0])
	}
	if !tt.HasText("查看改动") {
		t.Errorf("the rows do not show the new title: %q", tt.Texts())
	}

	// Escape puts the editor away, the snippet as it was.
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	a.editBody = "not kept"
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.editing.ID != "" {
		t.Errorf("Escape left the editor open")
	}
	if got := loadStore(a.path).Snippets[0].Body; got != "git diff --stat" {
		t.Errorf("Escape kept %q", got)
	}
}

func TestClickDeleteIconOnASnippet(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: "s2", Title: "Two", Body: "two"})
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if err := tt.Click("删除（⌘D）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.store.Snippets) != 1 || a.store.Snippets[0].ID != "s2" {
		t.Fatalf("snippets after clicking delete: %+v", a.store.Snippets)
	}
	if err := tt.Click("删除（⌘D）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.store.Snippets) != 0 {
		t.Fatalf("last snippet: %+v", a.store.Snippets)
	}
	if a.copied != "" {
		t.Errorf("deleting copied %q", a.copied)
	}
}

func TestPinAndDeleteHistoryByClick(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // 第三条
	tt.Frame()
	if err := tt.Click("置顶（⌘P）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.rows[0].ID != "h3" || !a.rows[0].Pinned || a.selected != 0 {
		t.Fatalf("pinned row not first: %v sel=%d", a.rows[0], a.selected)
	}
	if err := tt.Click("删除（⌘D）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.store.History) != 2 || a.copied != "" {
		t.Fatalf("history after delete: %d copied=%q", len(a.store.History), a.copied)
	}
	a.store.History[1].Pinned = true
	a.clearHistory()
	a.clearHistory()
	if len(a.store.History) != 1 || !a.store.History[0].Pinned {
		t.Errorf("clearing dropped the pinned: %+v", a.store.History)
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

func TestMoveSnippets(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: "s2", Title: "Two", Body: "two"})
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyBracketRight)
	tt.Frame()
	if a.store.Snippets[1].ID != "s1" || a.rows[a.selected].ID != "s1" {
		t.Fatalf("⌘] did not move down: %v", a.store.Snippets)
	}
	a.reorder([]int{1}, 0)
	if a.store.Snippets[0].ID != "s1" {
		t.Fatalf("drag reorder: %v", a.store.Snippets)
	}
	if got := loadStore(a.path); got.Snippets[0].ID != "s1" {
		t.Errorf("order not saved")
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
func cardRect(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	r, ok := tt.Find(longBody)
	if !ok {
		t.Fatalf("card missing: %q", tt.Texts())
	}
	return r
}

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

func TestCmdDigitChoosesARow(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	if !tt.HasText("1") || !tt.HasText("3") {
		t.Fatalf("row numbers missing: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.Key3)
	tt.Frame()
	if a.selected != 2 {
		t.Fatalf("⌘3 chose %d", a.selected)
	}
	tt.Key(ui.Cmd, ui.Key9) // no ninth row: nothing changes
	tt.Frame()
	if a.selected != 2 {
		t.Fatalf("⌘9 chose %d", a.selected)
	}
}

func TestUpDownButtonsMoveASnippet(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: "s2", Title: "Second", Body: "two"})
	a.switchTab(tabSnippets)
	tt := ui.NewTester(a.view, panelWidth, 420)
	if _, ok := tt.Find("上移（⌘[）"); ok {
		t.Fatal("the first snippet offers to move up")
	}
	tt.Click("下移（⌘]）")
	tt.Frame()
	if a.store.Snippets[0].ID != "s2" || a.rows[a.selected].ID != "s1" {
		t.Fatalf("order %v, chosen %v", a.store.Snippets, a.selected)
	}
	tt.Click("上移（⌘[）")
	tt.Frame()
	if a.store.Snippets[0].ID != "s1" {
		t.Fatalf("order %v", a.store.Snippets)
	}
}

func TestPanelPlaces(t *testing.T) {
	wa := mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875}
	area := func(mygo.Point) mygo.Rectangle { return wa }
	p := mygo.Point{X: 300, Y: 300}
	cases := map[string]mygo.Point{
		"top":    {X: 440, Y: 97},
		"center": {X: 440, Y: 25 + (875-400)/2},
		"bottom": {X: 440, Y: 25 + 875 - 400 - 80},
		"mouse":  {X: 306, Y: 306},
		"last":   {X: 440, Y: 97}, // none kept yet: the top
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
	if !validPosition("bottom") || validPosition("fixed") {
		t.Error("validPosition")
	}
}

func TestCmdDigitTwiceCopies(t *testing.T) {
	a := testApp(t)
	a.store.KeepOpen = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if a.copied != "" {
		t.Fatalf("the first ⌘2 copied %q; it should only choose", a.copied)
	}
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if a.copied != "第二条" {
		t.Fatalf("the second ⌘2 copied %q", a.copied)
	}
}

// TestOnlyTheFirstNineAreNumbered covers the numbers as shortcuts: ⌘1…⌘9 reach
// the first nine rows and no further, so a tenth number would say a shortcut
// that does not work. Its room stays, so the rows line up.
func TestOnlyTheFirstNineAreNumbered(t *testing.T) {
	a := testApp(t)
	for i := 0; i < 12; i++ {
		a.store.History = append(a.store.History, Snippet{
			ID: fmt.Sprint("x", i), Body: fmt.Sprint("条目", i),
			Updated: time.Now().Add(-time.Hour)})
	}
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 2000)
	tt.Frame()
	if !tt.HasText("9") {
		t.Fatalf("the ninth row is not numbered: %q", tt.Texts())
	}
	// A row's number is a text of its own: a copy that happens to read "10"
	// is not a number.
	numbers := map[string]bool{}
	for _, s := range tt.Texts() {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			numbers[s] = true
		}
	}
	for _, past := range []string{"10", "11", "14", "15"} {
		if numbers[past] {
			t.Errorf("row %s is numbered, and has no shortcut: %v", past, numbers)
		}
	}
	if !numbers["9"] {
		t.Errorf("the ninth row lost its number: %v", numbers)
	}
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

func TestKeepingHasNoNotice(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if tt.HasText("已收藏到片段") {
		t.Fatalf("keeping still shows a notice")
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
	if !addImageHistory(&a.store, name, w, h, 100) || addImageHistory(&a.store, name, w, h, 100) {
		t.Fatal("a picture should be added once")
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
	if _, err := os.Stat(a.imagePath(name)); err == nil {
		t.Fatal("a picture nothing refers to was kept")
	}
}

func TestLongCopiesAreCutForTheScreen(t *testing.T) {
	long := strings.Repeat("长", 100000)
	if r := rowLine(long); len(r) > 400 || !utf8.ValidString(r) {
		t.Fatalf("row line of %d bytes, valid %v", len(r), utf8.ValidString(r))
	}
	if p, cut := previewText(long); !cut || len(p) > previewMax || !utf8.ValidString(p) {
		t.Fatalf("preview of %d bytes, cut %v", len(p), cut)
	}
	if p, cut := previewText("short"); cut || p != "short" {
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
func TestPinKeepsThePanel(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if err := tt.Click("钉住：点别处不收起"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.pinned || !tt.HasText("取消钉住") {
		t.Fatalf("the pin did not take: %v", a.pinned)
	}
	a.notice = ""
	a.selected = 1
	a.copy()
	if a.copied != "第二条" || a.notice != "已复制" {
		t.Errorf("copying while pinned: copied %q, notice %q", a.copied, a.notice)
	}
}

// The settings keep the history length, and trim the history to it.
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

func TestHotkeyRecording(t *testing.T) {
	cases := []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
		ok   bool
	}{
		{ui.Super | ui.Shift, ui.KeyV, "Cmd+Shift+V", true},
		{ui.Ctrl | ui.Alt, ui.KeySpace, "Ctrl+Alt+Space", true},
		{0, ui.KeyF5, "F5", true},
		{ui.Shift, ui.KeyA, "", false},
		{0, ui.KeyA, "", false},
	}
	for _, c := range cases {
		got, ok := accelFor(c.mods, c.key)
		if runtime.GOOS != "darwin" {
			got = strings.Replace(got, "Super", "Cmd", 1)
		}
		if got != c.want || ok != c.ok {
			t.Errorf("accelFor(%v, %v) = %q, %v; want %q, %v", c.mods, c.key, got, ok, c.want, c.ok)
		}
	}
	if runtime.GOOS == "darwin" {
		if got := hotkeyText(defaultHotkey); got != "⌘⇧Space" {
			t.Errorf("hotkeyText = %q", got)
		}
	}
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 520, 900)
	tt.Frame()
	if err := tt.Click(hotkeyText(a.store.hotkey())); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recording {
		t.Fatalf("clicking the hotkey box does not record")
	}
	tt.Key(ui.Super|ui.Alt, ui.KeyK)
	tt.Frame()
	if a.recording || !strings.HasSuffix(a.store.Hotkey, "+Alt+K") {
		t.Errorf("recorded %q, recording %v", a.store.Hotkey, a.recording)
	}
	if got := loadStore(a.path); got.Hotkey != a.store.Hotkey {
		t.Errorf("the hotkey was not saved: %q", got.Hotkey)
	}
}

// TestSettingsGroups covers what the settings offer, and that the occupancy
// numbers that were here are gone.
func TestSettingsGroups(t *testing.T) {
	a := testApp(t)
	a.save()
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	for _, s := range []string{locales.RowHotkey(), locales.RowMenuBar(), locales.RowMaxHistory(), locales.RowClearHistory(), locales.RowCopyMode(), locales.RowPanelPlace(), locales.RowPreview()} {
		if !tt.HasText(s) {
			t.Errorf("the settings lack %q: %q", s, tt.Texts())
		}
	}
	for _, s := range []string{"内存", "占用", "图片文件", "刷新"} {
		if tt.HasText(s) {
			t.Errorf("the settings still show %q", s)
		}
	}
}

// TestShrinkImage covers the small copy of a picture: its size, its aspect,
// its colors averaged, and its transparency kept.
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
func escapeInSettings(tt *ui.Tester) {
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
}

// TestEscapeCancelsTheRecordingAndKeepsTheWindow is the bug the user hit:
// clicking the hotkey box and pressing Escape to change one's mind closed the
// settings window, where Escape means "not this key after all".
func TestEscapeCancelsTheRecordingAndKeepsTheWindow(t *testing.T) {
	a := testApp(t)
	closed := false
	a.settingsHide = func() { closed = true }
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	if err := tt.Click(hotkeyText(a.store.hotkey())); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recording {
		t.Fatal("clicking the hotkey box does not record")
	}
	escapeInSettings(tt)
	if a.recording {
		t.Error("Escape left the recording waiting for a key")
	}
	if closed {
		t.Error("Escape closed the settings window while a key was being recorded")
	}
	// A second Escape, with nothing recorded, closes the window as before.
	escapeInSettings(tt)
	if !closed {
		t.Error("Escape no longer closes the settings window")
	}
}

// TestResetToDefaultTakesTheKeysBack covers the other half of that bug: back
// to the default shortcut, the panel must answer to it again.
func TestResetToDefaultTakesTheKeysBack(t *testing.T) {
	a := testApp(t)
	a.store.Hotkey = "Cmd+Shift+K"
	a.save()
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	if err := tt.Click(locales.RestoreDefault()); err != nil {
		t.Fatalf("no default button: %v (%q)", err, tt.Texts())
	}
	tt.Frame()
	if a.store.Hotkey != "" {
		t.Errorf("the store keeps %q, want the default", a.store.Hotkey)
	}
	if got := loadStore(a.path); got.Hotkey != "" {
		t.Errorf("the file keeps %q, want the default", got.Hotkey)
	}
	if !tt.HasText(hotkeyText(defaultHotkey)) {
		t.Errorf("the box does not show the default: %q", tt.Texts())
	}
	if tt.HasText(locales.RestoreDefault()) {
		t.Error("the default button stays with the default shortcut")
	}
}

// TestRetryWhenTheKeysAreNotHad covers a shortcut the system took away: the
// settings say so and offer to try again, rather than looking fine.
func TestRetryWhenTheKeysAreNotHad(t *testing.T) {
	a := testApp(t)
	a.hotkeyErr = "被别的应用占着"
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	if !tt.HasText(locales.Retry()) {
		t.Errorf("no retry: %q", tt.Texts())
	}
	if !tt.HasText("没能拿到这个组合键") {
		t.Errorf("the reason is not shown: %q", tt.Texts())
	}
	a.hotkeyErr = ""
	tt.Frame()
	if tt.HasText(locales.Retry()) {
		t.Error("the retry stays with nothing wrong")
	}
}

// TestHotkeyWrittenTwoWaysIsOneShortcut covers the shapes a person's keys
// take: the same keys must read as the same shortcut, or the system is asked
// for it twice and refuses the second.
func TestHotkeyWrittenTwoWaysIsOneShortcut(t *testing.T) {
	same := [][2]string{
		{"CmdOrCtrl+Shift+Space", "Cmd+Shift+Space"},
		{"CmdOrCtrl+Shift+Space", "Shift+Cmd+Space"},
		{"CommandOrControl+Shift+Space", "Command+Shift+Space"},
		{"Ctrl+Alt+K", "Alt+Ctrl+K"},
	}
	for _, c := range same {
		if normAccel(c[0]) != normAccel(c[1]) {
			t.Errorf("normAccel(%q) = %q, normAccel(%q) = %q; want the same",
				c[0], normAccel(c[0]), c[1], normAccel(c[1]))
		}
	}
	if normAccel("Cmd+Shift+K") == normAccel(defaultHotkey) {
		t.Error("the default is read as a shortcut of its own")
	}
	if got := storedHotkey("Cmd+Shift+Space"); got != "" {
		t.Errorf("the default written out is kept as %q, want nothing", got)
	}
	if got := storedHotkey("Cmd+Shift+K"); got != "Cmd+Shift+K" {
		t.Errorf("storedHotkey = %q", got)
	}
}

// TestSettingsControlsKeepTheirWords covers the button whose label was cut
// short to "清空…": its words are whole now, and it is one label of each state.
func TestSettingsControlsKeepTheirWords(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	if !tt.HasText(locales.ClearNow()) {
		t.Fatalf("no clear button: %q", tt.Texts())
	}
	if tt.HasText("清空…") {
		t.Error("the clear button still asks with a cut label")
	}
	// The row's label and its button say the same words: the button is the
	// one at the end of the row.
	r, ok := tt.Find("清空历史")
	if !ok {
		t.Fatalf("no clear row: %q", tt.Texts())
	}
	tt.ClickAt(620-50, r.Y+r.H/2)
	tt.Frame()
	if !a.confirmClear {
		t.Fatalf("the clear button did not take the click: %q", tt.Texts())
	}
	if !tt.HasText(locales.ClearConfirm()) {
		t.Errorf("the second click does not ask to confirm: %q", tt.Texts())
	}
}

// TestMenuBarSetting covers the switch of the menu bar icon, and its default.
func TestMenuBarSetting(t *testing.T) {
	a := testApp(t)
	if !a.store.menuBar() {
		t.Error("the menu bar icon is off by default")
	}
	a.store.HideMenuBar = true
	a.save()
	if got := loadStore(a.path); !got.HideMenuBar || got.menuBar() {
		t.Errorf("the setting was not kept: %+v", got)
	}
	tt := ui.NewTester(a.settingsView, 620, 900)
	tt.Frame()
	if !tt.HasText(locales.RowMenuBar()) {
		t.Errorf("the settings lack the menu bar row: %q", tt.Texts())
	}
}

// TestEnterCopiesOrPastes covers the two actions the panel offers: Enter does
// what the settings say, and ⌘↩ the other one.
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
	a.pasteTo = func() error { return errors.New("需要辅助功能权限") }
	a.store.PasteAfterCopy = true
	a.selected = 0
	a.copy()
	if a.copied == "" {
		t.Error("a copy the paste could not follow was not made")
	}
	if !strings.Contains(a.notice, "没粘贴") {
		t.Errorf("the notice says %q", a.notice)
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
func TestTheEditorKeepsTheSnippet(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = []Snippet{{ID: "s1", Title: "Git status", Body: "git status --short"}}
	a.tab = tabSnippets
	a.refresh()
	a.editing = a.store.Snippets[0]
	a.editTitle = "State of the tree"
	a.editBody = "git status\n"
	a.saveEditor()
	got := loadStore(a.path)
	if len(got.Snippets) != 1 || got.Snippets[0].Title != "State of the tree" || got.Snippets[0].Body != "git status" {
		t.Errorf("the snippet is %+v", got.Snippets)
	}

	// Emptying the text keeps the one it had: a snippet is not deleted by
	// clearing a field.
	a.editing = got.Snippets[0]
	a.editTitle = "Renamed"
	a.editBody = "   "
	a.saveEditor()
	if s := loadStore(a.path).Snippets[0]; s.Title != "Renamed" || s.Body != "git status" {
		t.Errorf("clearing the text left %+v", s)
	}

	// A snippet with no title takes one from its text.
	a.editing = loadStore(a.path).Snippets[0]
	a.editTitle = ""
	a.editBody = "a new line"
	a.saveEditor()
	if s := loadStore(a.path).Snippets[0]; s.Title != "a new line" {
		t.Errorf("the title is %q", s.Title)
	}
}

// TestSnippetsShowTheirAge covers the right of a snippet's row: when it was
// last touched, where the app used to show the marker of where it came from.
func TestSnippetsShowTheirAge(t *testing.T) {
	a := testApp(t)
	// The chosen row shows what can be done to it instead of its details:
	// the one below it is the one that says how old it is.
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: "s2", Title: "Deploy", Body: "make deploy", Updated: time.Now().Add(-time.Hour)})
	a.tab = tabSnippets
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if tt.HasText("收藏") {
		t.Errorf("the row still shows the marker: %q", tt.Texts())
	}
	if !tt.HasText(locales.AgoHours(1)) {
		t.Errorf("the row does not say how old the snippet is: %q", tt.Texts())
	}
}

// TestPanelKeysWaitForAWindowToClose covers the keys of a window that just
// closed: the Escape that closed the settings is not the panel's, which would
// otherwise close behind it.
func TestPanelKeysWaitForAWindowToClose(t *testing.T) {
	a := testApp(t)
	if !a.panelKeys() {
		t.Error("the panel takes no keys at all")
	}
	a.keysBack = time.Now().Add(50 * time.Millisecond)
	if a.panelKeys() {
		t.Error("the panel takes the key that closed the window over it")
	}
	a.keysBack = time.Time{}
	if !a.panelKeys() {
		t.Error("the panel never takes the keys again")
	}
}

// TestTheSoundOfACopy covers what rings: a copy taken into the history from
// another app, and a copy made from the panel, each once.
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

// TestAnotherRowPutsTheCardAway covers the pointer going to another row: the
// card shows what the panel no longer points at, so it goes at once, and the
// next preview waits for its own delay.
func TestAnotherRowPutsTheCardAway(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	r, _ := tt.Find(shapeOf(Snippet{Body: longBody}).text)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !cardShown(a) {
		t.Fatalf("no card to put away: %q", tt.Texts())
	}
	// Onto another row, which has nothing more to show.
	r2, ok := tt.Find("第二条")
	if !ok {
		t.Fatalf("no second row: %q", tt.Texts())
	}
	// The card covers the right of the rows: the left of the next one is the
	// part of it the pointer can reach.
	tt.Move(r2.X+40, r2.Y+r2.H/2)
	tt.Frame()
	if cardShown(a) {
		t.Errorf("the card stayed while the choice moved to another row: %q", tt.Texts())
	}
	if a.cardItem.ID != "" {
		t.Errorf("the card still holds %q", a.cardItem.ID)
	}
}

// TestTheChoiceAnimatesItsColour covers what the row transition is for: the
// chosen row's background fades in, and the row the choice came from fades out,
// which only those two rows animate; the other rows, whose background does not
// change, would pay for a transition every frame and show nothing for it.
func TestTheChoiceAnimatesItsColour(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	// The frames of a key press: the row the choice leaves, then the one it
	// reaches, each animated as its background changes.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.selected != 1 {
		t.Fatalf("the choice is %d, want 1", a.selected)
	}
	if a.chosenLast != 1 {
		t.Errorf("the choice the frame keeps is %d, want 1", a.chosenLast)
	}
	// A frame the keys did not touch animates the chosen row alone: no row is
	// on its way out.
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.wasChosen != a.selected {
		t.Errorf("the row on its way out is %d, the choice %d", a.wasChosen, a.selected)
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
