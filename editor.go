package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

// Editing a snippet happens in the panel itself, as changing its title always
// did: the rows give way to the title and the text, which is where the user is
// looking, and no window of a window's size opens for a line of text.

// editHeight is how tall the panel becomes to edit: enough for a paragraph,
// and not so tall that it leaves the screen.
const editHeight = 420

// openEditor puts the panel into editing the snippet x.
func (a *app) openEditor(x Snippet) {
	a.editing = x
	a.editTitle = x.Title
	a.editBody = x.Body
	a.editFocus = true
	a.hideCard()
	if a.win != nil && !a.win.IsDestroyed() {
		w, h := a.panelSize()
		a.setPanelSize(w, max(h, editHeight))
	}
	a.invalidate()
}

// newSnippetID marks the editor as writing a snippet that is not yet kept: it
// is kept when saved with text, and is nothing when cancelled.
const newSnippetID = "new"

// newSnippet opens the editor on a snippet of its own, empty, to be written
// rather than kept from a copy: a command typed once and kept for good.
func (a *app) newSnippet() {
	if a.tab != tabSnippets {
		a.switchTab(tabSnippets)
	}
	a.openEditor(Snippet{ID: newSnippetID})
}

// closeEditor puts the panel back to its rows, the snippet as it was.
func (a *app) closeEditor() {
	a.editing = Snippet{}
	a.editFocus = false
	a.editCopy = false
	a.resizePanel()
	a.wantFocus = true
	a.invalidate()
}

// saveEditor keeps what the panel shows into the snippet it edits.
func (a *app) saveEditor() {
	id := a.editing.ID
	title := strings.TrimSpace(a.editTitle)
	if id == newSnippetID {
		a.saveNewSnippet(title)
		return
	}
	for i := range a.store.Snippets {
		x := &a.store.Snippets[i]
		if x.ID != id {
			continue
		}
		if title != "" {
			x.Title = title
		}
		if x.isText() {
			// A snippet with no text left is nothing to keep: it stays as it
			// was, so that clearing the field does not empty it.
			if body := strings.TrimSpace(a.editBody); body != "" {
				x.Body = body
				if title == "" {
					x.Title = snippetTitleOf(body)
				}
			}
		}
		x.Updated = time.Now()
	}
	a.save()
	a.refresh()
	a.closeEditor()
	a.selectID(id)
}

// editKeys takes the keys of the editor's fields before the fields do, which
// would otherwise keep Escape and ⌘S for themselves: the editor would have no
// way out but its buttons.
func (a *app) editKeys(k ui.TextKey) bool {
	if a.editCopy {
		return a.editCopyKeys(k)
	}
	switch {
	case k.Key == ui.KeyEscape && k.Mods == 0:
		a.closeEditor()
		return true
	case k.Key == ui.KeyS && k.Mods&ui.Cmd != 0:
		a.saveEditor()
		return true
	case k.Key == ui.KeyEnter && k.Mods&ui.Cmd != 0:
		a.saveEditor()
		return true
	}
	return false
}

// editorKeys takes the editor's keys: ⌘S keeps it, Escape puts it away.
func (a *app) editorKeys(c *ui.Context) {
	if a.editCopy {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyEnter):
			a.copyEdited(a.store.PasteAfterCopy)
		case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEnter):
			a.copyEdited(!a.store.PasteAfterCopy)
		case c.Shortcut(0, ui.KeyEscape):
			a.closeEditor()
		}
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) || c.Shortcut(ui.Cmd, ui.KeyEnter) {
		a.saveEditor()
		return
	}
	if c.Shortcut(0, ui.KeyEscape) {
		a.closeEditor()
	}
}

// editorView is the panel while it edits a snippet: its title, its text, and
// what keeps them or puts them away.
func (a *app) editorView(c *ui.Context) {
	t := c.Theme()
	if a.editCopy {
		a.editCopyView(c, t)
		return
	}
	ui.Column(c).Fill().Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			heading := locales.EditSnippet()
			if a.editing.ID == newSnippetID {
				heading = locales.NewSnippet()
			}
			ui.Text(c, heading).FontSize(15).Bold()
			ui.Spacer(c).Grow(1)
			if ui.Button(c, locales.Cancel()).MinWidth(64).Shrink(0).Clicked() {
				a.closeEditor()
			}
			if ui.Button(c, locales.Save()).MinWidth(64).Shrink(0).Clicked() {
				a.saveEditor()
			}
		})
		ui.TextInput(c, &a.editTitle).Label(locales.FieldTitle()).FontSize(13).OnTextKey(a.editKeys)
		if a.editing.Image != "" {
			// A picture has no text to edit; its title names it.
			ui.Column(c).Fill().Center().Children(func() {
				ui.Text(c, imageLabel(a.editing)).TextColor(t.TextMuted)
			})
			return
		}
		if len(a.editing.Files) > 0 {
			// Files are where they are: the paths are shown, not edited, since
			// a path typed in by hand is a file that is not there.
			ui.Scroll(c).Fill().Children(func() {
				ui.Text(c, a.editing.Body).Font("monospace").FontSize(12).TextColor(t.TextMuted).Selectable()
			})
			return
		}
		body := ui.TextArea(c, &a.editBody).Fill().Font("monospace").FontSize(13).Label(locales.FieldBody()).OnTextKey(a.editKeys)
		if a.editFocus {
			body.Focus()
			a.editFocus = false
		}
		ui.Text(c, locales.EditHint()).FontSize(11).TextColor(t.TextMuted)
	})
}

// saveNewSnippet keeps what the editor holds as a new snippet, at the end of
// the snippets, unless there is no text, which keeps nothing.
func (a *app) saveNewSnippet(title string) {
	body := trimCopy(a.editBody)
	if strings.TrimSpace(body) == "" {
		a.closeEditor()
		return
	}
	if title == "" {
		title = snippetTitleOf(body)
	}
	now := time.Now()
	id := "snip-" + now.Format("20060102150405.000000000")
	a.store.Snippets = append(a.store.Snippets, Snippet{ID: id, Title: title, Body: body, Updated: now})
	a.save()
	a.refresh()
	a.closeEditor()
	a.selectID(id)
	a.ensureVisible = true
	a.toast(locales.Created())
}

// Changing a copy before it is copied: a command with one word to change, a
// sentence to put right, a JSON with a value to fill. The row is the copy as
// it was made, and stays so; what is copied is the changed text, which the
// history records as the copy it is.

// editsBeforeCopy reports whether the history row x is a text to change before
// it is copied: pictures, files and paths are what they are.
func (a *app) editsBeforeCopy(x Snippet) bool {
	return x.Image == "" && len(x.Files) == 0 && x.Body != "" && a.kindOf(x) != groupPath
}

// openEditCopy puts the panel into changing the chosen history text, to copy.
func (a *app) openEditCopy() {
	if a.tab != tabHistory || a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	x := a.rows[a.selected]
	if !a.editsBeforeCopy(x) {
		return
	}
	a.openEditor(x)
	a.editCopy = true
	a.editBody = a.copiedText(x, false)
}

// editCopyKeys takes the changing editor's keys before its field does: ⌘⏎
// copies, as Enter does in the panel, ⇧⌘⏎ the other way, Escape goes back.
func (a *app) editCopyKeys(k ui.TextKey) bool {
	switch {
	case k.Key == ui.KeyEscape && k.Mods == 0:
		a.closeEditor()
	case k.Key == ui.KeyEnter && k.Mods == ui.Cmd:
		a.copyEdited(a.store.PasteAfterCopy)
	case k.Key == ui.KeyEnter && k.Mods == ui.Cmd|ui.Shift:
		a.copyEdited(!a.store.PasteAfterCopy)
	default:
		return false
	}
	return true
}

// copyEdited copies the changed text, and pastes it when paste says so. A
// text emptied is nothing to copy: the editor stays, for it to be written.
func (a *app) copyEdited(paste bool) {
	text := a.editBody
	if strings.TrimSpace(text) == "" {
		return
	}
	id := a.editing.ID
	if !a.writeText(text) {
		return
	}
	a.closeEditor()
	a.selectID(id)
	a.afterCopy(paste)
	a.invalidate()
}

// editCopyView is the panel while it changes a copy: the text, and what
// copies it or goes back.
func (a *app) editCopyView(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.EditCopyHeading()).FontSize(15).Bold().SingleLine()
			ui.Spacer(c).Grow(1)
			if ui.Button(c, locales.Cancel()).MinWidth(64).Shrink(0).Clicked() {
				a.closeEditor()
			}
			label := locales.EditCopyCopy()
			if a.store.PasteAfterCopy {
				label = locales.EditCopyPaste()
			}
			if ui.Button(c, label).MinWidth(64).Shrink(0).Clicked() {
				a.copyEdited(a.store.PasteAfterCopy)
			}
		})
		body := ui.TextArea(c, &a.editBody).Fill().Font("monospace").FontSize(13).Label(locales.FieldBody()).OnTextKey(a.editKeys)
		if a.editFocus {
			body.Focus()
			a.editFocus = false
		}
		hint := locales.EditCopyHint()
		if a.store.PasteAfterCopy {
			hint = locales.EditCopyPasteHint()
		}
		ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
	})
}
