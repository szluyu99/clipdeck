package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

	"github.com/szluyu99/clipdeck/locales"
)

// A picture is pasted as a picture most of the time, and as text the rest:
// into a Markdown note, which links to a file, into HTML or CSS, which take
// the picture inline, and into a chat or a form that limits the size of what
// it is sent. The row's "copy as" menu has these, rather than a button each:
// a picture's row has buttons enough already.

// pictureFormatsMenu fills the "copy as" menu of the chosen picture.
func (a *app) pictureFormatsMenu(id string) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		run := func(fn func()) { a.later(func() { a.selectID(id); fn() }) }
		if m.Item(locales.CopyAsMarkdown()).Chosen() {
			run(a.copyPictureMarkdown)
		}
		if m.Item(locales.CopyAsDataURL()).Chosen() {
			run(a.copyPictureDataURL)
		}
		if m.Item(locales.CopyAsJPEG()).Chosen() {
			run(a.copyPictureJPEG)
		}
	}
}

// chosenPicture is the chosen row when it is a picture.
func (a *app) chosenPicture() (Snippet, bool) {
	if a.selected < 0 || a.selected >= len(a.rows) || a.rows[a.selected].Image == "" {
		return Snippet{}, false
	}
	return a.rows[a.selected], true
}

// copyPictureMarkdown copies a Markdown image of the chosen picture, written
// out to a file of its own: the history's file goes when the copy is trimmed,
// and a note would link to nothing.
func (a *app) copyPictureMarkdown() {
	x, ok := a.chosenPicture()
	if !ok {
		return
	}
	p, err := a.pictureFile(x)
	if err != nil {
		a.say(locales.CopyFailed(err.Error()))
		a.invalidate()
		return
	}
	a.copyText(markdownImage(p))
}

// markdownImage is the Markdown of a picture at path p: in angle brackets,
// which a path with spaces needs, as the pictures' names have.
func markdownImage(p string) string {
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	return "![" + name + "](<" + p + ">)"
}

// copyPictureDataURL copies the chosen picture as a data URL, the picture
// itself in the text, for HTML, CSS and the places that take no files.
func (a *app) copyPictureDataURL() {
	x, ok := a.chosenPicture()
	if !ok {
		return
	}
	data, err := os.ReadFile(a.imagePath(x.Image))
	if err != nil {
		a.say(locales.CopyFailed(err.Error()))
		a.invalidate()
		return
	}
	a.copyText("data:image/png;base64," + base64.StdEncoding.EncodeToString(data))
}

// jpegEdge is the longest side of a picture copied compressed: a screenshot of
// a large screen made small enough to send, and still read.
const jpegEdge = 1920

// jpegQuality is the compressed picture's quality, where JPEG's loss is not
// seen in a photograph or a screenshot of text.
const jpegQuality = 82

// copyPictureJPEG copies the chosen picture as a JPEG file, smaller than the
// PNG the history keeps by several times: pasted where a file is sent, it is
// the picture made to be sent.
func (a *app) copyPictureJPEG() {
	x, ok := a.chosenPicture()
	if !ok {
		return
	}
	p, err := a.jpegFile(x)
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

// jpegFile writes the picture x as a JPEG beside its PNG export, named the
// same, and returns its path.
func (a *app) jpegFile(x Snippet) (string, error) {
	png, err := a.pictureFile(x)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(png)
	if err != nil {
		return "", err
	}
	out, err := compressPicture(data)
	if err != nil {
		return "", err
	}
	p := strings.TrimSuffix(png, filepath.Ext(png)) + ".jpg"
	if err := os.WriteFile(p, out, 0600); err != nil {
		return "", err
	}
	return p, nil
}

// compressPicture is a picture as a JPEG, made no larger than jpegEdge on its
// longest side. JPEG has no transparency: what was clear is white, as on the
// page it is most likely pasted on, rather than JPEG's black.
func compressPicture(data []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > jpegEdge {
		w, h = max(w*jpegEdge/long, 1), max(h*jpegEdge/long, 1)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
