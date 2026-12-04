package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fullApp is the panel with a full history: a hundred copies, a few of them
// long, as a log or a file copied whole.
func fullApp(b *testing.B) *app {
	now := time.Now()
	a := &app{path: filepath.Join(b.TempDir(), "s.json")}
	for i := 0; i < 100; i++ {
		body := fmt.Sprintf("条目 %d some copied text with words", i)
		if i%10 == 0 {
			body = strings.Repeat(fmt.Sprintf("line %d of a long log, alpha beta gamma\n", i), 5000) // ~200 KB
		}
		a.store.History = append(a.store.History, Snippet{ID: fmt.Sprint("h", i), Body: body, Updated: now.Add(-time.Duration(i) * time.Minute)})
	}
	a.write = func(string) error { return nil }
	a.refresh()
	return a
}

// BenchmarkFrame is a frame of the open panel, as when the pointer moves.
//
// It reports builds/op beside the time: Frame draws as many frames as the view
// asks for, so an op is more than one frame when something is on its way, and
// the time per build is what compares one version of the panel to another.
func BenchmarkFrame(b *testing.B) {
	a := fullApp(b)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; a.view(c) }, panelWidth, 420)
	tt.Frame()
	builds = 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// The clock moves as it does on screen: a frame that would settle by
		// drawing twenty of them, as a Tester's does while its clock stands
		// still, is not what the panel costs to show.
		tt.Advance(16 * time.Millisecond)
		tt.Move(100, float32(120+i%5*rowHeight))
		tt.Frame()
	}
	b.StopTimer()
	b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
}

// BenchmarkFrameWhileTheChoiceGlides is a frame in the middle of the choice
// moving: the panel draws every frame then, so that one is what the mark
// costs.
func BenchmarkFrameWhileTheChoiceGlides(b *testing.B) {
	a := fullApp(b)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; a.view(c) }, panelWidth, 420)
	tt.Frame()
	builds = 0
	goingDown := false
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Advance(16 * time.Millisecond)
		// A key every few frames: the mark is on its way for most of the
		// loop, which is when the panel draws every frame.
		if i%4 == 0 {
			key := ui.KeyUp
			if goingDown {
				key = ui.KeyDown
			}
			tt.Key(0, key)
			goingDown = !goingDown
		}
		tt.Frame()
	}
	b.StopTimer()
	b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
}

// BenchmarkRefresh is the filtering each frame did.
func BenchmarkRefresh(b *testing.B) {
	a := fullApp(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.refresh()
	}
}

// BenchmarkSearch is a keystroke in the search field.
func BenchmarkSearch(b *testing.B) {
	a := fullApp(b)
	a.query = "gamma"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.refresh()
	}
}

// BenchmarkCopyRecorded is a new copy taken into the history and saved.
func BenchmarkCopyRecorded(b *testing.B) {
	a := fullApp(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		addHistory(&a.store, fmt.Sprint("new ", i), 100)
		saveStore(a.path, a.store)
		a.refresh()
	}
}

// BenchmarkSettingsFrame is a frame of the open settings window.
func BenchmarkSettingsFrame(b *testing.B) {
	a := fullApp(b)
	tt := ui.NewTester(a.settingsView, 800, 620)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}
