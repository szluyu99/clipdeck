package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// queueApp is a history of three texts, two of them chosen for a merge in
// the order b, a, and a queue's keys and pastes recorded rather than made.
type queueApp struct {
	*app
	tt      *ui.Tester
	timers  *timers
	held    map[string]func()
	pasted  []string
	clipped string
}

func newQueueApp(t *testing.T) *queueApp {
	a := filesApp(t)
	a.store.History = nil
	for _, s := range []string{"c", "b", "a"} {
		a.takeCopy(s, nil)
	}
	q := &queueApp{app: a, timers: &timers{}, held: map[string]func(){}}
	a.afterFn = q.timers.after
	a.write = func(s string) error { q.clipped = s; return nil }
	a.pasteTo = func() error { q.pasted = append(q.pasted, q.clipped); return nil }
	a.keys = shortcutHooks{
		register:   func(acc string, fn func()) error { q.held[acc] = fn; return nil },
		unregister: func(acc string) { delete(q.held, acc) },
	}
	a.store.KeepOpen = true
	a.selected = 0
	a.refresh()
	q.tt = ui.NewTester(a.view, panelWidth, 420)
	q.tt.Frame()
	return q
}

// press is a ⌘V in another app: the queue's, if it holds the key.
func (q *queueApp) press(t *testing.T) {
	fn, ok := q.held[pasteKey]
	if !ok {
		t.Fatal("⌘V is not the queue's")
	}
	fn()
	q.timers.fire() // ⌘V taken again, after the paste is on its way
}

// TestAQueuePastesOneRowPerPaste covers ⌥⏎ on a merge: ⌘V is taken, each
// press pastes the next row in the order chosen, and after the last one ⌘V
// is given back.
func TestAQueuePastesOneRowPerPaste(t *testing.T) {
	q := newQueueApp(t)
	q.merge = []string{q.rows[1].ID, q.rows[0].ID} // b, then a
	q.tt.Frame()
	q.tt.Key(ui.Alt, ui.KeyEnter)
	q.tt.Frame()
	if !q.queueing() || q.merging() {
		t.Fatal("⌥⏎ on a merge did not start a queue")
	}
	if got := q.queueTitle(); got != "0/2" {
		t.Fatalf("the menu bar says %q", got)
	}
	q.press(t)
	if got := q.queueTitle(); got != "1/2" {
		t.Fatalf("after a paste the menu bar says %q", got)
	}
	q.press(t)
	if !slices.Equal(q.pasted, []string{"b", "a"}) {
		t.Fatalf("the queue pasted %q", q.pasted)
	}
	if q.queueing() || len(q.held) != 0 {
		t.Fatal("the queue kept ⌘V after its last row")
	}
}

// TestAQueueStops covers a queue left before its end: stopped from its bar,
// or after a while without a paste, it gives ⌘V back.
func TestAQueueStops(t *testing.T) {
	q := newQueueApp(t)
	q.merge = []string{q.rows[0].ID, q.rows[1].ID, q.rows[2].ID}
	q.startQueue()
	q.tt.Frame()
	if !hasTextContaining(q.tt, "已粘贴 0/3") {
		t.Fatalf("the panel does not say a queue runs: %q", q.tt.Texts())
	}
	if err := q.tt.Click("停止依次粘贴"); err != nil {
		t.Fatal(err)
	}
	q.tt.Frame()
	q.tt.Frame()
	if q.queueing() || len(q.held) != 0 {
		t.Fatal("the bar's Stop did not stop the queue")
	}

	q.merge = []string{q.rows[0].ID, q.rows[1].ID}
	q.startQueue()
	q.queue.last = time.Now().Add(-queueIdle) // waited long enough
	q.timers.fire()
	if q.queueing() || len(q.held) != 0 {
		t.Fatal("a queue left alone kept ⌘V")
	}
}
