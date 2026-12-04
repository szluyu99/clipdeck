package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// filesRow draws a copy of files: an icon, their name, and the folder they are
// in beneath it. The paths in full are a long line of folders that all start
// the same way, which says less than the name the Finder showed.
func (a *app) filesRow(c *ui.Context, x Snippet, said *labels, t *ui.Theme) {
	gone := a.filesGone[x.ID]
	ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Children(func() {
		if b := a.fileIcon(x); b != nil {
			ui.Image(c, b).Size(20, 20).Fit(ui.Contain).Shrink(0)
		} else {
			ui.Icon(c, fileIcon).Size(18, 18).TextColor(t.TextMuted).Shrink(0)
		}
		ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			name := filesName(x)
			if a.tab == tabSnippets && x.Title != "" {
				name = x.Title
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
				text := ui.Text(c, name).MaxLines(1).Shrink(1).MinWidth(0)
				if gone {
					text.TextColor(t.TextMuted)
					// Copying them would put a path to nothing on the clipboard:
					// the row says so before it is tried.
					ui.Row(c).Padding(1, 6, 1, 6).Radius(4).Background(t.Danger.Alpha(.1)).Shrink(0).Children(func() {
						ui.Text(c, said.filesGoneTag).FontSize(10.5).TextColor(t.Danger).MaxLines(1)
					})
				}
			})
			ui.Text(c, filesPlace(x)).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Truncated()
		})
	})
}

var (
	fileIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Z"/><path d="M14 3v6h6"/></svg>`))
	folderIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/></svg>`))
)

// findGoneFiles notes the rows of files of which one was moved or deleted since
// it was copied. It is asked as the rows are made, not as they are drawn: a
// look at the disk for every row of every frame is not what a frame is for.
func (a *app) findGoneFiles() {
	clear(a.filesGone)
	clear(a.folders)
	for _, x := range a.rows {
		if len(x.Files) == 0 {
			continue
		}
		if missingFile(x.Files) != "" {
			if a.filesGone == nil {
				a.filesGone = map[string]bool{}
			}
			a.filesGone[x.ID] = true
			continue
		}
		// One folder copied is opened in the Finder, as a folder is: its row
		// says so on its button.
		if len(x.Files) == 1 {
			if fi, err := os.Stat(x.Files[0]); err == nil && fi.IsDir() {
				if a.folders == nil {
					a.folders = map[string]bool{}
				}
				a.folders[x.ID] = true
			}
		}
	}
}

// fileIconPx is how large the icon of a row of files is drawn, in pixels: 20
// points at twice the scale, which is what a Retina screen shows sharp.
const fileIconPx = 40

// fileIcon is the icon the Finder shows for the first of x's files — a PDF's,
// a folder's, an app's own — kept by its path, as the apps' icons are: asked
// once, the rows drawing it many times. A file that is gone has the icon of
// its kind instead, which needs no file.
func (a *app) fileIcon(x Snippet) *ui.Bitmap {
	if len(x.Files) == 0 {
		return nil
	}
	p := x.Files[0]
	gone := a.filesGone[x.ID]
	key := p
	if gone {
		key = "gone:" + p // the icon of the kind, and not the one kept for the file
	}
	if b, ok := a.fileIcons[key]; ok {
		return b
	}
	if a.fileIcons == nil {
		a.fileIcons = map[string]*ui.Bitmap{}
	}
	var png []byte
	switch {
	case a.iconOf != nil:
		png = a.iconOf(p)
	case gone:
		png, _ = shellTypeIcon(filepath.Ext(p), fileIconPx)
	default:
		png, _ = shellFileIcon(p, fileIconPx)
	}
	var b *ui.Bitmap
	if len(png) > 0 {
		b, _ = ui.DecodeBitmapScaled(png, fileIconPx)
	}
	// Remembered either way, so that a file with no icon is asked about once.
	a.fileIcons[key] = b
	return b
}

// missingFile is the first of paths that is not there any more, or "".
func missingFile(paths []string) string {
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			return p
		}
	}
	return ""
}

// errFilesGone says which of paths is gone, or is nil when none is.
func errFilesGone(paths []string) error {
	if p := missingFile(paths); p != "" {
		return errors.New(locales.FilesGone(filepath.Base(p)))
	}
	return nil
}

// fileDrag is what dragging a row of files out of the panel carries: the files.
func fileDrag(paths []string) transfer.Data {
	d, _ := transfer.FileData(paths...)
	return d
}

// fileShell is what the panel asks of the system for files. A nil field is
// mygo's; the tests give their own.
type fileShell struct {
	open    func(path string) error
	reveal  func(path string)
	preview func(path string) error
}

func (s fileShell) openPath(p string) error {
	if s.open != nil {
		return s.open(p)
	}
	return mygo.Shell.OpenPath(p)
}

func (s fileShell) revealPath(p string) {
	if s.reveal != nil {
		s.reveal(p)
		return
	}
	mygo.Shell.ShowItemInFolder(p)
}

func (s fileShell) previewPath(p string) error {
	if s.preview != nil {
		return s.preview(p)
	}
	return mygo.Shell.PreviewItem(p)
}

// chosenFiles reports whether the chosen row is a copy of files.
func (a *app) chosenFiles() bool {
	return a.selected >= 0 && a.selected < len(a.rows) && len(a.rows[a.selected].Files) > 0
}

// maxOpened is how many files ⌘O opens at once: a copy of a whole folder's
// files is a window for each, and past a few that is a mistake to undo.
const maxOpened = 10

// openFiles opens the chosen files, each in the app the system opens it with,
// and puts the panel away: the files are where the user is going.
func (a *app) openFiles() {
	if !a.chosenFiles() {
		return
	}
	x := a.rows[a.selected]
	if err := errFilesGone(x.Files); err != nil {
		a.say(err.Error())
		return
	}
	for i, p := range x.Files {
		if i == maxOpened {
			break
		}
		if err := a.shell.openPath(p); err != nil {
			a.say(err.Error())
			return
		}
	}
	if !a.pinned {
		a.hide()
	}
}

// openPicture opens the chosen picture in the app the system opens pictures
// with, to look at it whole, zoom into it or send it on, and puts the panel
// away. It is the copy the history keeps, a PNG beside the store.
func (a *app) openPicture() {
	if a.selected < 0 || a.selected >= len(a.rows) || a.rows[a.selected].Image == "" {
		return
	}
	if err := a.shell.openPath(a.imagePath(a.rows[a.selected].Image)); err != nil {
		a.say(err.Error())
		return
	}
	if !a.pinned {
		a.hide()
	}
}

// previewPicture shows the chosen picture in Quick Look, the panel staying.
func (a *app) previewPicture() {
	if a.selected < 0 || a.selected >= len(a.rows) || a.rows[a.selected].Image == "" {
		return
	}
	if err := a.shell.previewPath(a.imagePath(a.rows[a.selected].Image)); err != nil {
		a.say(err.Error())
	}
}

// revealFiles shows the chosen files in the Finder, the first of them chosen
// there, and puts the panel away.
func (a *app) revealFiles() {
	if !a.chosenFiles() {
		return
	}
	x := a.rows[a.selected]
	// A file that is gone is shown by its folder, where it was, if that is
	// still there: it is where to look for what became of it.
	p := x.Files[0]
	if _, err := os.Stat(p); err != nil {
		if _, err := os.Stat(filepath.Dir(p)); err != nil {
			a.say(locales.FilesGone(filepath.Base(p)))
			return
		}
		p = filepath.Dir(p)
	}
	a.shell.revealPath(p)
	if !a.pinned {
		a.hide()
	}
}

// previewFiles shows the first of the chosen files in Quick Look. The panel
// stays: the preview is a look, and the row is still to be copied or not.
func (a *app) previewFiles() {
	if !a.chosenFiles() {
		return
	}
	x := a.rows[a.selected]
	if err := errFilesGone(x.Files[:1]); err != nil {
		a.say(err.Error())
		return
	}
	if err := a.shell.previewPath(x.Files[0]); err != nil {
		a.say(err.Error())
	}
}

// copyPaths copies where the chosen files are, as text: a line each, for a
// terminal or a message that wants the path and not the file.
func (a *app) copyPaths() {
	if !a.chosenFiles() {
		return
	}
	text := strings.Join(a.rows[a.selected].Files, "\n")
	write := a.write
	if write == nil {
		write = func(s string) error { return mygo.Clipboard.Write(transfer.TextData(s)) }
	}
	if err := write(text); err != nil {
		a.say(locales.CopyFailed(err.Error()))
		return
	}
	a.copied = text
	a.copiedAt = time.Now()
	a.afterCopy(false)
	a.invalidate()
}
