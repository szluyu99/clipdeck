package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A merge copies several texts as one: the lines gathered from a few pages
// for a note, the paths of a few files for a command. The rows are chosen with
// ⇧ — a click, or ⇧↑ and ⇧↓ — and numbered in the order they were chosen,
// which is the order they are copied in: the order the user wants is the one
// they picked them in, not the one the history happens to hold them in.
//
// While two or more are chosen, a bar under the rows says how many, what goes
// between them, and copies them; ⏎ copies them too, and Escape lets them go.

// The ways a merge's texts are joined, in the order the bar offers them.
var mergeJoins = []string{"\n", "\n\n", " ", ", "}

func mergeJoinLabels() []string {
	return []string{locales.JoinNewline(), locales.JoinBlank(), locales.JoinSpace(), locales.JoinComma()}
}

// merging reports whether rows are chosen to be copied as one: from the first,
// so that the bar says at once what a ⇧ did.
func (a *app) merging() bool { return len(a.merge) > 0 }

// mergeAt is the place of the copy id in the merge, from 1, or 0.
func (a *app) mergeAt(id string) int { return slices.Index(a.merge, id) + 1 }

// mergeText is what a copy adds to a merge: a text as it is, files as their
// paths. A picture adds nothing.
func mergeText(x Snippet) (string, bool) {
	if x.Image != "" {
		return "", false
	}
	if len(x.Files) > 0 {
		return strings.Join(x.Files, "\n"), true
	}
	return trimCopy(x.Body), true
}

// toggleMerge chooses row i for the merge, or lets it go.
func (a *app) toggleMerge(i int) {
	if i < 0 || i >= len(a.rows) {
		return
	}
	x := a.rows[i]
	if at := a.mergeAt(x.ID); at > 0 {
		a.merge = slices.Delete(a.merge, at-1, at)
	} else {
		a.addToMerge(x)
	}
	a.selected = i
	a.ensureVisible = true
	a.resizePanel()
	a.invalidate()
}

func (a *app) addToMerge(x Snippet) {
	if _, ok := mergeText(x); !ok {
		a.toast(locales.MergeOnlyText())
		return
	}
	if a.mergeAt(x.ID) == 0 {
		a.merge = append(a.merge, x.ID)
	}
}

// extendMerge moves the choice by d rows with ⇧ held, taking the row it moves
// to into the merge, or letting it go when it goes back over a row it took.
func (a *app) extendMerge(d int) {
	if len(a.rows) == 0 {
		return
	}
	from := max(a.selected, 0)
	to := from + d
	if to < 0 || to >= len(a.rows) {
		return
	}
	// The row it leaves is taken too: the first ⇧↓ takes two, and one after
	// a plain arrow moved away from the rows already chosen starts where the
	// choice is, as a Finder list does.
	if a.mergeAt(a.rows[from].ID) == 0 {
		a.addToMerge(a.rows[from])
	}
	x := a.rows[to]
	if a.mergeAt(x.ID) > 0 && a.mergeAt(a.rows[from].ID) == len(a.merge) {
		// Back over the way it came: the row it leaves is let go.
		a.merge = a.merge[:len(a.merge)-1]
	} else {
		a.addToMerge(x)
	}
	a.selected = to
	a.ensureVisible = true
	a.kbdMoved = true
	a.hideCard()
	a.resizePanel()
	a.invalidate()
}

// clearMerge lets the chosen rows go.
func (a *app) clearMerge() {
	if len(a.merge) == 0 {
		return
	}
	a.merge = nil
	a.resizePanel()
	a.invalidate()
}

// mergeItems are the copies the user has, by ID, history and snippets both:
// a merge is gathered across searches and tabs — a search for one piece, then
// another — so a row a search left out is still in it.
func (a *app) mergeItems() map[string]Snippet {
	byID := make(map[string]Snippet, len(a.merge))
	for _, xs := range [][]Snippet{a.store.History, a.store.Snippets} {
		for _, x := range xs {
			if a.mergeAt(x.ID) > 0 {
				byID[x.ID] = x
			}
		}
	}
	return byID
}

// pruneMerge drops from the merge the copies the user no longer has.
func (a *app) pruneMerge() {
	if len(a.merge) == 0 {
		return
	}
	have := a.mergeItems()
	a.merge = slices.DeleteFunc(a.merge, func(id string) bool { _, ok := have[id]; return !ok })
}

// mergedText is the chosen texts, in the order they were chosen, joined.
func (a *app) mergedText() string {
	byID := a.mergeItems()
	parts := make([]string, 0, len(a.merge))
	for _, id := range a.merge {
		x := byID[id]
		if t, ok := mergeText(x); ok && t != "" {
			if a.store.AutoSpace && a.spaceable(x) {
				t = spaceCJK(t)
			}
			parts = append(parts, t)
		}
	}
	join := mergeJoins[0]
	if a.store.MergeJoin >= 0 && a.store.MergeJoin < len(mergeJoins) {
		join = mergeJoins[a.store.MergeJoin]
	}
	return strings.Join(parts, join)
}

// copyMerge copies the chosen texts as one, and pastes them when paste says
// so, as a row's copy does. The choice goes with the copy.
func (a *app) copyMerge(paste bool) {
	if !a.merging() {
		return
	}
	n := len(a.merge)
	if !a.writeText(a.mergedText()) {
		return
	}
	a.merge = nil
	if !paste && (a.store.KeepOpen || a.pinned) {
		a.toast(locales.MergedN(n))
	}
	a.resizePanel()
	a.afterCopy(paste)
	a.invalidate()
}

// mergeBarHeight is what the merge bar adds to the panel.
const mergeBarHeight = 40

// mergeBar draws what a merge offers, under the rows, while there is one.
func (a *app) mergeBar(c *ui.Context, t *ui.Theme) {
	if !a.merging() {
		return
	}
	// How many are chosen is said by the rows, numbered in their order, and
	// to a reader by the bar's label: in English its words and the buttons'
	// are more than the panel's width.
	ui.Row(c).Height(mergeBarHeight-6).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8).
		Background(t.Accent.Alpha(.1)).Border(1, t.Accent.Alpha(.3)).Shrink(0).
		Label(locales.MergeCount(len(a.merge))).Children(func() {
		join := a.store.MergeJoin
		if ui.Segmented(c, &join, mergeJoinLabels()...).Label(locales.MergeJoin()).KeepFocus().Changed() {
			a.store.MergeJoin = join
			a.save()
		}
		// Let go by a cross, its words in its tooltip: the bar has the room
		// of the panel's width, and the copy's button is what must show whole.
		a.rowAction(c, crossIcon, locales.MergeClear(), t.Danger, t.TextMuted, func() { a.later(a.clearMerge) })
		ui.Spacer(c).Grow(1)
		if ui.Button(c, locales.QueueStart()).KeepFocus().Shrink(0).Tooltip(locales.QueueStartHint()).Clicked() {
			a.later(a.startQueue)
		}
		if ui.PrimaryButton(c, locales.MergeCopy()).KeepFocus().Shrink(0).Clicked() {
			a.later(func() { a.copyMerge(false) })
		}
	})
}

var crossIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

// mergeMark draws the place of a chosen row in the merge, where its number is.
func (a *app) mergeMark(c *ui.Context, at int, t *ui.Theme) {
	width := float32(numberWidth(len(a.rows)))
	ui.Box(c).Width(width).Shrink(0).Center().Children(func() {
		ui.Box(c).Size(18, 18).Radius(9).Center().Background(t.Accent).Children(func() {
			ui.Text(c, strconv.Itoa(at)).FontSize(10.5).Bold().TextColor(ui.RGBA(255, 255, 255, 1)).SingleLine()
		})
	})
}
