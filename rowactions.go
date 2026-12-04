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
	actCopyFile = "copy_file"
)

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
	case actCopyFile:
		return locales.ActCopyFile()
	}
	return kind
}

// The kinds of row whose buttons are chosen apart: a copy by what it is, in
// the history and among the snippets alike, and the snippets for what only
// they have.
const (
	groupText    = "text"
	groupImage   = "image"
	groupFiles   = "files"
	groupSnippet = "snippet"
)

var actionGroups = []string{groupText, groupImage, groupFiles, groupSnippet}

// groupActions are the buttons each kind of row can have, in the order the
// settings list them: a button that means nothing to a kind — a path for a
// text — is not offered for it.
var groupActions = map[string][]string{
	groupText:    {actSource, actLink, actPin, actDelete},
	groupImage:   {actSource, actOpen, actPreview, actCopyFile, actPin, actDelete},
	groupFiles:   {actSource, actOpen, actPreview, actReveal, actCopyPath, actPin, actDelete},
	groupSnippet: {actMove, actEdit, actDelete},
}

// groupName is what the settings call a kind of row.
func groupName(g string) string {
	switch g {
	case groupText:
		return locales.FilterText()
	case groupImage:
		return locales.FilterImages()
	case groupFiles:
		return locales.FilterFiles()
	}
	return locales.KindSnippets()
}

// groupOf is the kind of copy x is, for its buttons.
func groupOf(x Snippet) string {
	switch {
	case x.Image != "":
		return groupImage
	case len(x.Files) > 0:
		return groupFiles
	}
	return groupText
}

// showsAction reports whether rows of the kind group show the button kind:
// every one the kind has, but the ones the user hid.
func (s Store) showsAction(group, kind string) bool {
	return slices.Contains(groupActions[group], kind) && !slices.Contains(s.HiddenActions, group+":"+kind)
}

// setShowsAction shows or hides the button kind on rows of the kind group.
func (s *Store) setShowsAction(group, kind string, on bool) {
	key := group + ":" + kind
	s.HiddenActions = slices.DeleteFunc(s.HiddenActions, func(k string) bool { return k == key })
	if !on {
		s.HiddenActions = append(s.HiddenActions, key)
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
	group := groupOf(x)
	// The source, the pin and the delete of a copy are the history's; the
	// snippets have their own, chosen apart.
	historyOnly := func(kind string) bool { return kind == actSource || kind == actPin || kind == actDelete }
	add := func(r rowAct) {
		if a.tab == tabSnippets && historyOnly(r.kind) {
			return
		}
		if a.store.showsAction(group, r.kind) {
			acts = append(acts, r)
		}
	}
	addSnippet := func(r rowAct) {
		if a.store.showsAction(groupSnippet, r.kind) {
			acts = append(acts, r)
		}
	}
	if a.tab == tabHistory && x.Source.known() {
		add(rowAct{kind: actSource, sourceBadge: true})
	}
	if len(x.Files) > 0 {
		open := said.openFiles
		if a.folders[x.ID] {
			open = said.openFolder
		}
		add(rowAct{kind: actOpen, icon: linkIcon, label: open, tint: t.Accent, rest: t.TextMuted, run: on(a.openFiles)})
		add(rowAct{kind: actPreview, icon: eyeIcon, label: said.previewFiles, tint: t.Accent, rest: t.TextMuted, run: on(a.previewFiles)})
		add(rowAct{kind: actReveal, icon: folderIcon, label: said.revealFiles, tint: t.Accent, rest: t.TextMuted, run: on(a.revealFiles)})
		add(rowAct{kind: actCopyPath, icon: pathIcon, label: said.copyPaths, tint: t.Accent, rest: t.TextMuted, run: on(a.copyPaths)})
	}
	if x.Image != "" {
		add(rowAct{kind: actOpen, icon: linkIcon, label: said.openPicture, tint: t.Accent, rest: t.TextMuted, run: on(a.openPicture)})
		add(rowAct{kind: actPreview, icon: eyeIcon, label: said.previewPicture, tint: t.Accent, rest: t.TextMuted, run: on(a.previewPicture)})
		add(rowAct{kind: actCopyFile, icon: fileIcon, label: said.copyAsFile, tint: t.Accent, rest: t.TextMuted, run: on(a.copyPictureAsFile)})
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
			addSnippet(rowAct{kind: actMove, icon: upIcon, label: said.moveUp, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.moveSnippet(-1) })})
		}
		if i < len(a.rows)-1 {
			addSnippet(rowAct{kind: actMove, icon: downIcon, label: said.moveDown, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.moveSnippet(1) })})
		}
	}
	addSnippet(rowAct{kind: actEdit, icon: penIcon, label: said.editRow, tint: t.Accent, rest: t.TextMuted, run: on(func() { a.openEditor(a.rows[a.selected]) })})
	addSnippet(rowAct{kind: actDelete, icon: trashIcon, label: said.deleteRow, tint: t.Danger, rest: t.TextMuted, run: func() { a.later(func() { a.remove(id) }) }})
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

// rowActionsSettings is the settings' section of the row buttons: for each
// kind of row, a box for each button it can have, all ticked unless the user
// unticked them.
func (a *app) rowActionsSettings(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Padding(10, 14).Gap(12).Children(func() {
		ui.Text(c, locales.DetailRowActions()).FontSize(11).TextColor(t.TextMuted)
		for _, g := range actionGroups {
			ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
				ui.Text(c, groupName(g)).FontSize(12).Bold().Width(64).Shrink(0)
				ui.Row(c).Wrap().Gap(14).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					for _, kind := range groupActions[g] {
						on := a.store.showsAction(g, kind)
						// Each box is its own kind's: two kinds' "Open" are two boxes.
						if ui.Checkbox(c.Key(g+":"+kind), &on, rowActionName(kind)).Changed() {
							a.store.setShowsAction(g, kind, on)
							a.settingsChanged()
						}
					}
				})
			})
		}
	})
}
