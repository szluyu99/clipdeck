package main

import (
	"bytes"
	"image/png"
	"testing"
)

// TestMenuBarIconHasPixels covers the menu bar's picture: a template image of
// black strokes, which shows as nothing at all if it is drawn empty.
func TestMenuBarIconHasPixels(t *testing.T) {
	b := menuBarIcon(false)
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

// TestTheMenuBarOfABuildOfTheSourceIsColoured covers the other half of telling
// the two apart: the installed app's picture is a template, which macOS tints
// to the menu bar and which is drawn in black, while a build of the source
// draws its own in a colour that stays its own.
func TestTheMenuBarOfABuildOfTheSourceIsColoured(t *testing.T) {
	b := menuBarIcon(true)
	if len(b) == 0 {
		t.Fatal("the menu bar icon of a build of the source is empty")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	coloured := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0x4000 && (r != g || g != bl) {
				coloured++
			}
		}
	}
	if coloured < 30 {
		t.Fatalf("%d coloured pixels in a %v icon: it would look like the installed app's", coloured, bounds)
	}
}
