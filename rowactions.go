package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// rowAct is one button the chosen row shows.
type rowAct struct {
	kind        string
	icon        *ui.SVG
	label       string
	tint, rest  ui.Color
	run         func()
	sourceBadge bool           // the app's icon, drawn by sourceAction rather than an SVG
	word        string         // drawn as a word rather than an icon: HEX, RGB, HSL say more than three palettes
	menu        func(*ui.Menu) // opens a menu of these rather than running
}

// wordActionWidth is how wide a button drawn as a word is.
const wordActionWidth = 34

// rowActs are the buttons row i, showing x, offers, of the ones the settings
// show, in the order they are drawn.
func (a *app) rowActs(i int, x Snippet, said *labels, t *ui.Theme) []rowAct {
	id := x.ID
	// Each acts on its own row, chosen first: the press may come in a frame
	// whose choice the pointer has already moved.
	on := func(fn func()) func() { return func() { a.later(func() { a.selectID(id); fn() }) } }
	// A button has its kind's icon, and the accent under the pointer, unless
	// it says otherwise.
	act := func(kind, label string, run func()) rowAct {
		return rowAct{kind: kind, icon: actIcon(kind), label: label, tint: t.Accent, rest: t.TextMuted, run: run}
	}
	// The buttons the row can have are gathered, then laid out in the order
	// the settings give them. The chosen row asks every frame: the lists are
	// the last one's, emptied.
	acts, cands, snips := a.actsBuf[:0], a.candsBuf[:0], a.snipsBuf[:0]
	defer func() { a.actsBuf, a.candsBuf, a.snipsBuf = acts[:0], cands[:0], snips[:0] }()
	lay := func(group string, from []rowAct) {
		for _, b := range a.store.buttonLayout(group) {
			if !b.shown {
				continue
			}
			for _, r := range from {
				if r.kind == b.kind {
					acts = append(acts, r) // the move is two buttons, kept together
				}
			}
		}
	}
	group := a.kindOf(x)
	remove := act(actDelete, said.deleteRow, func() { a.later(func() { a.remove(id) }) })
	remove.tint = t.Danger
	if a.tab == tabHistory && x.Source.known() {
		cands = append(cands, rowAct{kind: actSource, sourceBadge: true})
	}
	switch {
	case len(x.Files) > 0 || group == groupPath:
		open := said.openFiles
		if a.folders[x.ID] {
			open = said.openFolder
		}
		cands = append(cands,
			act(actOpen, open, on(a.openFiles)),
			act(actPreview, said.previewFiles, on(a.previewFiles)),
			act(actReveal, said.revealFiles, on(a.revealFiles)),
			act(actCopyPath, said.copyPaths, on(a.copyPaths)))
	case x.Image != "":
		cands = append(cands,
			act(actOpen, said.openPicture, on(a.openPicture)),
			act(actPreview, said.previewPicture, on(a.previewPicture)),
			act(actCopyFile, said.copyAsFile, on(a.copyPictureAsFile)))
		as := act(actCopyAs, said.copyAs, nil)
		as.menu = a.pictureFormatsMenu(id)
		cands = append(cands, as)
	case group == groupColor:
		if c, ok := parseColor(x.Body); ok {
			for _, f := range [...]struct{ kind, value, word string }{
				{actCopyHex, c.hex(), "HEX"}, {actCopyRGB, c.rgb(), "RGB"}, {actCopyHSL, c.hsl(), "HSL"},
			} {
				b := act(f.kind, locales.CopyAsValue(f.value), on(func() { a.copyText(f.value) }))
				b.word = f.word
				cands = append(cands, b)
			}
		}
	case group == groupJSON:
		cands = append(cands,
			act(actPretty, rowActionName(actPretty), on(func() { a.copyJSON(prettyJSON) })),
			act(actCompact, rowActionName(actCompact), on(func() { a.copyJSON(compactJSON) })))
	case group == groupLink:
		cands = append(cands, act(actLink, said.openLink, on(a.openLink)))
	case a.spacingChanges(x):
		cands = append(cands, act(actSpace, a.spaceLabel(), on(a.copyOther)))
	}
	if x.isText() && (group == groupText || group == groupLink || group == groupJSON) {
		as := act(actCopyAs, said.copyAs, nil)
		as.menu = a.textFormsMenu(id)
		cands = append(cands, as)
	}
	if a.tab == tabHistory && a.editsBeforeCopy(x) {
		cands = append(cands, act(actEditCopy, said.editCopy, on(a.openEditCopy)))
	}
	if a.tab == tabHistory {
		pin := act(actPin, said.pinRow, func() { a.later(func() { a.togglePin(id) }) })
		if x.Pinned {
			pin.label, pin.rest = said.unpinRow, t.Accent
		}
		cands = append(cands, pin, remove)
		lay(group, cands)
		return acts
	}
	// A snippet has the buttons of what it holds, and the snippets' own.
	if a.query == "" {
		if i > 0 {
			snips = append(snips, act(actMove, said.moveUp, on(func() { a.moveSnippet(-1) })))
		}
		if i < len(a.rows)-1 {
			down := act(actMove, said.moveDown, on(func() { a.moveSnippet(1) }))
			down.icon = downIcon
			snips = append(snips, down)
		}
	}
	snips = append(snips, act(actEdit, said.editRow, on(func() { a.openEditor(a.rows[a.selected]) })), remove)
	lay(group, cands)
	lay(groupSnippet, snips)
	return acts
}

// copyAsMenuRow reports whether the chosen row draws a Copy As button, whose
// menu ⌘K opens. A row told it was copied draws its mark in place of the
// buttons, and one whose settings hide the button has none to open.
func (a *app) copyAsMenuRow() bool {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return false
	}
	x := a.rows[a.selected]
	if x.ID == a.flashID {
		return false
	}
	if x.Image == "" {
		if !x.isText() {
			return false
		}
		switch a.kindOf(x) {
		case groupText, groupLink, groupJSON:
		default:
			return false
		}
	}
	for _, b := range a.store.buttonLayout(a.kindOf(x)) {
		if b.kind == actCopyAs {
			return b.shown
		}
	}
	return false
}

// drawRowActs draws the chosen row's buttons.
func (a *app) drawRowActs(c *ui.Context, x Snippet, acts []rowAct, said *labels, t *ui.Theme) {
	for _, r := range acts {
		if r.sourceBadge {
			a.sourceAction(c, x, said, t)
			continue
		}
		if r.word != "" {
			a.wordAction(c, r.word, r.label, r.tint, r.rest, r.run)
			continue
		}
		if r.menu != nil {
			a.menuAction(c, r.icon, r.label, r.tint, r.rest, r.menu)
			continue
		}
		a.rowAction(c, r.icon, r.label, r.tint, r.rest, r.run)
	}
}

// menuAction is rowAction with a menu where the press would run it. The
// chosen row's Copy As menu opens by the key as well: ⌘K sets a.copyMenu,
// and the menu takes the focus with its items for the arrows.
func (a *app) menuAction(c *ui.Context, icon *ui.SVG, label string, tint, rest ui.Color, menu func(*ui.Menu)) {
	b := actionBox(c, 24, label, tint, rest, func(color ui.Color) {
		ui.Icon(c, icon).Size(14, 14).TextColor(color)
	})
	b.PopoverMenuButton(menu, ui.PopoverMenuButtonOptions{Open: a.copyMenu})
}

// wordAction is rowAction with a word in the place of the icon.
func (a *app) wordAction(c *ui.Context, word, label string, tint, rest ui.Color, fn func()) {
	actionButton(c, wordActionWidth, label, tint, rest, fn, func(color ui.Color) {
		ui.Text(c, word).FontSize(10.5).Bold().TextColor(color).SingleLine()
	})
}

// actsWidth is how wide the end of a row is: the room its details take, or
// the chosen row's buttons, whichever is more. Only the chosen row grows past
// the others, which cuts its text a little shorter and moves nothing else.
func actsWidth(acts []rowAct) float32 {
	w := float32(max(len(acts)-1, 0) * 2)
	for _, r := range acts {
		if r.word != "" {
			w += wordActionWidth
		} else {
			w += 24
		}
	}
	return max(w, actionsWidth)
}

var (
	eyeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/></svg>`))
	// A gap between two letters: the space put between Chinese and Latin.
	spaceIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 17V7"/><path d="M21 17V7"/><path d="M7 15v2h10v-2"/></svg>`))
	// Two pages, a picture going over into another kind of thing.
	copyAsIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="10" height="10" rx="2"/><circle cx="6.5" cy="6.5" r="1"/><path d="m13 10-3-3-5 5"/><path d="M15 9h4a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-8a2 2 0 0 1-2-2v-4"/><path d="M14 15h4"/><path d="M14 18h2"/></svg>`))
	pathIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="8" y="8" width="13" height="13" rx="2"/><path d="M4 16V5a1 1 0 0 1 1-1h11"/><path d="m12 17 3-6"/></svg>`))
)
