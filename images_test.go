package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// picturePNG is a picture of w by h pixels, for the tests.
func picturePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: uint8(x * 8), G: uint8(y * 8), B: 0x40, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestSmallCopyIsKeptAndPruned covers the files of a picture: saved under the
// name of its content, with a small copy beside it, which the pruning of the
// history keeps while the picture is in use and drops with it.
func TestSmallCopyIsKeptAndPruned(t *testing.T) {
	a := testApp(t)
	data := picturePNG(t, 64, 32)
	name, w, h, ok := a.saveImage(data)
	if !ok || w != 64 || h != 32 {
		t.Fatalf("saveImage = %q, %d, %d, %v", name, w, h, ok)
	}
	if _, err := os.Stat(a.imagePath(name)); err != nil {
		t.Fatalf("the picture is not on disk: %v", err)
	}
	// The small copy is made beside the copy, off the frame that took it: the
	// test makes it the way that goroutine does.
	a.makeThumb(name, data)
	small, err := os.ReadFile(a.thumbPath(name))
	if err != nil {
		t.Fatalf("no small copy: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(small))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 128 || b.Dy() != 64 {
		t.Errorf("the small copy is %v, want 128 by 64", b)
	}
	if left, _ := filepath.Glob(a.thumbPath(name) + "*.tmp"); len(left) > 0 {
		t.Errorf("the temporary file of the small copy stayed: %v", left)
	}

	// A history that uses the picture keeps both files through a prune.
	a.store.History = []Snippet{{ID: "h1", Image: name}}
	a.pruneImages()
	if _, err := os.Stat(a.imagePath(name)); err != nil {
		t.Errorf("pruning dropped a picture in use: %v", err)
	}
	if _, err := os.Stat(a.thumbPath(name)); err != nil {
		t.Errorf("pruning dropped the small copy of a picture in use: %v", err)
	}

	// One that uses nothing drops them both.
	a.store.History = nil
	a.pruneImages()
	if _, err := os.Stat(a.imagePath(name)); !os.IsNotExist(err) {
		t.Error("the picture stayed after the history let go of it")
	}
	if _, err := os.Stat(a.thumbPath(name)); !os.IsNotExist(err) {
		t.Error("the small copy stayed after the history let go of it")
	}
}

// TestPicturesTooBigAreNotKept covers the limit that keeps a stray screenshot
// out of the history.
func TestPicturesTooBigAreNotKept(t *testing.T) {
	a := testApp(t)
	if _, _, _, ok := a.saveImage(make([]byte, maxImageBytes+1)); ok {
		t.Error("a picture past the limit was kept")
	}
	if _, _, _, ok := a.saveImage([]byte("not a png")); ok {
		t.Error("something that is not a picture was kept")
	}
}
