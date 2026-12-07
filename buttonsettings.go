package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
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
	case actSpace:
		return spaceIcon
	case actCopyAs:
		return copyAsIcon
	case actEditCopy:
		return penIcon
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
	case actEdit, actEditCopy:
		return "⌘E"
	case actCopyAs:
		return "⌘K"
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
		// The words, and the reset, on a line of their own: the kinds take the
		// whole width of the next, which eight of them in English need.
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.DetailRowActions()).FontSize(11).TextColor(t.TextMuted).Grow(1).Shrink(1).MinWidth(0)
			_, custom := a.store.RowButtons[g]
			if ui.Button(c, locales.ButtonsReset()).Shrink(0).Disabled(!custom).Clicked() {
				a.store.setButtonLayout(g, nil) // no layout is the one they were made with
				a.settingsChanged()
			}
		})
		names := make([]string, len(actionGroups))
		for i, g := range actionGroups {
			names[i] = groupName(g)
		}
		ui.Segmented(c, &a.buttonsGroup, names...).Label(locales.SectionRowActions())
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
