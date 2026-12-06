package main

import (
	"slices"
	"strings"

	"github.com/szluyu99/clipdeck/locales"
)

// The buttons the chosen row can show at its end, by the names the store keeps
// their order and their hiding under. Every one of them has keys of its own
// too, which work whether its button shows or not.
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
	actSpace    = "space_cjk"
	actCopyAs   = "copy_as"
	actEditCopy = "edit_copy"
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
	case actSpace:
		return locales.ActSpace()
	case actCopyAs:
		return locales.ActCopyAs()
	case actEditCopy:
		return locales.ActEditCopy()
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
	groupText:    {actSource, actSpace, actCopyAs, actEditCopy, actPin, actDelete},
	groupLink:    {actSource, actLink, actCopyAs, actEditCopy, actPin, actDelete},
	groupColor:   {actSource, actCopyHex, actCopyRGB, actCopyHSL, actPin, actDelete},
	groupJSON:    {actSource, actPretty, actCompact, actCopyAs, actEditCopy, actPin, actDelete},
	groupPath:    {actSource, actOpen, actPreview, actReveal, actPin, actDelete},
	groupImage:   {actSource, actOpen, actPreview, actCopyFile, actCopyAs, actPin, actDelete},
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
	enc := make([]string, len(l))
	for i, b := range l {
		enc[i] = b.kind
		if !b.shown {
			enc[i] = "-" + b.kind
		}
	}
	// As made, the layout is kept as nothing: a hidden one is marked, so it
	// never compares equal.
	if len(l) == 0 || slices.Equal(enc, groupActions[group]) {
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
