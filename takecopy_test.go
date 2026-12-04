package main

import (
	"strings"
	"sync/atomic"
	"testing"
)

// TestACopyDoesNotWaitForTheAppItCameFrom covers what a copy costs the frame:
// asking macOS which app is in front is a process and about ten milliseconds,
// and a copy arrives while the panel draws. The copy is recorded at once, and
// its row takes its icon when the answer comes.
func TestACopyDoesNotWaitForTheAppItCameFrom(t *testing.T) {
	a := testApp(t)
	term := Source{ID: "com.apple.Terminal", Name: "Terminal", Path: "/System/Applications/Utilities/Terminal.app"}
	var asked atomic.Bool
	answered := make(chan Source, 1)
	a.source = func() Source {
		asked.Store(true)
		return <-answered // a system that has not answered yet
	}
	// The answer reaches the rows on the main thread; there is no loop here, so
	// the test is told instead, and reads the store after it was given it.
	given := make(chan struct{}, 1)
	a.onMain = func(fn func()) {
		fn()
		given <- struct{}{}
	}

	// takeCopy returns while the app in front has not been named: that is the
	// whole point, and it is asserted rather than timed.
	// It returning at all is the point: a takeCopy that waited for the answer
	// would be blocked in frontApp, on the channel the test has not written to.
	a.takeCopy("a line", nil)
	if a.store.History[0].Body != "a line" {
		t.Fatalf("the copy is %q, not the one just made", a.store.History[0].Body)
	}
	if a.store.History[0].Source.known() {
		t.Errorf("the copy claims %+v before it was answered", a.store.History[0].Source)
	}

	// The answer comes, and the row has its app.
	answered <- term
	<-given
	if !asked.Load() {
		t.Error("the app in front was never asked about")
	}
	if got := a.store.History[0].Source; got.ID != term.ID || got.Name != term.Name {
		t.Errorf("the copy keeps %+v", got)
	}
	if a.store.History[0].Body != "a line" {
		t.Errorf("the copy became %q", a.store.History[0].Body)
	}
}

// TestACopyThatIsGoneTakesNoApp covers the answer that comes too late: a copy
// deleted, or trimmed away, before the app in front was named is left gone, not
// put back.
func TestACopyThatIsGoneTakesNoApp(t *testing.T) {
	a := testApp(t)
	a.store.History = []Snippet{{ID: "h1", Body: "a line"}}
	a.giveSource("h1", Source{ID: "com.apple.Terminal", Name: "Terminal"})
	if a.store.History[0].Source.ID != "com.apple.Terminal" {
		t.Fatal("a copy that is there was not given its app")
	}

	a.store.History = a.store.History[:0]
	a.giveSource("h1", Source{ID: "com.example.Gone", Name: "Gone"})
	if len(a.store.History) != 0 {
		t.Errorf("the history holds %d copies, not the none it was left with", len(a.store.History))
	}
}

// TestATooLongCopyIsTurnedAwayBeforeAnythingIsAsked covers the order of it: a
// text past the limit costs no question, no write and no frame.
func TestATooLongCopyIsTurnedAwayBeforeAnythingIsAsked(t *testing.T) {
	a := testApp(t)
	asked := false
	a.source = func() Source { asked = true; return Source{} }
	before := len(a.store.History)
	text := strings.Repeat("x", defaultMaxText+1)
	a.takeCopy(text, nil)
	if asked {
		t.Error("the app in front was asked about a copy that was not kept")
	}
	if len(a.store.History) != before {
		t.Error("a copy past the limit was recorded")
	}
}
