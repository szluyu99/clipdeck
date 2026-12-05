package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// bigHistory is how long the history of the big benchmarks is: the longest
// the settings offer short of keeping every copy.
const bigHistory = 5000

// bigApp is the panel with a history as long as the settings let it be, of
// every kind a copy can be — texts in Chinese and in English, a few long ones,
// links, colours, JSON, paths and files, some of them gone — counted, with
// snippets beside them: what a year of copying looks like, for a change that
// costs per row to show before anyone has such a history.
func bigApp(b *testing.B) *app {
	now := time.Now()
	dir := b.TempDir()
	a := &app{path: filepath.Join(dir, "s.json"), inlineThumbs: true}
	a.store.MaxHistory = bigHistory
	a.store.NoLinkTitles = true // no requests from a benchmark
	for i := 0; i < bigHistory; i++ {
		x := Snippet{ID: fmt.Sprint("h", i), Updated: now.Add(-time.Duration(i) * time.Minute), Count: i % 7}
		switch i % 10 {
		case 0:
			x.Body = fmt.Sprintf("用Go写的第%d个工具，增长%d%%的用户", i, i%100)
		case 1:
			x.Body = fmt.Sprintf("https://example.com/articles/%d?ref=feed", i)
			x.LinkTitle = fmt.Sprint("An article, number ", i)
		case 2:
			x.Body = fmt.Sprintf("#%06x", i*2654435761%0xffffff)
		case 3:
			x.Body = fmt.Sprintf(`{"id": %d, "name": "条目 %d", "tags": ["a", "b"]}`, i, i)
		case 4:
			x.Body = filepath.Join(dir, fmt.Sprintf("report-%d.pdf", i))
		case 5:
			p := filepath.Join(dir, fmt.Sprintf("gone-%d.key", i))
			x.Body, x.Files = p, []string{p}
		case 6:
			if i%100 == 6 {
				x.Body = strings.Repeat(fmt.Sprintf("line %d of a long log, alpha beta gamma\n", i), 2000) // ~80 KB
				break
			}
			fallthrough
		default:
			x.Body = fmt.Sprintf("copied text %d with a few words, and 中文 too", i)
		}
		a.store.History = append(a.store.History, x)
	}
	for i := 0; i < 200; i++ {
		a.store.Snippets = append(a.store.Snippets, Snippet{ID: fmt.Sprint("s", i), Title: fmt.Sprint("片段 ", i), Body: fmt.Sprint("snippet body ", i), Updated: now})
	}
	a.store.Stats.Days = map[string]int{}
	for d := 0; d < statsKeepDays; d++ {
		a.store.Stats.Days[now.AddDate(0, 0, -d).Format(dayLayout)] = 40 + d%13
	}
	a.write = func(string) error { return nil }
	a.iconOf = func(string) []byte { return nil }
	a.refresh()
	return a
}

// BenchmarkBigFrame is a frame of the open panel over the big history.
func BenchmarkBigFrame(b *testing.B) {
	a := bigApp(b)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Move(100, float32(120+i%5*rowHeight))
		tt.Frame()
	}
}

// BenchmarkBigRefresh is the list made again from the big history, as a copy
// recorded or a row deleted makes it.
func BenchmarkBigRefresh(b *testing.B) {
	a := bigApp(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.version++ // a change of the store, as each refresh follows one
		a.refresh()
	}
}

// BenchmarkBigSearch is a keystroke of a search, in Chinese, that most rows do
// not match.
func BenchmarkBigSearch(b *testing.B) {
	a := bigApp(b)
	a.query = "工具"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.refresh()
	}
}

// BenchmarkBigShow is what calling the panel up does to the rows: the files
// looked at again, the list made.
func BenchmarkBigShow(b *testing.B) {
	a := bigApp(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.forgetFileChecks()
		a.refresh()
		a.findGoneFiles()
	}
}

// BenchmarkBigCopyRecorded is a copy taken into the big history.
func BenchmarkBigCopyRecorded(b *testing.B) {
	a := bigApp(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		addHistory(&a.store, fmt.Sprint("new ", i), bigHistory)
		a.version++
		a.refresh()
	}
}

// BenchmarkBigStatsFrame is a frame of the statistics over the big history,
// the store changing between frames, so the copies made most are worked out
// each time.
func BenchmarkBigStatsFrame(b *testing.B) {
	a := bigApp(b)
	a.store.SettingsPage = pageStats
	tt := ui.NewTester(a.settingsView, 800, 620)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.version++
		tt.Frame()
	}
}
