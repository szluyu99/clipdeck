package main

import "github.com/egoist/mygo/ui"

// filesRow draws a copy of files: an icon, their name, and the folder they are
// in beneath it. The paths in full are a long line of folders that all start
// the same way, which says less than the name the Finder showed.
func (a *app) filesRow(c *ui.Context, x Snippet, t *ui.Theme) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Children(func() {
		ui.Icon(c, fileIcon).Size(18, 18).TextColor(t.TextMuted).Shrink(0)
		ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			name := filesName(x)
			if a.tab == tabSnippets && x.Title != "" {
				name = x.Title
			}
			ui.Text(c, name).MaxLines(1).Truncated()
			ui.Text(c, filesPlace(x)).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Truncated()
		})
	})
}

var fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Z"/><path d="M14 3v6h6"/></svg>`))
