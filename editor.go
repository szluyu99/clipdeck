package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// openEditor shows the window that edits a snippet's title and its text, which
// is what a snippet is kept for: a line that the user comes back to and
// changes, rather than one they keep again from the history and delete.
func (a *app) openEditor(x Snippet) {
	a.editing = x
	a.editTitle = x.Title
	a.editBody = x.Body
	a.editFocus = true
	if a.win == nil {
		return // under go test there are no windows
	}
	if a.editWin == nil || a.editWin.IsDestroyed() {
		a.newEditorWindow()
	}
	if a.editWin == nil {
		return
	}
	a.editWin.Show()
	a.editWin.Focus()
}

func (a *app) newEditorWindow() {
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "编辑片段", Width: 480, Height: 420,
		MinWidth: 380, MinHeight: 300, Hidden: true, Content: ui.View(a.editorView),
	})
	// Closing the window puts the edit away, so that the panel has the keys
	// back, and the next one opens with the snippet it is asked for.
	w.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		a.closeEditor()
	})
	a.editWin = w
}

// closeEditor puts the window away, the snippet as it was.
func (a *app) closeEditor() {
	if a.editWin != nil && !a.editWin.IsDestroyed() {
		a.editWin.Hide()
	}
	a.editing = Snippet{}
	a.focusPanel()
}

// saveEditor keeps what the window shows into the snippet it edits.
func (a *app) saveEditor() {
	id := a.editing.ID
	title := strings.TrimSpace(a.editTitle)
	for i := range a.store.Snippets {
		x := &a.store.Snippets[i]
		if x.ID != id {
			continue
		}
		if title != "" {
			x.Title = title
		}
		if x.Image == "" {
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
	a.invalidate()
}

// editorView is the window's content: the title, the text, and the buttons
// that keep them or put them away.
func (a *app) editorView(c *ui.Context) {
	t := c.Theme()
	if c.Shortcut(0, ui.KeyEscape) {
		a.closeEditor()
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) || c.Shortcut(ui.Cmd, ui.KeyEnter) {
		a.saveEditor()
		return
	}
	ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
		ui.Text(c, "标题").FontSize(11).Bold().TextColor(t.TextMuted)
		ui.TextInput(c, &a.editTitle).Fill().Label("标题").FontSize(13)
		if a.editing.Image != "" {
			// A picture has no text to edit; its title names it.
			ui.Spacer(c).Grow(1)
		} else {
			ui.Text(c, "内容").FontSize(11).Bold().TextColor(t.TextMuted)
			body := ui.TextArea(c, &a.editBody).Fill().Font("monospace").FontSize(13).Label("内容")
			if a.editFocus {
				body.Focus()
				a.editFocus = false
			}
		}
		ui.Row(c).Gap(8).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "⌘S 保存 · Esc 取消").FontSize(11).TextColor(t.TextMuted)
			ui.Button(c, "取消").MinWidth(72).Shrink(0).OnClick(a.closeEditor)
			if ui.Button(c, "保存").MinWidth(72).Shrink(0).Clicked() {
				a.saveEditor()
			}
		})
	})
}
