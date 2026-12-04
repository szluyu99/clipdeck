package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// What a list shows of a copy: every kind, or one kind alone — text,
// pictures, files, and the kinds a text can be. A clipboard history with a few
// screenshots among a hundred lines of text is hard to look through for the
// picture you want, and the other way round too.
const (
	filterAll = iota
	filterText
	filterImages
	filterFiles
	filterColors
	filterLinks
	filterJSON
	filterPaths
)

var filterKinds = []int{filterAll, filterText, filterImages, filterFiles, filterColors, filterLinks, filterJSON, filterPaths}

// filterGroup is the kind of copy a filter keeps.
var filterGroup = [...]string{
	filterText: groupText, filterImages: groupImage, filterFiles: groupFiles,
	filterColors: groupColor, filterLinks: groupLink, filterJSON: groupJSON, filterPaths: groupPath,
}

// kindOfCopy is the kind of x worked out afresh, for a list without an app to
// keep it.
func kindOfCopy(x Snippet) string {
	switch {
	case x.Image != "":
		return groupImage
	case len(x.Files) > 0:
		return groupFiles
	}
	return textKind(x.Body)
}

// keepKind reports whether x is of the kind the filter asks for. Files are not
// text though their Body holds their paths, nor is a colour or a link: a
// filter to the texts is a search for something written.
func keepKind(x Snippet, kind int, kindOf func(Snippet) string) bool {
	if kind == filterAll {
		return true
	}
	if kindOf == nil {
		kindOf = kindOfCopy
	}
	return kindOf(x) == filterGroup[kind]
}

// filterByKind keeps the items of the kind and matching the query.
func filterByKind(xs []Snippet, q string, kind int, keys *searchKeys, kindOf func(Snippet) string) []Snippet {
	out := matchingWith(xs, q, keys)
	keys.done()
	if kind == filterAll {
		return out
	}
	kept := out[:0]
	for _, x := range out {
		if keepKind(x, kind, kindOf) {
			kept = append(kept, x)
		}
	}
	return kept
}

// kindsIn are the kinds xs holds, in the order the filter shows them, with
// all of them first: the filter offers a kind only when the list has some of
// it, since one it does not have shows an empty list and says nothing.
func kindsIn(xs []Snippet, kindOf func(Snippet) string) []int {
	if kindOf == nil {
		kindOf = kindOfCopy
	}
	has := map[string]bool{}
	for _, x := range xs {
		if x.Image == "" && len(x.Files) == 0 && x.Body == "" {
			continue
		}
		has[kindOf(x)] = true
	}
	kinds := []int{filterAll}
	for _, k := range filterKinds[1:] {
		if has[filterGroup[k]] {
			kinds = append(kinds, k)
		}
	}
	return kinds
}

// hasBothKinds reports whether xs holds more than one kind of copy, which is
// when the filter has anything to say: a list of one kind alone shows the same
// rows whichever kind is chosen.
func hasBothKinds(xs []Snippet) bool { return len(kindsIn(xs, nil)) > 2 }

// filterLabels names the kinds, in the language the app shows, by their place
// in filterKinds.
func filterLabels() []string {
	return []string{
		locales.FilterAll(), locales.FilterText(), locales.FilterImages(), locales.FilterFiles(),
		locales.FilterColors(), locales.FilterLinks(), locales.FilterJSON(), locales.FilterPaths(),
	}
}

// filterChoice is the index of the kind chosen, for ui.Segmented.
func (a *app) filterChoice() int {
	for i, k := range filterKinds {
		if k == a.kind {
			return i
		}
	}
	return 0
}

// setFilterChoice takes the index a segmented control reports.
func (a *app) setFilterChoice(choice int) {
	if choice < 0 || choice >= len(filterKinds) {
		return
	}
	a.kind = filterKinds[choice]
	a.selected = 0
	a.hideCard()
	a.refresh()
	a.resizePanel()
	a.invalidate()
}

// filterBar shows the kinds when the list holds both, as plain click targets:
// arrow keys must keep moving the choice in the list, not move a control.
func (a *app) filterBar(c *ui.Context, said *labels) {
	if !a.bothKinds && !a.filtering() {
		return
	}
	t := c.Theme()
	ui.Row(c).Height(filterBarHeight).Gap(10).AlignItems(ui.Center).Children(func() {
		names := filterLabels()
		var kinds []int
		if a.bothKinds {
			kinds = a.filterKinds // one kind: the bar holds the app it is narrowed to alone
		}
		for _, kind := range kinds {
			label := names[kind]
			// A box with a label of its own, not bare text: the surface tells
			// assistive technology which text is a target, and a text that is
			// only draggable is one nobody can press from a reader.
			box := ui.Box(c).Height(20).Padding(0, 6).Radius(5).
				TabStop(false).Label(label + " " + filterRole()).
				KeepFocus()
			color := t.TextMuted
			if a.kind == kind {
				color = t.Accent
				box = box.Background(t.Accent.Alpha(.12))
			}
			if box.Hovered() && a.kind != kind {
				color = t.Text
			}
			box.Children(func() {
				text := ui.Text(c, label).FontSize(12).TextColor(color)
				if a.kind == kind {
					text.Bold()
				}
			})
			if box.Clicked() && a.kind != kind {
				a.kind = kind
				a.selected = 0
				a.hideCard()
				a.refresh()
				a.resizePanel()
				a.invalidate()
			}
		}
		a.fromChip(c, said, t)
		ui.Spacer(c).Grow(1)
		// The end of the bar says what a search found, rather than a line of
		// its own, so typing a query does not push the rows down.
		if a.found != "" {
			ui.Text(c, a.found).FontSize(11).TextColor(t.TextMuted)
		}
	})
}

// filterRole is what a filter button says of itself to a reader, beside the
// kind it shows: that pressing it shows that kind.
func filterRole() string {
	return locales.FilterButton()
}
