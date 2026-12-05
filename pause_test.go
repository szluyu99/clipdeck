package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// timers collects what the app asked to run later, to run them when the test
// says the time is up.
type timers struct{ fns []func() }

func (t *timers) after(_ time.Duration, fn func()) { t.fns = append(t.fns, fn) }

func (t *timers) fire() {
	fns := t.fns
	t.fns = nil
	for _, fn := range fns {
		fn()
	}
}

func pauseApp(t *testing.T) (*app, *timers) {
	a := filesApp(t)
	a.store.History = nil
	tm := &timers{}
	a.afterFn = tm.after
	a.copiedAt = time.Time{}
	return a, tm
}

// TestAPauseRecordsNothingAndEnds covers the menu's pause: nothing copied
// while it lasts is recorded, and when its time is up the copies are again.
// Until resumed, it lasts until Resume.
func TestAPauseRecordsNothingAndEnds(t *testing.T) {
	a, tm := pauseApp(t)
	a.pauseFor(15 * time.Minute)
	if !a.paused() || a.trayState() != iconPaused {
		t.Fatal("the pause did not take")
	}
	a.takeCopy("a password", nil)
	if len(a.store.History) != 0 {
		t.Fatalf("a copy made in a pause was recorded: %+v", a.store.History)
	}
	a.pausedUntil = time.Now().Add(-time.Second) // its time is up
	tm.fire()
	if a.paused() || a.trayState() != iconIdle {
		t.Fatal("the pause did not end")
	}
	a.takeCopy("after", nil)
	if len(a.store.History) != 1 {
		t.Fatal("a copy after the pause was not recorded")
	}

	a.pauseFor(0)
	if !a.pausedUntil.Equal(forever) || len(tm.fns) != 0 {
		t.Fatal("a pause until resumed has an end")
	}
	a.resume()
	if a.paused() {
		t.Fatal("Resume did not resume")
	}
	if items := a.pauseMenu(); items[0].Label != "暂停记录" {
		t.Fatalf("the menu, recording, offers %q first", items[0].Label)
	}
	a.pauseFor(time.Hour)
	if items := a.pauseMenu(); items[0].Label != "恢复记录" || items[0].Subtitle == "" {
		t.Fatalf("the menu, paused, offers %q (%q) first", items[0].Label, items[0].Subtitle)
	}
}

// TestIgnoreTheNextCopy covers the one copy left out: the next made elsewhere
// is not recorded, the one after is, and the panel's own copy heard back does
// not use it up.
func TestIgnoreTheNextCopy(t *testing.T) {
	a, _ := pauseApp(t)
	a.ignoreNext = true
	a.copiedAt = time.Now() // the panel's own copy, heard back
	if a.skipCopy() || !a.ignoreNext {
		t.Fatal("the panel's own copy used up the copy to leave out")
	}
	a.copiedAt = time.Time{}
	a.takeCopy("secret", nil)
	a.takeCopy("kept", nil)
	if len(a.store.History) != 1 || a.store.History[0].Body != "kept" {
		t.Fatalf("the history is %+v", a.store.History)
	}
}

// TestClearRecentTakesTheLatestAndCanBeUndone covers the menu's clearing: the
// copies of the time asked go, the pinned ones and the older ones stay, and
// Undo puts them back in their places.
func TestClearRecentTakesTheLatestAndCanBeUndone(t *testing.T) {
	a, tm := pauseApp(t)
	now := time.Now()
	a.store.History = []Snippet{
		{ID: "new", Body: "new", Updated: now.Add(-time.Minute)},
		{ID: "pinned", Body: "pinned", Updated: now.Add(-2 * time.Minute), Pinned: true},
		{ID: "half", Body: "half", Updated: now.Add(-30 * time.Minute)},
		{ID: "old", Body: "old", Updated: now.Add(-3 * time.Hour)},
	}
	ids := func() []string {
		var out []string
		for _, x := range a.store.History {
			out = append(out, x.ID)
		}
		return out
	}
	a.clearRecent(15 * time.Minute)
	if got := ids(); !slices.Equal(got, []string{"pinned", "half", "old"}) {
		t.Fatalf("15 minutes cleared to %q", got)
	}
	a.clearRecent(time.Hour)
	if got := ids(); !slices.Equal(got, []string{"pinned", "old"}) {
		t.Fatalf("an hour cleared to %q", got)
	}
	if a.cleared == nil || len(a.cleared.rows) != 1 {
		t.Fatal("the clearing is not there to undo")
	}
	a.undoClear()
	if got := ids(); !slices.Equal(got, []string{"pinned", "half", "old"}) {
		t.Fatalf("Undo put back %q", got)
	}
	a.clearRecent(time.Hour)
	tm.fire() // its time to be undone is up
	if a.cleared != nil {
		t.Fatal("the clearing can be undone forever")
	}
}

// TestTheMenuBarIconsDiffer covers the three pictures: told apart at a glance
// only if they are not the same.
func TestTheMenuBarIconsDiffer(t *testing.T) {
	idle, tick, paused := menuBarIconOf(iconIdle, false), menuBarIconOf(iconRecorded, false), menuBarIconOf(iconPaused, false)
	if len(idle) == 0 || string(idle) == string(tick) || string(idle) == string(paused) || string(tick) == string(paused) {
		t.Fatal("the menu bar's pictures are not three")
	}
}

// TestThePanelSaysRecordingIsPaused covers the panel opened in a pause: a line
// over the rows says so, and its button resumes.
func TestThePanelSaysRecordingIsPaused(t *testing.T) {
	a, _ := pauseApp(t)
	a.takeCopy("one", nil)
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if hasTextContaining(tt, "已暂停") {
		t.Fatal("the panel says paused while recording")
	}
	h := a.panelHeight()
	a.pauseFor(time.Hour)
	tt.Frame()
	if !hasTextContaining(tt, "已暂停") || a.panelHeight() != h+pauseBarHeight {
		t.Fatalf("the panel in a pause says %q", tt.Texts())
	}
	if err := tt.Click("恢复记录"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.paused() {
		t.Fatal("the panel's button did not resume")
	}
}

// TestUndoDoesNotPutACopyBackTwice covers a copy cleared, then made again,
// then the clearing undone: the copy made again is that copy, and is not
// joined by the cleared one.
func TestUndoDoesNotPutACopyBackTwice(t *testing.T) {
	a, _ := pauseApp(t)
	a.takeCopy("foo", nil)
	a.clearRecent(15 * time.Minute)
	a.takeCopy("foo", nil)
	a.undoClear()
	n := 0
	for _, x := range a.store.History {
		if x.Body == "foo" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("undo left %d rows of the same copy", n)
	}
}

// TestACopyTurnedAwayDoesNotUseUpTheOneToIgnore covers a copy too long to
// record, made while the next copy is to be ignored: it is turned away for
// its length, and the one after it is the one ignored.
func TestACopyTurnedAwayDoesNotUseUpTheOneToIgnore(t *testing.T) {
	a, _ := pauseApp(t)
	a.store.MaxText = 10
	a.ignoreNext = true
	a.takeCopy(strings.Repeat("x", 100), nil)
	if !a.ignoreNext {
		t.Fatal("a copy too long to record used up the copy to ignore")
	}
}
