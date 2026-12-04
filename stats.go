package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The statistics say how much is copied, from where, and what over and over:
// the last of these is what is worth keeping as a snippet, which the history
// alone does not show, since a copy made again is one row however often.
//
// They are counted from the version that counts them on: the history kept
// before says when each copy was last made, not how often.

// copyStats are the copies counted: by day, by the app they came from.
type copyStats struct {
	// Since is the day the counting began, as 2006-01-02.
	Since string `json:"since,omitempty"`
	// Days are the copies made each day, by the day, for statsKeepDays.
	Days map[string]int `json:"days,omitempty"`
	// Apps are the copies made in each app, by its bundle id.
	Apps map[string]appCount `json:"apps,omitempty"`
}

// appCount is an app's copies, and what the statistics show it by.
type appCount struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
	N    int    `json:"n"`
}

// statsKeepDays is how long a day's count is kept.
const statsKeepDays = 90

const dayLayout = "2006-01-02"

// clone is a copy of s that shares no map with it: the store's is the main
// thread's, and a snapshot is written beside it.
func (s copyStats) clone() copyStats {
	s.Days = maps.Clone(s.Days)
	s.Apps = maps.Clone(s.Apps)
	return s
}

// countCopy counts a copy made now, and the copy x of the history it was:
// the day's count, and how often x was made.
func (s *Store) countCopy(x *Snippet, now time.Time) {
	day := now.Format(dayLayout)
	if s.Stats.Since == "" {
		s.Stats.Since = day
	}
	if s.Stats.Days == nil {
		s.Stats.Days = map[string]int{}
	}
	s.Stats.Days[day]++
	oldest := now.AddDate(0, 0, -statsKeepDays).Format(dayLayout)
	for d := range s.Stats.Days {
		if d < oldest {
			delete(s.Stats.Days, d)
		}
	}
	if x != nil {
		x.Count++
	}
}

// countApp counts a copy made in the app from.
func (s *Store) countApp(from Source) {
	if !from.known() {
		return
	}
	if s.Stats.Apps == nil {
		s.Stats.Apps = map[string]appCount{}
	}
	c := s.Stats.Apps[from.ID]
	c.Name, c.Path = from.Name, from.Path
	c.N++
	s.Stats.Apps[from.ID] = c
}

// copiesSince is how many copies were made in the n days to today.
func (s copyStats) copiesSince(now time.Time, n int) int {
	total := 0
	for i := range n {
		total += s.Days[now.AddDate(0, 0, -i).Format(dayLayout)]
	}
	return total
}

// statsBarMax is how tall the busiest day's bar is.
const statsBarMax = 64

// statsView is the settings' section of the statistics.
func (a *app) statsView(c *ui.Context, t *ui.Theme) {
	now := time.Now()
	st := a.store.Stats
	ui.Column(c).Padding(14, 16).Gap(16).Children(func() {
		if len(st.Days) == 0 {
			ui.Text(c, locales.StatsEmpty()).FontSize(12).TextColor(t.TextMuted)
			return
		}
		// The headline numbers, as tiles: three figures are read, not
		// compared on a chart.
		ui.Row(c).Gap(10).Children(func() {
			for _, s := range []struct {
				label string
				n     int
			}{
				{locales.StatsToday(), st.copiesSince(now, 1)},
				{locales.Stats7(), st.copiesSince(now, 7)},
				{locales.Stats30(), st.copiesSince(now, 30)},
			} {
				ui.Column(c).Grow(1).Basis(0).Gap(2).Padding(10, 12).Radius(8).Background(t.Text.Alpha(.04)).Children(func() {
					ui.Text(c, s.label).FontSize(11).TextColor(t.TextMuted)
					ui.Text(c, itoaGrouped(s.n)).FontSize(22).Bold()
				})
			}
		})
		a.statsDays(c, t, now)
		a.statsApps(c, t)
		a.statsTop(c, t)
		ui.Text(c, locales.StatsSince(st.Since)).FontSize(11).TextColor(t.TextMuted)
	})
}

// statsDays draws the copies of the last fourteen days as bars, one series in
// one colour, the day it is today named under its bar; each bar says its day
// and its count to the pointer, and to a reader.
func (a *app) statsDays(c *ui.Context, t *ui.Theme, now time.Time) {
	const days = 14
	counts := make([]int, days)
	most := 1
	for i := range days {
		counts[i] = a.store.Stats.Days[now.AddDate(0, 0, i-days+1).Format(dayLayout)]
		most = max(most, counts[i])
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Text(c, locales.StatsDays()).FontSize(12).Bold()
		ui.Row(c).Height(statsBarMax).Gap(2).AlignItems(ui.End).Children(func() {
			for i, n := range counts {
				day := now.AddDate(0, 0, i-days+1)
				said := locales.StatsDay(day.Format("1/2"), n)
				h := float32(n) / float32(most) * statsBarMax
				if n > 0 {
					h = max(h, 3) // a day with a copy is seen to have one
				}
				// The bar's box is the whole column, so the pointer finds a
				// short bar as easily as a tall one.
				ui.Column(c).Grow(1).Basis(0).Height(statsBarMax).Justify(ui.End).Label(said).Tooltip(said).Children(func() {
					bar := ui.Box(c).Height(h).Radius(3).Background(t.Accent)
					if i < days-1 {
						bar.Opacity(.55)
					}
				})
			}
		})
		// The baseline, and the first and last days named under it.
		ui.Box(c).Height(1).Background(t.Text.Alpha(.12))
		ui.Row(c).Children(func() {
			ui.Text(c, now.AddDate(0, 0, -days+1).Format("1/2")).FontSize(10).TextColor(t.TextMuted)
			ui.Spacer(c).Grow(1)
			ui.Text(c, locales.StatsToday()).FontSize(10).TextColor(t.TextMuted)
		})
	})
}

// statsApps lists the apps copied from most, each with its share as a bar.
func (a *app) statsApps(c *ui.Context, t *ui.Theme) {
	type ranked struct {
		id string
		appCount
	}
	var apps []ranked
	for id, n := range a.store.Stats.Apps {
		apps = append(apps, ranked{id, n})
	}
	slices.SortFunc(apps, func(x, y ranked) int {
		return cmp.Or(cmp.Compare(y.N, x.N), cmp.Compare(x.Name, y.Name))
	})
	if len(apps) == 0 {
		return
	}
	apps = apps[:min(len(apps), 5)]
	most := apps[0].N
	ui.Column(c).Gap(8).Children(func() {
		ui.Text(c, locales.StatsApps()).FontSize(12).Bold()
		for _, app := range apps {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if b := a.sourceIcon(Source{ID: app.id, Name: app.Name, Path: app.Path}); b != nil {
					ui.Image(c, b).Size(16, 16).Fit(ui.Contain).Shrink(0)
				} else {
					ui.Icon(c, appIcon).Size(14, 14).TextColor(t.TextMuted).Shrink(0)
				}
				ui.Text(c, app.Name).FontSize(12).Width(110).MaxLines(1).Shrink(0)
				ui.Row(c).Grow(1).Height(8).Radius(4).Background(t.Text.Alpha(.06)).Children(func() {
					ui.Box(c).Grow(float32(app.N)).Basis(0).Height(8).Radius(4).Background(t.Accent)
					if rest := most - app.N; rest > 0 {
						ui.Spacer(c).Grow(float32(rest)).Basis(0)
					}
				})
				ui.Text(c, itoaGrouped(app.N)).FontSize(11).TextColor(t.TextMuted).Width(44).Shrink(0)
			})
		}
	})
}

// topCopies are the copies made most often, worked out once for each change
// of the store: a history of thousands, scanned and sorted for every frame of
// the settings, was a millisecond a frame.
type topCopies struct {
	version int
	made    bool
	rows    []topCopy
}

type topCopy struct {
	x    Snippet
	kept bool // among the snippets already
}

// statsTopN is how many of the copies made most the statistics show.
const statsTopN = 5

// topCopies are the copies made at least twice, most first, at most statsTopN,
// each with whether it is kept already.
func (a *app) topCopies() []topCopy {
	if a.top.made && a.top.version == a.version {
		return a.top.rows
	}
	rows := a.top.rows[:0]
	for i := range a.store.History {
		x := &a.store.History[i]
		if x.Count < 2 || x.Image != "" {
			continue
		}
		// The top few, by insertion: the history is long and the list short.
		at := len(rows)
		for at > 0 && rows[at-1].x.Count < x.Count {
			at--
		}
		if at >= statsTopN {
			continue
		}
		rows = slices.Insert(rows, at, topCopy{x: *x})
		if len(rows) > statsTopN {
			rows = rows[:statsTopN]
		}
	}
	for i := range rows {
		rows[i].kept = hasSnippetOf(a.store, rows[i].x)
	}
	a.top = topCopies{version: a.version, made: true, rows: rows}
	return rows
}

// hasSnippetOf reports whether a snippet holds what x holds: its text, or its
// files.
func hasSnippetOf(s Store, x Snippet) bool {
	return slices.ContainsFunc(s.Snippets, func(y Snippet) bool {
		if len(x.Files) > 0 {
			return slices.Equal(y.Files, x.Files)
		}
		return y.isText() && y.Body == trimCopy(x.Body)
	})
}

// statsTop lists the copies made most often, each with the way to keep it.
func (a *app) statsTop(c *ui.Context, t *ui.Theme) {
	top := a.topCopies()
	if len(top) == 0 {
		return
	}
	ui.Column(c).Gap(8).Children(func() {
		ui.Text(c, locales.StatsTop()).FontSize(12).Bold()
		for _, r := range top {
			x, kept := r.x, r.kept
			ui.Row(c).Key("top-" + x.ID).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, rowLine(x.Body)).FontSize(12).MaxLines(1).Grow(1).Shrink(1).MinWidth(0)
				ui.Text(c, locales.StatsTimes(x.Count)).FontSize(11).TextColor(t.TextMuted).Shrink(0)
				label := locales.StatsKeep()
				if kept {
					label = locales.StatsKept()
				}
				if ui.Button(c, label).Disabled(kept).Shrink(0).Clicked() {
					if keepItem(&a.store, x, time.Now()) {
						a.save()
						a.settingsChanged()
					}
				}
			})
		}
	})
}

// itoaGrouped writes n with its thousands apart: 12,345.
func itoaGrouped(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
