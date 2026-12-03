package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Pictures are PNG files in the images folder beside the store, named by their
// content, so that the same picture copied twice is one file. Each has a small
// copy beside it, which is what a row draws.
const (
	maxImageBytes = 20 << 20 // the largest picture the history keeps
	smallSuffix   = ".small" // what names the small copy of a picture
	thumbSide     = 128      // the longer side of it in pixels: a row is 48 points wide, 96 pixels on a 2x screen
	thumbCache    = 64       // how many of them are kept decoded
)

func (a *app) imagePath(name string) string {
	return filepath.Join(filepath.Dir(a.path), "images", name)
}

// thumbPath is the small copy of a picture: reading the whole one for a 48 by
// 30 row would decode megabytes every time it comes into sight.
func (a *app) thumbPath(name string) string {
	return a.imagePath(name) + smallSuffix
}

// saveImage keeps a copied PNG in the images folder, named by its content, and
// has its small copy made beside it.
func (a *app) saveImage(data []byte) (name string, w, h int, ok bool) {
	if len(data) == 0 || len(data) > maxImageBytes {
		return "", 0, 0, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", 0, 0, false
	}
	sum := sha256.Sum256(data)
	name = hex.EncodeToString(sum[:12]) + ".png"
	p := a.imagePath(name)
	if _, err := os.Stat(p); err != nil {
		if os.MkdirAll(filepath.Dir(p), 0755) != nil || os.WriteFile(p, data, 0644) != nil {
			return "", 0, 0, false
		}
		// Making it means decoding the whole picture, tens of megabytes for a
		// screenshot: it is made beside the copy, not in the way of it.
		if a.inlineThumbs {
			a.makeThumb(name, data)
		} else {
			go a.makeThumb(name, data)
		}
	}
	return name, cfg.Width, cfg.Height, true
}

// makeThumb writes the small copy of a picture, one decode of it rather than
// one per frame it shows in.
func (a *app) makeThumb(name string, data []byte) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return
	}
	var buf bytes.Buffer
	if png.Encode(&buf, shrinkImage(src, thumbSide)) != nil {
		return
	}
	// Written in a file of its own and moved onto the name: a frame reading
	// the small copy never finds half of one, and two of them being made at
	// once, as a copy and a frame of an older picture can be, never write in
	// the same one.
	p := a.thumbPath(name)
	f, err := os.CreateTemp(filepath.Dir(p), filepath.Base(p)+".*.tmp")
	if err != nil {
		return
	}
	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		os.Remove(f.Name())
		return
	}
	if f.Close() != nil {
		os.Remove(f.Name())
		return
	}
	if os.Rename(f.Name(), p) != nil {
		os.Remove(f.Name())
	}
}

// pruneImages deletes the picture files nothing refers to any more.
func (a *app) pruneImages() {
	used := usedImages(a.store)
	// A row the last delete took can come back with its picture.
	if a.undo != nil && a.undo.x.Image != "" {
		used[a.undo.x.Image] = true
	}
	dir := filepath.Join(filepath.Dir(a.path), "images")
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), smallSuffix)
		if used[name] {
			continue
		}
		os.Remove(filepath.Join(dir, e.Name()))
		delete(a.thumbs, name)
		delete(a.pictures, name)
	}
}

// thumb is a picture small, for its row; nil if it cannot be read. Only so
// many are kept decoded: a thousand pictures of 128 pixels a side would be
// 64 MB of them.
func (a *app) thumb(name string) *ui.Bitmap {
	if b, ok := a.thumbs[name]; ok {
		return b
	}
	if a.thumbs == nil || len(a.thumbs) >= thumbCache {
		a.thumbs = map[string]*ui.Bitmap{}
	}
	var b *ui.Bitmap
	if data, err := os.ReadFile(a.thumbPath(name)); err == nil {
		b, _ = ui.DecodeBitmapScaled(data, thumbSide)
	} else if data, err := os.ReadFile(a.imagePath(name)); err == nil {
		// A picture copied before the small ones were kept: make one now.
		b, _ = ui.DecodeBitmapScaled(data, thumbSide)
		a.makeThumb(name, data)
	}
	a.thumbs[name] = b
	return b
}

// picture is a picture as the card shows it. A picture of the card is up to
// 4 MB decoded: only the one the card shows is kept.
func (a *app) picture(name string) *ui.Bitmap {
	if b, ok := a.pictures[name]; ok {
		return b
	}
	a.pictures = map[string]*ui.Bitmap{}
	var b *ui.Bitmap
	if data, err := os.ReadFile(a.imagePath(name)); err == nil {
		b, _ = ui.DecodeBitmapScaled(data, 1024)
	}
	a.pictures[name] = b
	return b
}

// shrinkImage draws src with its longer side maxSide pixels, each pixel of the
// result the average of the ones it covers.
func shrinkImage(src image.Image, maxSide int) *image.NRGBA {
	b := src.Bounds()
	w, h := maxSide, maxSide
	if b.Dx() > b.Dy() {
		h = max(b.Dy()*maxSide/b.Dx(), 1)
	} else {
		w = max(b.Dx()*maxSide/b.Dy(), 1)
	}
	at := pixelsOf(src)
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := b.Min.Y+y*b.Dy()/h, max(b.Min.Y+(y+1)*b.Dy()/h, b.Min.Y+y*b.Dy()/h+1)
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, max(b.Min.X+(x+1)*b.Dx()/w, b.Min.X+x*b.Dx()/w+1)
			var sum [4]uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					r, g, bl, al := at(sx, sy)
					sum[0] += uint64(r)
					sum[1] += uint64(g)
					sum[2] += uint64(bl)
					sum[3] += uint64(al)
				}
			}
			n := uint64(y1-y0) * uint64(x1-x0)
			// The colors are premultiplied by alpha: their mean over the mean
			// alpha is the straight color the PNG keeps.
			p := dst.Pix[dst.PixOffset(x, y):][:4:4]
			p[3] = uint8(sum[3] / n / 0x101)
			if p[3] == 0 {
				continue
			}
			full := uint64(p[3]) * 0x101
			for i := range 3 {
				p[i] = uint8(min(sum[i]/n*0xffff/full, 0xffff) / 0x101)
			}
		}
	}
	return dst
}

// pixelsOf reads the colors of src's pixels, alpha premultiplied, as 16-bit
// values: through their bytes where the image is one of the standard library's
// own, which is what keeps a screenshot of millions of them quick to shrink.
func pixelsOf(src image.Image) func(x, y int) (r, g, b, a uint32) {
	switch s := src.(type) {
	case *image.NRGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			p := s.Pix[s.PixOffset(x, y):][:4:4]
			a := uint32(p[3])
			return uint32(p[0]) * a / 0xff * 0x101, uint32(p[1]) * a / 0xff * 0x101, uint32(p[2]) * a / 0xff * 0x101, a * 0x101
		}
	case *image.RGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			p := s.Pix[s.PixOffset(x, y):][:4:4]
			return uint32(p[0]) * 0x101, uint32(p[1]) * 0x101, uint32(p[2]) * 0x101, uint32(p[3]) * 0x101
		}
	}
	return func(x, y int) (r, g, b, a uint32) { return src.At(x, y).RGBA() }
}
