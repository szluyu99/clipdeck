package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The buttons the chosen row can show at its end, by the name the store keeps
// a hidden one under. Every one of them has keys of its own too, which work
// whether its button shows or not.
const (
	actSource   = "source"
	actOpen     = "open"
	actPreview  = "preview"
	actReveal   = "reveal"
	actCopyPath = "copy_path"
	actLink     = "link"
	actPin      = "pin"
	actDelete   = "delete"
	actMove     = "move"
	actEdit     = "edit"
)

// rowActionKinds are the buttons in the order a row shows them, and the
// settings list them.
var rowActionKinds = []string{actSource, actOpen, actPreview, actReveal, actCopyPath, actLink, actPin, actDelete, actMove, actEdit}

// rowActionName is what the settings call a button.
func rowActionName(kind string) string {
	switch kind {
	case actSource:
		return locales.ActSource()
	case actOpen:
		return locales.ActOpen()
	case actPreview:
		return locales.ActPreview()
	case actReveal:
		return locales.ActReveal()
	case actCopyPath:
		return locales.ActCopyPath()
	case actLink:
		return locales.ActLink()
	case actPin:
		return locales.ActPin()
	case actDelete:
		return locales.ActDelete()
	case actMove:
		return locales.ActMove()
	case actEdit:
		return locales.ActEdit()
	}
	return kind
}

// showsAction reports whether the chosen row shows the button kind: all of
// them do, but the ones the user hid.
func (s Store) showsAction(kind string) bool { return !slices.Contains(s.HiddenActions, kind) }

// setShowsAction shows or hides the button kind.
func (s *Store) setShowsAction(kind string, on bool) {
	s.HiddenActions = slices.DeleteFunc(s.HiddenActions, func(k string) bool { return k == kind })
	if !on {
		s.HiddenActions = append(s.HiddenActions, kind)
	}
	if len(s.HiddenActions) == 0 {
		s.HiddenActions = nil // the default, as an older store has it
	}
}

// rowAct is one button the chosen row shows.
type rowAct struct {
	kind        string
	icon        *ui.SVG
	label       string
	tint, rest  ui.Color
	run         func()
	sourceBadge bool // the app's icon, drawn by sourceAction rather than an SVG
}

// rowActs are the buttons row i, showing x, offers, of the ones the settings
// show, in the order they are drawn.
func (a *app) rowActs(i int, x Snippet, said *labels, t *ui.Theme) []rowAct {
	id := x.ID
	// Each acts on its own row, chosen first: the press may come in a frame
	// whose choice the pointer has already moved.
	on := func(fn func()) func() { return func() { a.later(func() { a.selectID(id); fn() }) } }
	// The chosen row asks every frame: the list is the last one's, emptied.
	acts := a.actsBuf[:0]
	defer func() { a.actsBuf = acts[:0] }()
	add := func(r rowAct) {
		if a.store.showsAction(r.kind) {
			acts = append(acts, r)
		}
	}
	if a.tab == tabHistory && x.Source.known() {
		add(rowAct{kind: actSource, sourceBadge: true})
	}
	if len(x.Files) > 0 {
		add(rowAct{kind: actOpen, icon: linkIcon, label: said.openFiles, tint: t.Accent, rest: t.TextMuted, run: on(a.openFiles)})
		add(rowAct{kind: actPreview, icon: eyeIcon, label: said.previewFiles, tint: t.Accent, rest: t.TextMuted, run: on(a.previewFiles)})
		add(rowAct{kind: actReveal, icon: folderIcon, label: said.revealFiles, tint: t.Accent, rest: t.TextMuted, run: on(a.revealFiles)})
		add(rowAct{kind: actCopyPath, icon: pathIcon, label: said.copyPaths, tint: t.Accent, rest: t.TextMuted, run: on(a.copyPaths)})
	}
	if x.Image != "" {
		add(rowAct{kind: actOpen, icon: linkIcon, label: said.openPicture, tint: t.Accent, rest: t.TextMuted, run: on(a.openPicture)})
	}
	if linkOf(x) != "" {
		add(rowAct{kind: actLink, icon: linkIcon, label: said.openLink, tint: t.Accent, rest: t.TextMuted, run: on(a.openLink)})
	}
	if a.tab == tabHistory {
		pinLabel, pinTint := said.pinRow, t.TextMuted
		if x.Pinned {
			pinLabel, pinTint = said.unpinRow, t.Accent
		}
		add(rowAct{kind: actPin, icon: pinIcon, label: pinLabel, tint: t.Accent, rest: pinTint, run: func() { a.later(func() { a.togglePin(id) }) }})
		add(rowAct{kind: actDelete, icon: trashIcon, label: said.deleteRow, tint: t.Danger, rest: t.TextMuted, run: func() { a.later(func() { a.remove(id) }) }})
		return acts
	}
	if a.query == "" {
		if i > 0 {
			add(rowAct{kind: actMove, icon: upIcon, label: said.moveUp, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.moveSnippet(-1) })})
		}
		if i < len(a.rows)-1 {
			add(rowAct{kind: actMove, icon: downIcon, label: said.moveDown, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.moveSnippet(1) })})
		}
	}
	add(rowAct{kind: actEdit, icon: penIcon, label: said.editRow, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.openEditor(a.rows[a.selected]) })})
	add(rowAct{kind: actDelete, icon: trashIcon, label: said.deleteRow, tint: t.Danger, rest: t.TextMuted, run: func() { a.later(func() { a.remove(id) }) }})
	return acts
}

// drawRowActs draws the chosen row's buttons.
func (a *app) drawRowActs(c *ui.Context, x Snippet, acts []rowAct, said *labels, t *ui.Theme) {
	for _, r := range acts {
		if r.sourceBadge {
			a.sourceAction(c, x, said, t)
			continue
		}
		a.rowAction(c, r.icon, r.label, r.tint, r.rest, r.run)
	}
}

// actsWidth is how wide the end of a row is: the room its details take, or
// the chosen row's buttons, whichever is more. Only the chosen row grows past
// the others, which cuts its text a little shorter and moves nothing else.
func actsWidth(n int) float32 {
	if w := float32(n*24 + max(n-1, 0)*2); w > actionsWidth {
		return w
	}
	return actionsWidth
}

var (
	eyeIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/></svg>`))
	pathIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="8" y="8" width="13" height="13" rx="2"/><path d="M4 16V5a1 1 0 0 1 1-1h11"/><path d="m12 17 3-6"/></svg>`))
)

// rowActionsSettings is the settings' section of the row buttons: a box for
// each, all ticked unless the user unticked it.
func (a *app) rowActionsSettings(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Padding(10, 14).Gap(10).Children(func() {
		ui.Text(c, locales.DetailRowActions()).FontSize(11).TextColor(t.TextMuted)
		ui.Row(c).Wrap().Gap(14).Children(func() {
			for _, kind := range rowActionKinds {
				on := a.store.showsAction(kind)
				if ui.Checkbox(c, &on, rowActionName(kind)).Changed() {
					a.store.setShowsAction(kind, on)
					a.settingsChanged()
				}
			}
		})
	})
}
