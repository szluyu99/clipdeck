package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A copy longer than its row shows is read whole before it is pasted: a log,
// a document, a JSON, which the row cuts to two lines. ⌘L reads it in the
// panel, as ⌘L looks at a picture or at files, and Escape puts it away. The
// field above it searches it: every match is marked, Enter goes to the next
// and ⇧Enter to the one before, which is how a line is found in a long log.
// ⌘⏎ copies it, the panel's default action.
//
// The text is drawn a line at a time in a list, which builds only the lines
// in view: a log of a megabyte is tens of thousands of lines, and a list is
// what can scroll to the line of a match. Each line is selectable on its own.

// readHeight is how tall the panel becomes to read a copy: room for a page,
// and not so tall that it leaves the screen.
const readHeight = 520

// readState is the reader's: the copy's lines, the search, and its matches.
type readState struct {
	lines []string
	list  ui.ListState
	query string
	focus bool // the search field takes the keys as the reader opens
	// The matches of the query, worked out once for each query: by line, the
	// places in it, and all of them in order, of which at is the one shown.
	hitsFor string
	byLine  map[int][][2]int
	hits    []readHit
	at      int
}

// readHit is a match of the search: its line, and its place in the line.
type readHit struct {
	line int
	span [2]int
}

// openReader puts the panel into reading the chosen copy whole.
func (a *app) openReader() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	x := a.rows[a.selected]
	if !x.isText() || x.Body == "" {
		return
	}
	a.reading = x
	a.read = readState{lines: strings.Split(strings.ReplaceAll(x.Body, "\r\n", "\n"), "\n"), focus: true}
	a.hideCard()
	if a.win != nil && !a.win.IsDestroyed() {
		w, h := a.panelSize()
		a.setPanelSize(w, max(h, readHeight))
	}
	a.invalidate()
}

// closeReader puts the panel back to its rows.
func (a *app) closeReader() {
	a.reading = Snippet{}
	a.read = readState{}
	a.resizePanel()
	a.wantFocus = true
	a.invalidate()
}

// readerKeys takes the reader's keys at the window's level: ⌘⏎ copies the
// copy, and Escape clears the search, then puts the reader away. Escape is
// taken here alone: the search field hears it too, and two of them would
// clear the search and close the reader with one press.
func (a *app) readerKeys(c *ui.Context) {
	switch {
	case c.Shortcut(0, ui.KeyEscape):
		if a.read.query != "" {
			a.read.query = ""
			a.invalidate()
		} else {
			a.closeReader()
		}
	case c.Shortcut(ui.Cmd, ui.KeyEnter):
		a.copyRead()
	}
}

// readSearchKeys takes the search field's keys before it does: Enter goes to
// the next match and ⇧Enter to the one before, and ⌘⏎ copies.
func (a *app) readSearchKeys(k ui.TextKey) bool {
	switch {
	case k.Key == ui.KeyEnter && k.Mods == ui.Cmd:
		a.copyRead()
	case k.Key == ui.KeyEnter && k.Mods == 0:
		a.stepMatch(1)
	case k.Key == ui.KeyEnter && k.Mods == ui.Shift:
		a.stepMatch(-1)
	default:
		return false
	}
	a.invalidate()
	return true
}

// findMatches works out the matches of the reader's query, when it changed,
// and scrolls to the first.
func (a *app) findMatches() {
	r := &a.read
	if r.hitsFor == r.query {
		return
	}
	r.hitsFor, r.byLine, r.hits, r.at = r.query, nil, nil, 0
	q := strings.ToLower(r.query)
	if q == "" {
		return
	}
	r.byLine = map[int][][2]int{}
	for i, l := range r.lines {
		ms := marks(l, q)
		if len(ms) == 0 {
			continue
		}
		r.byLine[i] = ms
		for _, m := range ms {
			r.hits = append(r.hits, readHit{i, m})
		}
	}
	if len(r.hits) > 0 {
		r.list.ScrollIntoView(r.hits[0].line)
	}
}

// stepMatch shows the match by of the one shown, going round at the ends.
func (a *app) stepMatch(by int) {
	a.findMatches()
	r := &a.read
	if len(r.hits) == 0 {
		return
	}
	r.at = (r.at + by + len(r.hits)) % len(r.hits)
	r.list.ScrollIntoView(r.hits[r.at].line)
}

// copyRead copies the copy the reader shows, as Enter copies its row, and
// puts the panel back.
func (a *app) copyRead() {
	id := a.reading.ID
	a.closeReader()
	if a.selectID(id) {
		a.copy()
	}
}

// readerView is the panel while it reads a copy: the search, the whole text,
// and what copies it or puts it away.
func (a *app) readerView(c *ui.Context) {
	t := c.Theme()
	a.findMatches()
	r := &a.read
	ui.Column(c).Fill().Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.ReadHeading()).FontSize(15).Bold().SingleLine()
			ui.Spacer(c).Grow(1)
			if ui.Button(c, locales.Cancel()).MinWidth(64).Shrink(0).Clicked() {
				a.closeReader()
			}
			if ui.Button(c, locales.EditCopyCopy()).MinWidth(64).Shrink(0).Clicked() {
				a.copyRead()
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			field := ui.TextInput(c, &r.query).Placeholder(locales.ReadSearch()).Label(locales.ReadSearch()).
				FontSize(13).Grow(1).OnTextKey(a.readSearchKeys)
			if r.focus {
				field.Focus()
				r.focus = false
			}
			if r.query != "" {
				count := locales.ReadNoMatch()
				if len(r.hits) > 0 {
					count = locales.ReadMatch(strconv.Itoa(r.at+1), strconv.Itoa(len(r.hits)))
				}
				ui.Text(c, count).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			}
		})
		var shown readHit
		if len(r.hits) > 0 {
			shown = r.hits[r.at]
		} else {
			shown.line = -1
		}
		ui.List(c, &r.list, len(r.lines), func(i int) {
			a.readLine(c, i, shown, t)
		}).Fill()
		ui.Text(c, locales.ReadHint()).FontSize(11).TextColor(t.TextMuted)
	})
}

// readLine draws line i of the copy read, its matches marked, and the one
// shown marked more.
func (a *app) readLine(c *ui.Context, i int, shown readHit, t *ui.Theme) {
	l := a.read.lines[i]
	ms := a.read.byLine[i]
	if len(ms) == 0 {
		if l == "" {
			l = " " // an empty line keeps its height
		}
		ui.Text(c, l).FontSize(13).Selectable()
		return
	}
	spans := make([]ui.Span, 0, 2*len(ms)+1)
	at := 0
	for _, m := range ms {
		if m[0] > at {
			spans = append(spans, ui.Span{Text: l[at:m[0]]})
		}
		mark := t.Accent.Alpha(.22)
		if shown.line == i && shown.span == m {
			mark = t.Accent.Alpha(.6)
		}
		spans = append(spans, ui.Span{Text: l[m[0]:m[1]], Background: mark, Radius: 3})
		at = m[1]
	}
	if at < len(l) {
		spans = append(spans, ui.Span{Text: l[at:]})
	}
	ui.RichText(c, spans...).FontSize(13).Selectable()
}
