package main

import (
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/szluyu99/clipdeck/locales"
)

// rowsFor is what the rows were made from: refreshRows makes them again
// only when it changed.
type rowsFor struct {
	tab, history, snippets int
	query                  string
	kind                   int
	from                   string
	when                   int
	day                    string // a span of days moves on at midnight
	version                int
}

// rowsKey is what the rows are made from, now.
func (a *app) rowsKey() rowsFor {
	day := ""
	if a.timed() {
		day = time.Now().Format(dayLayout)
	}
	return rowsFor{a.tab, len(a.store.History), len(a.store.Snippets), a.query, a.kind, a.fromApp.ID, a.when, day, a.version}
}

// refreshRows makes the rows again if what they show changed since the last
// frame; a frame where only the pointer moved keeps them.
func (a *app) refreshRows() {
	k := a.rowsKey()
	if k == a.rowsMade {
		return
	}
	a.refresh()
}

func (a *app) refresh() {
	// What the rows cut short is learned again for the rows made now: their
	// width, or the lines they draw, may have changed.
	a.cutRows = map[string]bool{}
	a.rowsMade = a.rowsKey()
	list := a.store.History
	if a.tab == tabSnippets {
		list = a.store.Snippets
	}
	// The filter is worth showing only when the list it filters holds both
	// kinds: one kind alone shows the same rows whichever is chosen. A choice
	// of kind that no longer says anything goes with the bar that offered it —
	// otherwise a list whose pictures were all deleted stays empty, filtered to
	// a kind it no longer holds, with nothing on screen to say why.
	a.filterKinds = kindsIn(list, a.kindOf)
	a.bothKinds = len(a.filterKinds) > 2
	if !a.bothKinds || !slices.Contains(a.filterKinds, a.kind) {
		a.kind = filterAll
	}
	kept := filterByKind(list, a.query, a.kind, &a.searchKeys, a.kindOf)
	// The history may be narrowed to the copies of one app, which the snippets
	// are not: a snippet is kept for what it says, not where it was copied.
	if a.tab == tabHistory && a.fromApp.ID != "" {
		kept = fromApp(kept, a.fromApp.ID)
	}
	if a.timed() {
		kept = keepWhen(kept, a.when, time.Now())
	}
	if a.tab == tabSnippets {
		a.rows = kept
	} else {
		a.rows = sortHistory(kept)
	}
	if len(a.rows) == 0 {
		a.selected = -1
	} else if a.selected >= len(a.rows) {
		a.selected = 0
	}
	// What a row shows of its copy is folded and said here, where the rows are
	// made: folding a log, or saying a number in words, takes a frame that a
	// pointer moving over the list does not need. The lines an earlier list
	// made go with it, which a map of the copies' text could not do.
	a.pruneMerge()
	a.pruneKinds()
	a.makeRowTexts()
	a.header = [2]string{locales.TabHistory(len(a.store.History)), locales.TabSnippets(len(a.store.Snippets))}
	// A search says how much it found, over the count of the list it searched:
	// "历史 334" is every copy kept, "找到 7 条" is what the query reached.
	a.found = ""
	if (a.query != "" || a.narrowed()) && len(a.rows) > 0 {
		a.found = locales.Found(len(a.rows))
	}
}

// makeRowTexts makes what each row draws of its copy, and says its age, once
// for the rows, rather than in every frame.
func (a *app) makeRowTexts() {
	if cap(a.rowAges) < len(a.rows) {
		a.rowAges = make([]string, len(a.rows))
	} else {
		a.rowAges = a.rowAges[:len(a.rows)]
	}
	if cap(a.rowShapes) < len(a.rows) {
		a.rowShapes = make([]rowShape, len(a.rows))
	} else {
		a.rowShapes = a.rowShapes[:len(a.rows)]
	}
	// The query as matching has it, so that what a row marks is what it was
	// found by.
	q := oneSpace(strings.ToLower(a.query))
	for i, x := range a.rows {
		a.rowShapes[i] = shapeFor(x, q, a.tab == tabSnippets, a.store.rowLines())
		// A path is drawn as a file is, and a link with its page's title over
		// it: two lines each, drawn whole.
		switch a.kindOf(x) {
		case groupPath:
			if a.tab == tabHistory {
				a.rowShapes[i] = rowShape{text: filepath.Base(strings.TrimSpace(x.Body)), lines: 2, total: 2}
			}
		case groupLink:
			if x.LinkTitle != "" && a.tab == tabHistory {
				a.rowShapes[i] = rowShape{text: x.LinkTitle, lines: 2, total: 2}
			}
		}
	}
	a.findGoneFiles()
	a.agesAt = time.Now()
	a.makeRowAges()
}

// agesEvery is how often the ages of the rows are said again: they are minutes
// and hours, which a panel left open should not keep saying wrong.
const agesEvery = 20 * time.Second

// makeRowAges says how old each row is, as its corner shows it.
func (a *app) makeRowAges() {
	for i, x := range a.rows {
		a.rowAges[i] = a.ago(time.Since(x.Updated))
	}
}

// rowAge says how old row i is.
func (a *app) rowAge(i int) string {
	if time.Since(a.agesAt) >= agesEvery {
		a.makeRowAges()
		a.agesAt = time.Now()
	}
	return a.rowAges[i]
}

// switchTab shows the other list, its first row chosen.
func (a *app) switchTab(tab int) {
	if tab != a.tab {
		// The list comes in from the side the tab lies on, so that turning
		// to the snippets reads as going right and turning back as going
		// left, as the tabs are drawn.
		a.tabDir = 1
		if tab == tabHistory {
			a.tabDir = -1
		}
	}
	a.tab = tab
	a.selected = 0
	a.ensureVisible = true
	a.hideCard()
	a.confirmClear = false
	a.refresh()
	a.resizePanel()
	a.invalidate()
}

// keepSelected saves the history row chosen among the snippets, so that newer
// copies do not push it out.
func (a *app) keepSelected() {
	if a.tab != tabHistory || a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	if keepItem(&a.store, a.rows[a.selected], time.Now()) {
		a.save()
		a.toast(locales.Kept())
	} else {
		a.toast(locales.KeptAlready())
	}
	a.invalidate()
}

// removeSelected deletes the chosen row, from the history or the snippets.
func (a *app) removeSelected() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	a.remove(a.rows[a.selected].ID)
}

// remove deletes item id from the list showing, the choice staying in place.
func (a *app) remove(id string) {
	list := &a.store.History
	if a.tab == tabSnippets {
		list = &a.store.Snippets
	}
	at := -1
	for i, x := range *list {
		if x.ID == id {
			at = i
			break
		}
	}
	if at < 0 {
		return
	}
	gone := (*list)[at]
	*list = removeID(*list, id)
	a.save()
	// The picture's file stays while the undo can bring the row back: the
	// pruning spares it, and the next delete, which takes the undo's place,
	// lets the one before go.
	a.undo = &undoable{x: gone, at: at, tab: a.tab}
	a.pruneImages()
	a.hideCard()
	a.lastHoverID = ""
	a.refresh()
	if a.selected >= len(a.rows) {
		a.selected = len(a.rows) - 1
	}
	a.resizePanel()
	a.toastUndo(locales.Deleted())
	a.invalidate()
}

// undoable is the row a delete took, and where it was, for as long as it can
// be put back.
type undoable struct {
	x   Snippet
	at  int
	tab int
}

// undoRemove puts back the row the last delete took, where it was, and chooses
// it.
func (a *app) undoRemove() {
	u := a.undo
	if u == nil {
		return
	}
	a.undo = nil
	list := &a.store.History
	if u.tab == tabSnippets {
		list = &a.store.Snippets
	}
	for _, x := range *list {
		if x.ID == u.x.ID {
			return // back already
		}
	}
	at := min(u.at, len(*list))
	*list = append((*list)[:at:at], append([]Snippet{u.x}, (*list)[at:]...)...)
	a.save()
	if a.tab != u.tab {
		a.switchTab(u.tab)
	}
	a.refresh()
	a.selectID(u.x.ID)
	a.ensureVisible = true
	a.resizePanel()
	a.invalidate()
}

func (a *app) togglePin(id string) {
	if a.tab != tabHistory {
		return
	}
	for i := range a.store.History {
		if a.store.History[i].ID == id {
			a.store.History[i].Pinned = !a.store.History[i].Pinned
			if a.store.History[i].Pinned {
				a.toast(locales.PinnedNow())
			} else {
				a.toast(locales.Unpinned())
			}
		}
	}
	a.save()
	a.refresh()
	a.selectID(id)
	a.ensureVisible = true
	a.invalidate()
}

// moveSnippet moves the chosen snippet one place up or down among the rows
// that show, while the list keeps an order of its own: not while a search
// narrows it, whose rows are not a list to reorder.
//
// The rows are read, not counted: the filter can show the texts of a list
// whose pictures sit between them, so a row's place is not its snippet's place
// in the store. What moves is the snippet the chosen row shows, over or under
// the snippet the row beyond it shows, and the rows between them — pictures
// the filter left out — keep their places.
func (a *app) moveSnippet(d int) {
	if a.tab != tabSnippets || a.query != "" || a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	to := a.selected + d
	if to < 0 || to >= len(a.rows) {
		return
	}
	id := a.rows[a.selected].ID
	// Up goes over the row above, down under the row below: both are a place
	// in the store, which moveRows takes as "before this one".
	at := a.storeIndex(a.rows[to].ID)
	if at < 0 {
		return
	}
	if d > 0 {
		at++
	}
	from := a.storeIndex(id)
	if from < 0 {
		return
	}
	a.store.Snippets = moveRows(a.store.Snippets, []int{from}, at)
	a.save()
	a.refresh()
	a.selectID(id)
	a.ensureVisible = true
	a.invalidate()
}

// reorder moves the snippets at rows to before row to, as a drag drops them.
// The rows are the ones that show, which the filter may have thinned: what
// moves is the snippets they show, in their places in the store.
func (a *app) reorder(rows []int, to int) {
	if a.tab != tabSnippets || a.query != "" || len(rows) == 0 {
		return
	}
	picked := make([]int, 0, len(rows))
	id := ""
	for _, r := range rows {
		if r < 0 || r >= len(a.rows) {
			continue
		}
		if i := a.storeIndex(a.rows[r].ID); i >= 0 {
			picked = append(picked, i)
		}
		if id == "" {
			id = a.rows[r].ID
		}
	}
	if len(picked) == 0 {
		return
	}
	// Dropped among the rows, the snippets go before the one the row shows
	// there; dropped past the last row, they go to the end.
	at := len(a.store.Snippets)
	if to >= 0 && to < len(a.rows) {
		if i := a.storeIndex(a.rows[to].ID); i >= 0 {
			at = i
		}
	}
	a.store.Snippets = moveRows(a.store.Snippets, picked, at)
	a.save()
	a.refresh()
	a.selectID(id)
	a.invalidate()
}

// storeIndex is where the snippet id is kept, or -1.
func (a *app) storeIndex(id string) int {
	for i := range a.store.Snippets {
		if a.store.Snippets[i].ID == id {
			return i
		}
	}
	return -1
}

// emptyText says why the list is empty.
func (a *app) emptyText(said *labels) string {
	switch {
	case a.query != "":
		return said.emptyMatch
	case a.tab == tabSnippets:
		return said.emptySnippets
	}
	return said.emptyHistory
}

// ago says how long ago, as a row's corner shows it.
func (a *app) ago(d time.Duration) string {
	// The ages of the rows are a handful of numbers, said again every frame:
	// the text of each is kept as it is said, as the sayings without
	// arguments are. A minute at most, a day at most: a list says both.
	switch {
	case d < time.Minute:
		if a.ages.now == "" {
			a.ages.now = locales.AgoNow()
		}
		return a.ages.now
	case d < time.Hour:
		return a.ages.minutes(int(d.Minutes()))
	case d < 24*time.Hour:
		return a.ages.hours(int(d.Hours()))
	}
	return a.ages.days(int(d.Hours() / 24))
}

// ages keeps the ages the rows say, as they are said.
type ages struct {
	now       string
	inMinutes string
	inHours   string
	inDays    string
	m, h, d   int // the count each of them was said for
}

func (a *ages) minutes(n int) string {
	if a.inMinutes == "" || a.m != n {
		a.inMinutes, a.m = locales.AgoMinutes(n), n
	}
	return a.inMinutes
}

func (a *ages) hours(n int) string {
	if a.inHours == "" || a.h != n {
		a.inHours, a.h = locales.AgoHours(n), n
	}
	return a.inHours
}

func (a *ages) days(n int) string {
	if a.inDays == "" || a.d != n {
		a.inDays, a.d = locales.AgoDays(n), n
	}
	return a.inDays
}

// lineCount says how many lines a copy has, as a row shows it. The numbers are
// the few a list holds, said again every frame.
func (a *app) lineCount(n int) string {
	if n < len(a.lineTexts) && a.lineTexts[n] != "" {
		return a.lineTexts[n]
	}
	if n >= len(a.lineTexts) {
		grown := make([]string, n+8)
		copy(grown, a.lineTexts)
		a.lineTexts = grown
	}
	a.lineTexts[n] = locales.LineCount(n)
	return a.lineTexts[n]
}

// rowLine is the start of a text folded onto one line, as a row shows it:
// a row shows one line, and laying out a whole long copy, a log of
// megabytes, to show its start would take the frame.
func rowLine(s string) string { return oneSpace(head(s, 400)) }

// previewText is the first n characters of a text, as the card shows it, and
// whether it is cut.
func previewText(s string, n int) (string, bool) {
	h := headRunes(s, n)
	return h, len(h) < len(s)
}

// headRunes is the first n characters of s, whole.
func headRunes(s string, n int) string {
	if len(s) <= n {
		return s // fewer bytes than n: fewer characters too
	}
	i := 0
	for at := range s {
		if i == n {
			return s[:at]
		}
		i++
	}
	return s
}

// head is at most the first n bytes of s, cut between runes.
func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// numberWidth is the width a row's number takes at 11 points: about six points
// a digit, and a little more than a short number needs so that the rows keep
// their text in one line as the list grows into three digits.
func numberWidth(n int) int {
	switch {
	case n < 10:
		return 20
	case n < 100:
		return 26
	default:
		return 32
	}
}

// rowShape is what a row draws of its copy, and how many lines of it: a copy of
// several lines two of them, as it was written, so that the shape of the row
// says what kind of thing the copy is; one line of anything else.
type rowShape struct {
	text  string
	lines int
	// total is how many lines the copy has, of which the row draws lines.
	total int
	// marks are where a search's query is in text, while there is one.
	marks [][2]int
	// inPicture says text is the line of a picture's text a search found it
	// by, which the row shows in the place of the picture's name.
	inPicture bool
}

// shapeMax is as much of a copy of several lines as a row draws: the two lines
// it shows are the first two, and the rest is what the card is for.
const shapeMax = 200

func (a *app) rowShape(i int) rowShape { return a.rowShapes[i] }

// whole reports whether the row draws all of its copy: every line of it, and
// none cut short at the row's end. A row drawn whole needs no card.
func (r rowShape) whole(cut bool) bool { return !cut && r.total <= r.lines }

// shapeOf is what a row draws of x, and how many lines of it, which the tests
// ask of a copy without an app.
func shapeOf(x Snippet, n int) rowShape {
	if !x.IsMultiline() {
		return rowShape{text: oneSpace(x.Body), lines: 1, total: 1}
	}
	all := trimCopy(x.Body)
	total := strings.Count(all, "\n") + 1
	// The first lines, with the indentation they were written with: the shape
	// of a block of code is part of what it says. Only as much of the text is
	// split as the row draws.
	lines := strings.SplitN(head(all, shapeMax*n), "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return rowShape{text: strings.Join(lines, "\n"), lines: len(lines), total: total}
}
