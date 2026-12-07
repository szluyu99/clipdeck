package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A copy longer than its row shows is read whole before it is pasted: a log,
// a document, a JSON, which the row cuts to two lines. ⌘L reads it in the
// panel, as ⌘L looks at a picture or at files, and Escape puts it away. The
// text is selectable, and ⌘⏎ copies it, the panel's default action.

// readHeight is how tall the panel becomes to read a copy: room for a page,
// and not so tall that it leaves the screen.
const readHeight = 520

// openReader puts the panel into reading the chosen copy whole.
func (a *app) openReader() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	x := a.rows[a.selected]
	if !x.isText() || x.Body == "" {
		return
	}
	a.reading = x
	a.hideCard()
	if a.win != nil && !a.win.IsDestroyed() {
		w, h := a.panelSize()
		a.setPanelSize(w, max(h, readHeight))
	}
	a.invalidate()
}

// closeReader puts the panel back to its rows.
func (a *app) closeReader() {
	a.reading = Snippet{}
	a.resizePanel()
	a.wantFocus = true
	a.invalidate()
}

// readerKeys takes the reader's keys before the panel's: ⌘⏎ copies the copy,
// Escape puts it away.
func (a *app) readerKeys(c *ui.Context) {
	switch {
	case c.Shortcut(0, ui.KeyEscape):
		a.closeReader()
	case c.Shortcut(ui.Cmd, ui.KeyEnter):
		a.copyRead()
	}
}

// copyRead copies the copy the reader shows, as Enter copies its row, and
// puts the panel back.
func (a *app) copyRead() {
	id := a.reading.ID
	a.closeReader()
	if a.selectID(id) {
		a.copy()
	}
}

// readerView is the panel while it reads a copy: the whole text, and what
// copies it or puts it away.
func (a *app) readerView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.ReadHeading()).FontSize(15).Bold().SingleLine()
			ui.Spacer(c).Grow(1)
			if ui.Button(c, locales.Cancel()).MinWidth(64).Shrink(0).Clicked() {
				a.closeReader()
			}
			if ui.Button(c, locales.EditCopyCopy()).MinWidth(64).Shrink(0).Clicked() {
				a.copyRead()
			}
		})
		ui.Scroll(c).Fill().Children(func() {
			ui.Text(c, a.reading.Body).FontSize(13).Selectable()
		})
		ui.Text(c, locales.ReadHint()).FontSize(11).TextColor(t.TextMuted)
	})
}
