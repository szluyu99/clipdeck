package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// mergeApp is a history of three short texts, newest first, and a panel that
// stays open to be looked at after a copy.
func mergeApp(t *testing.T) (*app, *ui.Tester) {
	a := filesApp(t)
	a.store.History = nil
	a.takeCopy("third", nil)
	a.takeCopy("second", nil)
	a.takeCopy("first", nil)
	a.store.KeepOpen = true
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	return a, tt
}

// TestShiftArrowsChooseRowsToCopyAsOne covers the keys of a merge: ⇧↓ takes
// the row it leaves and the one it comes to, ⇧↑ back over them lets them go,
// and ⏎ copies them as one, joined by a line, in the order they were chosen.
func TestShiftArrowsChooseRowsToCopyAsOne(t *testing.T) {
	a, tt := mergeApp(t)
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	if len(a.merge) != 3 || a.selected != 2 {
		t.Fatalf("⇧↓ twice chose %d rows, the choice at %d", len(a.merge), a.selected)
	}
	if !tt.HasText("已选 3 条") {
		t.Fatalf("the bar does not say how many: %q", tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Frame()
	if len(a.merge) != 2 {
		t.Fatalf("⇧↑ back over a row left %d chosen", len(a.merge))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != "first\nsecond" {
		t.Fatalf("the merge copied %q", a.copied)
	}
	if len(a.merge) != 0 {
		t.Fatal("the choice stayed after the merge was copied")
	}
}

// TestAMergeIsInTheOrderChosen covers ⇧-clicks: each takes its row or lets it
// go, copies nothing, and the merge is in the order of the clicks, joined as
// the bar says.
func TestAMergeIsInTheOrderChosen(t *testing.T) {
	a, tt := mergeApp(t)
	before := a.copied
	for _, s := range []string{"third", "first"} {
		if err := tt.ClickWith(ui.Shift, s); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if a.copied != before {
		t.Fatalf("a ⇧-click copied %q", a.copied)
	}
	if a.mergeAt(a.store.History[2].ID) != 1 || a.mergeAt(a.store.History[0].ID) != 2 {
		t.Fatalf("the merge is %q", a.merge)
	}
	if !tt.HasText("1") || !tt.HasText("2") {
		t.Fatalf("the rows chosen are not numbered: %q", tt.Texts())
	}
	a.store.MergeJoin = slices.Index(mergeJoins, ", ")
	if err := tt.Click("合并复制 ⏎"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.copied != "third, first" {
		t.Fatalf("the merge copied %q", a.copied)
	}
}

// TestAMergeOutlivesASearch covers gathering a merge by searching for each
// piece: a row a search leaves out stays chosen, Escape lets them all go, and a
// picture is not taken.
func TestAMergeOutlivesASearch(t *testing.T) {
	a, tt := mergeApp(t)
	tt.Key(ui.Shift, ui.KeyDown) // first and second
	tt.Frame()
	a.query = "third"
	a.refresh()
	tt.Frame()
	if len(a.merge) != 2 {
		t.Fatalf("a search let the merge go: %q", a.merge)
	}
	if err := tt.ClickWith(ui.Shift, "third"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.mergedText(); got != "first\nsecond\nthird" {
		t.Fatalf("the merge across the search is %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if len(a.merge) != 0 {
		t.Fatal("Escape left the merge")
	}

	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	a.query = ""
	a.refresh()
	a.toggleMerge(0)
	if len(a.merge) != 0 {
		t.Fatal("a picture was taken into a merge")
	}
}
