package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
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
	base := locales.PictureFileName(x.Updated.Local().Format("2006-01-02 150405"))
	// Two pictures copied in one second have one name: the second is
	// numbered, as the Finder numbers a copy, rather than written over the
	// first, which may be pasted somewhere still. Copied again, a picture is
	// the file written before.
	for n := 1; ; n++ {
		p := filepath.Join(exportDir(), base+".png")
		if n > 1 {
			p = filepath.Join(exportDir(), base+" "+strconv.Itoa(n)+".png")
		}
		have, err := os.ReadFile(p)
		if err == nil && bytes.Equal(have, data) {
			return p, nil
		}
		if err == nil {
			continue
		}
		if err := os.WriteFile(p, data, 0600); err != nil {
			return "", err
		}
		return p, nil
	}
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
		err = a.putFiles([]string{p})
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
