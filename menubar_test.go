package main

import (
	"bytes"
	"image/png"
	"testing"
)

// TestMenuBarIconHasPixels covers the menu bar's picture: a template image of
// black strokes, which shows as nothing at all if it is drawn empty.
func TestMenuBarIconHasPixels(t *testing.T) {
	b := menuBarIcon()
	if len(b) == 0 {
		t.Fatal("the menu bar icon is empty")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	dark := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0x4000 && r+g+bl < 0x18000 {
				dark++
			}
		}
	}
	if dark < 30 {
		t.Fatalf("%d dark pixels in a %v icon: it would show as nothing", dark, bounds)
	}
}
