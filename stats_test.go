package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestCopiesAreCounted covers what the statistics count: a copy a day, a copy
// made again as the same row made twice, the app each came from, and days past
// what is kept let go.
func TestCopiesAreCounted(t *testing.T) {
	a := filesApp(t)
	a.store.History = nil
	a.takeCopy("again", nil)
	a.takeCopy("once", nil)
	a.takeCopy("again", nil)
	today := time.Now().Format(dayLayout)
	if a.store.Stats.Days[today] != 3 || a.store.Stats.Since != today {
		t.Fatalf("today counts %d, since %q", a.store.Stats.Days[today], a.store.Stats.Since)
	}
	if a.store.History[0].Body != "again" || a.store.History[0].Count != 2 || a.store.History[1].Count != 1 {
		t.Fatalf("the rows count %+v", a.store.History)
	}
	term := Source{ID: "com.apple.Terminal", Name: "Terminal"}
	a.giveSource(a.store.History[0].ID, term)
	a.giveSource(a.store.History[0].ID, term) // made again in the same app
	if got := a.store.Stats.Apps[term.ID]; got.N != 2 || got.Name != "Terminal" {
		t.Fatalf("Terminal counts %+v", got)
	}

	old := time.Now().AddDate(0, 0, -statsKeepDays-1).Format(dayLayout)
	a.store.Stats.Days[old] = 9
	a.store.countCopy(nil, time.Now())
	if _, ok := a.store.Stats.Days[old]; ok {
		t.Fatal("a day past what is kept was kept")
	}
	if got := a.store.Stats.copiesSince(time.Now(), 7); got != 4 {
		t.Fatalf("the last seven days count %d", got)
	}

	// A snapshot written beside the main thread has maps of its own.
	snap := snapshot(a.store)
	a.store.countCopy(nil, time.Now())
	a.store.countApp(term)
	if snap.Stats.Days[today] != 4 || snap.Stats.Apps[term.ID].N != 2 {
		t.Fatal("the snapshot changed with the store")
	}
}

// TestTheStatisticsShowAndKeep covers the settings' statistics: the numbers,
// the apps, and the copies made most, each kept among the snippets by a press.
func TestTheStatisticsShowAndKeep(t *testing.T) {
	a := filesApp(t)
	a.store.SettingsPage = pageStats
	empty := ui.NewTester(a.settingsView, 800, 2200)
	empty.Frame()
	if !empty.HasText("从现在开始统计，多复制几次再来看。") {
		t.Fatalf("the statistics before any copy say %q", empty.Texts())
	}

	a.store.History = nil
	for range 3 {
		a.takeCopy("ssh build-box", nil)
	}
	a.takeCopy("a line", nil)
	a.giveSource(a.store.History[1].ID, Source{ID: "com.apple.Terminal", Name: "Terminal"})
	tt := ui.NewTester(a.settingsView, 800, 2200)
	tt.Frame()
	for _, want := range []string{"今天", "近 7 天", "4", "最近 14 天", "Terminal", "ssh build-box", "3 次"} {
		if !tt.HasText(want) {
			t.Fatalf("the statistics lack %q: %q", want, tt.Texts())
		}
	}
	if tt.HasText("a line") {
		t.Fatal("a copy made once is among the ones made most")
	}
	before := len(a.store.Snippets)
	if err := tt.Click("收藏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.store.Snippets) != before+1 || a.store.Snippets[before].Body != "ssh build-box" {
		t.Fatalf("keeping it made the snippets %+v", a.store.Snippets)
	}
	if !tt.HasText("已收藏") {
		t.Fatal("a copy kept still offers to be kept")
	}
}

// TestACopyFromThePanelIsNotAnApps covers the copy the panel makes, which the
// clipboard reports as made in this app: it is a copy of the day, and of no
// app's.
func TestACopyFromThePanelIsNotAnApps(t *testing.T) {
	a := filesApp(t)
	a.takeCopy("again", nil)
	a.copiedAt = time.Now() // the panel copied it just now
	a.takeCopy("again", nil)
	a.giveSource(a.store.History[0].ID, Source{ID: "dev.luzhenyu.clipdeck", Name: "ClipDeck"})
	if len(a.store.Stats.Apps) != 0 {
		t.Fatalf("the panel's own copy counts for %+v", a.store.Stats.Apps)
	}
	if a.store.Stats.Days[time.Now().Format(dayLayout)] != 1 || a.store.History[0].Count != 1 {
		t.Fatal("the panel's own copy was counted as one made")
	}
}
