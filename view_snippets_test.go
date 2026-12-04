package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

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
	if got := loadStore(a.waitStore()); len(got.History) != 0 {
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
	if got := loadStore(a.waitStore()); len(got.Snippets) != 2 {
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
	if !tt.HasText(locales.EmptyHistory()) {
		t.Errorf("empty history: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.HasText(locales.EmptySnippets()) {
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
	if got := loadStore(a.waitStore()); len(got.Snippets) != 0 {
		t.Errorf("the deleted snippets came back on reload: %d", len(got.Snippets))
	}
}

// The pointer moving onto a row chooses it; the keys then move the choice
// and take its preview away until the pointer moves again.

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
	if got := loadStore(a.waitStore()); got.Snippets[0].Title != "查看改动" || got.Snippets[0].Body != "git diff --stat" {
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
	if got := loadStore(a.waitStore()).Snippets[0].Body; got != "git diff --stat" {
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
	if got := loadStore(a.waitStore()); got.Snippets[0].ID != "s1" {
		t.Errorf("order not saved")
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

func TestPinKeepsThePanel(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if err := tt.Click(locales.PinPanel()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.pinned || !tt.HasText("取消钉住") {
		t.Fatalf("the pin did not take: %v", a.pinned)
	}
	a.toasts = nil
	a.selected = 1
	a.copy()
	// The row itself says it was copied: the press was on it, and the eye is
	// there, where a toast at the panel's foot would have it look away.
	if a.copied != "第二条" {
		t.Errorf("copying while pinned copied %q", a.copied)
	}
	if a.flashID != a.rows[1].ID {
		t.Errorf("the row copied is %q, the one that says so %q", a.rows[1].ID, a.flashID)
	}
	if said := a.toasted(); said != "" {
		t.Errorf("copying while pinned said %q at the foot as well", said)
	}
}

// The settings keep the history length, and trim the history to it.

func TestTheEditorKeepsTheSnippet(t *testing.T) {
	a := testApp(t)
	a.store.Snippets = []Snippet{{ID: "s1", Title: "Git status", Body: "git status --short"}}
	a.tab = tabSnippets
	a.refresh()
	a.editing = a.store.Snippets[0]
	a.editTitle = "State of the tree"
	a.editBody = "git status\n"
	a.saveEditor()
	got := loadStore(a.waitStore())
	if len(got.Snippets) != 1 || got.Snippets[0].Title != "State of the tree" || got.Snippets[0].Body != "git status" {
		t.Errorf("the snippet is %+v", got.Snippets)
	}

	// Emptying the text keeps the one it had: a snippet is not deleted by
	// clearing a field.
	a.editing = got.Snippets[0]
	a.editTitle = "Renamed"
	a.editBody = "   "
	a.saveEditor()
	if s := loadStore(a.waitStore()).Snippets[0]; s.Title != "Renamed" || s.Body != "git status" {
		t.Errorf("clearing the text left %+v", s)
	}

	// A snippet with no title takes one from its text.
	a.editing = loadStore(a.waitStore()).Snippets[0]
	a.editTitle = ""
	a.editBody = "a new line"
	a.saveEditor()
	if s := loadStore(a.waitStore()).Snippets[0]; s.Title != "a new line" {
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

// TestCmdNWritesASnippet covers a snippet written rather than kept from a copy:
// ⌘N opens the editor on the snippets, saving with text keeps it at the end and
// chooses it, and an empty one, or a cancel, keeps nothing.
func TestCmdNWritesASnippet(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	before := len(a.store.Snippets)
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Frame()
	if a.tab != tabSnippets || a.editing.ID != newSnippetID {
		t.Fatalf("⌘N: tab %d editing %q", a.tab, a.editing.ID)
	}
	if !tt.HasText(locales.NewSnippet()) {
		t.Errorf("the editor does not say it is new: %q", tt.Texts())
	}
	a.editBody = "  kubectl get pods -A\n"
	a.saveEditor()
	if len(a.store.Snippets) != before+1 {
		t.Fatalf("%d snippets after saving, want %d", len(a.store.Snippets), before+1)
	}
	got := a.store.Snippets[len(a.store.Snippets)-1]
	if got.Body != "  kubectl get pods -A" || got.Title != "kubectl get pods -A" {
		t.Errorf("kept %q titled %q", got.Body, got.Title)
	}
	if a.rows[a.selected].ID != got.ID {
		t.Error("the new snippet is not chosen")
	}

	// Empty, or cancelled: nothing.
	a.newSnippet()
	a.editBody = "   "
	a.saveEditor()
	a.newSnippet()
	a.editBody = "something"
	a.closeEditor()
	if len(a.store.Snippets) != before+1 {
		t.Errorf("an empty or cancelled snippet was kept: %d", len(a.store.Snippets))
	}
}
