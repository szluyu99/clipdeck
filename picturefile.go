package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/szluyu99/clipdeck/locales"
)

// exportDir is where a picture copied as a file is written: a folder of the
// system's for files it may clear, since the Finder copies the file where it
// is pasted and the one here is not needed after.
func exportDir() string { return filepath.Join(os.TempDir(), "ClipDeck") }

// allExported reports whether every one of paths is a picture this app wrote
// to be copied as a file.
func allExported(paths []string) bool {
	dir := exportDir() + string(filepath.Separator)
	for _, p := range paths {
		if !strings.HasPrefix(p, dir) {
			return false
		}
	}
	return true
}

// pictureFile writes the picture x to a PNG file named for when it was copied,
// and returns its path. The history keeps a picture under a name made of its
// content, which says nothing to someone who finds it in a folder.
func (a *app) pictureFile(x Snippet) (string, error) {
	data, err := os.ReadFile(a.imagePath(x.Image))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(exportDir(), 0700); err != nil {
		return "", err
	}
	name := locales.PictureFileName(x.Updated.Local().Format("2006-01-02 150405")) + ".png"
	p := filepath.Join(exportDir(), name)
	// Copied again, the file is the one written before.
	if have, err := os.ReadFile(p); err == nil && bytes.Equal(have, data) {
		return p, nil
	}
	if err := os.WriteFile(p, data, 0600); err != nil {
		return "", err
	}
	return p, nil
}

// copyPictureAsFile puts the chosen picture on the clipboard as a PNG file, to
// paste into the Finder, or attach as a file where a picture would be put in
// the text. ⏎ copies it as a picture, which is what most places want.
func (a *app) copyPictureAsFile() {
	if a.selected < 0 || a.selected >= len(a.rows) || a.rows[a.selected].Image == "" {
		return
	}
	p, err := a.pictureFile(a.rows[a.selected])
	if err == nil {
		if a.writeFiles != nil {
			err = a.writeFiles([]string{p})
		} else {
			err = writeFiles([]string{p})
		}
	}
	if err != nil {
		a.say(locales.CopyFailed(err.Error()))
		a.invalidate()
		return
	}
	a.copied = "file:" + p
	a.copiedAt = time.Now()
	a.afterCopy(false)
	a.invalidate()
}
