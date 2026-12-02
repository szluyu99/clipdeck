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
func BenchmarkFrame(b *testing.B) {
	a := fullApp(b)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Move(100, float32(120+i%5*rowHeight))
		tt.Frame()
	}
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

// BenchmarkSettingsFrame is a frame of the open settings: the numbers of the
// occupancy are measured again as it draws, every two seconds.
func BenchmarkSettingsFrame(b *testing.B) {
	a := fullApp(b)
	tt := ui.NewTester(a.settingsView, 620, 620)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}
