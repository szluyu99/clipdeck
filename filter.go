package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// What a list shows of a copy: both kinds, the text alone, or the pictures
// alone. A clipboard history with a few screenshots among a hundred lines of
// text is hard to look through for the picture you want, and the other way
// round too.
const (
	filterAll = iota
	filterText
	filterImages
)

var filterKinds = []int{filterAll, filterText, filterImages}

// keepKind reports whether x is of the kind the filter asks for.
func keepKind(x Snippet, kind int) bool {
	switch kind {
	case filterText:
		// Files are not text, though their Body holds their paths: a filter to
		// the texts is a search for something written.
		return x.isText()
	case filterImages:
		return x.Image != ""
	}
	return true
}

// filterByKind keeps the items of the kind and matching the query.
func filterByKind(xs []Snippet, q string, kind int, keys *searchKeys) []Snippet {
	out := matchingWith(xs, q, keys)
	keys.done()
	if kind == filterAll {
		return out
	}
	kept := out[:0]
	for _, x := range out {
		if keepKind(x, kind) {
			kept = append(kept, x)
		}
	}
	return kept
}

// hasBothKinds reports whether xs holds text and pictures both, which is when
// the filter has anything to say: a list of one kind alone shows the same rows
// whichever kind is chosen.
func hasBothKinds(xs []Snippet) bool {
	text, image := false, false
	for _, x := range xs {
		if x.Image != "" {
			image = true
		} else if x.isText() && x.Body != "" {
			text = true
		}
		if text && image {
			return true
		}
	}
	return false
}

// filterLabels names the kinds, in the language the app shows.
func filterLabels() []string {
	return []string{locales.FilterAll(), locales.FilterText(), locales.FilterImages()}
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
		labels := filterLabels()
		if !a.bothKinds {
			labels = nil // one kind: the bar holds the app it is narrowed to alone
		}
		for i, kind := range filterKinds[:len(labels)] {
			// A box with a label of its own, not bare text: the surface tells
			// assistive technology which text is a target, and a text that is
			// only draggable is one nobody can press from a reader.
			box := ui.Box(c).Height(20).Padding(0, 6).Radius(5).
				TabStop(false).Label(labels[i] + " " + filterRole()).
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
				text := ui.Text(c, labels[i]).FontSize(12).TextColor(color)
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
