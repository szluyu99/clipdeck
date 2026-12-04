package main

import (
	"slices"
	"strings"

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
	actCopyHex  = "copy_hex"
	actCopyRGB  = "copy_rgb"
	actCopyHSL  = "copy_hsl"
	actPretty   = "json_pretty"
	actCompact  = "json_compact"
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
	case actCopyHex:
		return locales.ActCopyHex()
	case actCopyRGB:
		return locales.ActCopyRGB()
	case actCopyHSL:
		return locales.ActCopyHSL()
	case actPretty:
		return locales.ActJSONPretty()
	case actCompact:
		return locales.ActJSONCompact()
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

var actionGroups = []string{groupText, groupLink, groupColor, groupJSON, groupPath, groupImage, groupFiles, groupSnippet}

// groupActions are the buttons each kind of row can have, in the order the
// settings list them: a button that means nothing to a kind — a path for a
// text — is not offered for it.
var groupActions = map[string][]string{
	groupText:    {actSource, actPin, actDelete},
	groupLink:    {actSource, actLink, actPin, actDelete},
	groupColor:   {actSource, actCopyHex, actCopyRGB, actCopyHSL, actPin, actDelete},
	groupJSON:    {actSource, actPretty, actCompact, actPin, actDelete},
	groupPath:    {actSource, actOpen, actPreview, actReveal, actPin, actDelete},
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
	case groupColor:
		return locales.FilterColors()
	case groupLink:
		return locales.FilterLinks()
	case groupJSON:
		return locales.FilterJSON()
	case groupPath:
		return locales.FilterPaths()
	}
	return locales.KindSnippets()
}

// buttonSlot is a button of a kind of row as the settings place it: where, by
// its place in the list, and whether it shows.
type buttonSlot struct {
	kind  string
	shown bool
}

// buttonLayout is the buttons of the kind group in the order the user gave
// them, each shown or not. A button the store does not mention — every one,
// in a store that was never changed, or one a later version added — comes
// after, shown, in the order it was made in.
func (s Store) buttonLayout(group string) []buttonSlot {
	all := groupActions[group]
	out := make([]buttonSlot, 0, len(all))
	has := func(kind string) bool {
		return slices.ContainsFunc(out, func(b buttonSlot) bool { return b.kind == kind })
	}
	for _, e := range s.RowButtons[group] {
		kind, hidden := strings.CutPrefix(e, "-")
		if slices.Contains(all, kind) && !has(kind) {
			out = append(out, buttonSlot{kind, !hidden})
		}
	}
	for _, kind := range all {
		if !has(kind) {
			out = append(out, buttonSlot{kind, true})
		}
	}
	return out
}

// setButtonLayout keeps the buttons of the kind group as l places them: in
// order, a hidden one marked with a "-". The layout they were made with is
// kept as nothing, so that a store left as it was says so.
func (s *Store) setButtonLayout(group string, l []buttonSlot) {
	def := true
	enc := make([]string, len(l))
	for i, b := range l {
		enc[i] = b.kind
		if !b.shown {
			enc[i] = "-" + b.kind
			def = false
		}
		if i >= len(groupActions[group]) || groupActions[group][i] != b.kind {
			def = false
		}
	}
	if def {
		delete(s.RowButtons, group)
		if len(s.RowButtons) == 0 {
			s.RowButtons = nil
		}
		return
	}
	if s.RowButtons == nil {
		s.RowButtons = map[string][]string{}
	}
	s.RowButtons[group] = enc
}

// showsAction reports whether rows of the kind group show the button kind:
// every one the kind has, but the ones the user turned off.
func (s Store) showsAction(group, kind string) bool {
	for _, b := range s.buttonLayout(group) {
		if b.kind == kind {
			return b.shown
		}
	}
	return false
}

// setShowsAction shows or hides the button kind on rows of the kind group.
func (s *Store) setShowsAction(group, kind string, on bool) {
	l := s.buttonLayout(group)
	for i := range l {
		if l[i].kind == kind {
			l[i].shown = on
		}
	}
	s.setButtonLayout(group, l)
}

// moveButtons moves the buttons of the kind group at rows, in their order,
// to before the one at to (the number of buttons for the end), as a drag in
// the settings' list drops them.
func (s *Store) moveButtons(group string, rows []int, to int) {
	l := s.buttonLayout(group)
	moving := make([]bool, len(l))
	var picked []buttonSlot
	for _, r := range rows {
		if r >= 0 && r < len(l) && !moving[r] {
			moving[r] = true
			picked = append(picked, l[r])
		}
	}
	out := make([]buttonSlot, 0, len(l))
	at := -1
	for i, b := range l {
		if i == to && at < 0 {
			at = len(out)
		}
		if !moving[i] {
			out = append(out, b)
		}
	}
	if at < 0 {
		at = len(out)
	}
	out = append(out[:at], append(picked, out[at:]...)...)
	s.setButtonLayout(group, out)
}

// rowAct is one button the chosen row shows.
type rowAct struct {
	kind        string
	icon        *ui.SVG
	label       string
	tint, rest  ui.Color
	run         func()
	sourceBadge bool   // the app's icon, drawn by sourceAction rather than an SVG
	word        string // drawn as a word rather than an icon: HEX, RGB, HSL say more than three palettes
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
	// The buttons the row can have are gathered, then laid out in the order
	// the settings give them. The chosen row asks every frame: the lists are
	// the last one's, emptied.
	acts, cands, snips := a.actsBuf[:0], a.candsBuf[:0], a.snipsBuf[:0]
	defer func() { a.actsBuf, a.candsBuf, a.snipsBuf = acts[:0], cands[:0], snips[:0] }()
	group := a.kindOf(x)
	// The source, the pin and the delete of a copy are the history's; the
	// snippets have their own, chosen apart.
	historyOnly := func(kind string) bool { return kind == actSource || kind == actPin || kind == actDelete }
	add := func(r rowAct) {
		if a.tab == tabSnippets && historyOnly(r.kind) {
			return
		}
		cands = append(cands, r)
	}
	addSnippet := func(r rowAct) { snips = append(snips, r) }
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
	if a.tab == tabHistory && x.Source.known() {
		add(rowAct{kind: actSource, sourceBadge: true})
	}
	if len(x.Files) > 0 || group == groupPath {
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
	if group == groupColor {
		if c, ok := parseColor(x.Body); ok {
			for _, f := range []struct {
				kind, value string
				word        string
			}{{actCopyHex, c.hex(), "HEX"}, {actCopyRGB, c.rgb(), "RGB"}, {actCopyHSL, c.hsl(), "HSL"}} {
				value := f.value
				add(rowAct{kind: f.kind, icon: colorIcon, word: f.word, label: locales.CopyAsValue(value), tint: t.Accent, rest: t.TextMuted, run: on(func() { a.copyText(value) })})
			}
		}
	}
	if group == groupJSON {
		add(rowAct{kind: actPretty, icon: braceIcon, label: rowActionName(actPretty), tint: t.Accent, rest: t.TextMuted, run: on(func() { a.copyJSON(prettyJSON) })})
		add(rowAct{kind: actCompact, icon: compactIcon, label: rowActionName(actCompact), tint: t.Accent, rest: t.TextMuted, run: on(func() { a.copyJSON(compactJSON) })})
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
		lay(group, cands)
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
	lay(group, cands)
	lay(groupSnippet, snips)
	return acts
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
		a.rowAction(c, r.icon, r.label, r.tint, r.rest, r.run)
	}
}

// wordAction is rowAction with a word in the place of the icon.
func (a *app) wordAction(c *ui.Context, word, label string, tint, rest ui.Color, fn func()) {
	b := ui.Box(c).Size(wordActionWidth, 24).Radius(6).Center().KeepFocus().Label(label).Tooltip(label)
	color := rest
	if b.Hovered() {
		b.Background(tint.Alpha(0.12))
		color = tint
	}
	b.Children(func() { ui.Text(c, word).FontSize(10.5).Bold().TextColor(color).SingleLine() })
	if b.Clicked() {
		fn()
	}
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
	eyeIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/></svg>`))
	pathIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="8" y="8" width="13" height="13" rx="2"/><path d="M4 16V5a1 1 0 0 1 1-1h11"/><path d="m12 17 3-6"/></svg>`))
)

// searchedGroup is the kind of row a search of the settings names: by the
// kind's name, else by a button's, the kind shown kept when it has the
// button; -1 for none.
func searchedGroup(q string, shown int) int {
	if q == "" {
		return -1
	}
	q = strings.ToLower(q)
	namesButton := func(g string) bool {
		return slices.ContainsFunc(groupActions[g], func(k string) bool { return containsFold(rowActionName(k), q) })
	}
	if i := slices.IndexFunc(actionGroups, func(g string) bool { return containsFold(groupName(g), q) }); i >= 0 {
		return i
	}
	if namesButton(actionGroups[shown]) {
		return shown
	}
	return slices.IndexFunc(actionGroups, namesButton)
}

// actIcon is the icon of the button kind, as the row draws it.
func actIcon(kind string) *ui.SVG {
	switch kind {
	case actSource:
		return appIcon
	case actOpen, actLink:
		return linkIcon
	case actPreview:
		return eyeIcon
	case actReveal:
		return folderIcon
	case actCopyPath:
		return pathIcon
	case actCopyFile:
		return fileIcon
	case actPin:
		return pinIcon
	case actDelete:
		return trashIcon
	case actMove:
		return upIcon
	case actEdit:
		return penIcon
	case actCopyHex, actCopyRGB, actCopyHSL:
		return colorIcon
	case actPretty:
		return braceIcon
	case actCompact:
		return compactIcon
	}
	return fileIcon
}

// actKeys are the keys that do what the button kind does, as the settings
// show them beside it: the button can go, and the keys stay.
func actKeys(kind string) string {
	switch kind {
	case actOpen, actLink:
		return "⌘O"
	case actPreview:
		return "⌘L"
	case actReveal:
		return "⌘R"
	case actCopyPath:
		return "⌥⌘C"
	case actCopyFile:
		return "⌥⏎"
	case actPin:
		return "⌘P"
	case actDelete:
		return "⌘D"
	case actMove:
		return "⌘[  ⌘]"
	case actEdit:
		return "⌘E"
	}
	return ""
}

// buttonRowHeight is how tall a button's row in the settings is.
const buttonRowHeight = 36

// rowActionsSettings is the settings' section of the row buttons: a kind of
// row chosen at its top, what its chosen row shows, and its buttons in their
// order, each turned on or off, dragged to another place.
func (a *app) rowActionsSettings(c *ui.Context, t *ui.Theme) {
	if a.buttonsGroup < 0 || a.buttonsGroup >= len(actionGroups) {
		a.buttonsGroup = 0
	}
	// A search that found the page by a kind's name, or a button's, shows
	// that kind: a search for JSON is looking for JSON's buttons. Once, as
	// the words change: a kind chosen after is the user's.
	if q := strings.TrimSpace(a.settingsQuery); q != a.buttonsQuery {
		a.buttonsQuery = q
		if i := searchedGroup(q, a.buttonsGroup); i >= 0 {
			a.buttonsGroup = i
		}
	}
	g := actionGroups[a.buttonsGroup]
	layout := a.store.buttonLayout(g)
	ui.Column(c).Padding(12, 14).Gap(12).Children(func() {
		ui.Text(c, locales.DetailRowActions()).FontSize(11).TextColor(t.TextMuted)
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			names := make([]string, len(actionGroups))
			for i, g := range actionGroups {
				names[i] = groupName(g)
			}
			ui.Segmented(c, &a.buttonsGroup, names...).Label(locales.SectionRowActions())
			ui.Spacer(c).Grow(1)
			_, custom := a.store.RowButtons[g]
			if ui.Button(c, locales.ButtonsReset()).Shrink(0).Disabled(!custom).Clicked() {
				a.store.setButtonLayout(g, nil) // no layout is the one they were made with
				a.settingsChanged()
			}
		})
		// What the chosen row of this kind shows, as it shows it.
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(6, 10).Radius(8).Background(t.Accent.Alpha(.08)).Children(func() {
			ui.Text(c, locales.ButtonsPreview()).FontSize(11).TextColor(t.TextMuted)
			ui.Spacer(c).Grow(1)
			n := 0
			for _, b := range layout {
				if b.shown {
					ui.Icon(c, actIcon(b.kind)).Size(14, 14).TextColor(t.TextMuted).Label(rowActionName(b.kind))
					n++
				}
			}
			if n == 0 {
				ui.Text(c, locales.ButtonsNone()).FontSize(11).TextColor(t.TextMuted)
			}
		})
		a.buttonsList.Reorder = func(rows []int, to int) {
			a.store.moveButtons(g, rows, to)
			a.settingsChanged()
		}
		ui.List(c.Key("buttons-"+g), &a.buttonsList, len(layout), func(i int) {
			b := layout[i]
			ui.Row(c).Height(buttonRowHeight).Padding(0, 4).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, gripIcon).Size(12, 12).TextColor(t.TextMuted.Alpha(.6)).Shrink(0)
				color := t.Text
				if !b.shown {
					color = t.TextMuted
				}
				ui.Icon(c, actIcon(b.kind)).Size(15, 15).TextColor(color).Shrink(0)
				ui.Text(c, rowActionName(b.kind)).FontSize(13).TextColor(color).Grow(1).Shrink(1).MinWidth(0)
				if k := actKeys(b.kind); k != "" {
					ui.Text(c, k).FontSize(11).TextColor(t.TextMuted).Shrink(0)
				}
				on := b.shown
				if ui.Switch(c, &on).Label(locales.ShowButton(rowActionName(b.kind))).Shrink(0).Changed() {
					a.store.setShowsAction(g, b.kind, on)
					a.settingsChanged()
				}
			})
		}).ItemKey(func(i int) any { return layout[i].kind }).
			Height(float32(len(layout)*(buttonRowHeight+1))).
			Dividers(1, t.Text.Alpha(.06))
	})
}

var (
	colorIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="13.5" cy="6.5" r="1.5"/><circle cx="17.5" cy="10.5" r="1.5"/><circle cx="8.5" cy="7.5" r="1.5"/><circle cx="6.5" cy="12.5" r="1.5"/><path d="M12 2a10 10 0 0 0 0 20c1.1 0 2-.9 2-2 0-.5-.2-1-.5-1.3-.3-.4-.5-.8-.5-1.3 0-1.1.9-2 2-2h2.4A5.6 5.6 0 0 0 22 9.8C22 5.5 17.5 2 12 2Z"/></svg>`))
	braceIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5a2 2 0 0 0 2 2h1"/><path d="M16 21h1a2 2 0 0 0 2-2v-5a2 2 0 0 1 2-2 2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1"/></svg>`))
	compactIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12h16"/><path d="m8 8-4 4 4 4"/><path d="m16 8 4 4-4 4"/></svg>`))
	appIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="16" rx="4"/></svg>`))
	gripIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><circle cx="9" cy="6" r="1.6"/><circle cx="15" cy="6" r="1.6"/><circle cx="9" cy="12" r="1.6"/><circle cx="15" cy="12" r="1.6"/><circle cx="9" cy="18" r="1.6"/><circle cx="15" cy="18" r="1.6"/></svg>`))
)
