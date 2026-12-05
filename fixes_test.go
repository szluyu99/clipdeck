package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// TestAGBKPageHasItsTitle covers a page written in GBK, as many Chinese sites
// still are: its title read as UTF-8 was garbled, and is read as what the page
// says it is, by its header or by its <meta>. A page in an encoding not read
// has no title rather than a garbled one.
func TestAGBKPageHasItsTitle(t *testing.T) {
	page, err := simplifiedchinese.GBK.NewEncoder().String(`<html><head><meta charset="gbk"><title>新闻中心</title></head></html>`)
	if err != nil {
		t.Fatal(err)
	}
	if got := pageTitle(pageText([]byte(page), "text/html")); got != "新闻中心" {
		t.Fatalf("a GBK page by its <meta> is titled %q", got)
	}
	if got := pageTitle(pageText([]byte(page), "text/html; charset=GB2312")); got != "新闻中心" {
		t.Fatalf("a GBK page by its header is titled %q", got)
	}
	if got := pageTitle(pageText([]byte("<title>新闻</title>"), "text/html; charset=utf-8")); got != "新闻" {
		t.Fatalf("a UTF-8 page is titled %q", got)
	}
	big5 := []byte("<title>\xb7\x73\xbb\x44\xa4\xa4\xa4\xdf</title>") // Big5, not read
	if got := pageTitle(pageText(big5, "text/html")); got != "" {
		t.Fatalf("a page in an encoding not read is titled %q", got)
	}
}

// TestShiftArrowStartsWhereTheChoiceIs covers ⇧↓ after rows were chosen and a
// plain arrow moved away from them: the row it leaves is taken as well as the
// one it comes to, as the first ⇧↓ takes both.
func TestShiftArrowStartsWhereTheChoiceIs(t *testing.T) {
	a := filesApp(t)
	a.store.History = nil
	for _, s := range []string{"e", "d", "c", "b", "a"} {
		a.takeCopy(s, nil)
	}
	a.store.KeepOpen = true
	a.selected = 0
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyDown) // a, b
	tt.Frame()
	tt.Key(0, ui.KeyDown) // to c, which is not chosen
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyDown) // c, d
	tt.Frame()
	var got []string
	for _, id := range a.merge {
		for _, x := range a.rows {
			if x.ID == id {
				got = append(got, x.Body)
			}
		}
	}
	if !slices.Equal(got, []string{"a", "b", "c", "d"}) {
		t.Fatalf("the merge is %q", got)
	}
}

// TestTwoPicturesOfOneSecondAreTwoFiles covers pictures copied as files in the
// same second: their names were the same, and the second was written over
// the first. It is numbered; a picture copied again is its file again.
func TestTwoPicturesOfOneSecondAreTwoFiles(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	a := filesApp(t)
	when := time.Date(2026, 12, 5, 10, 0, 0, 0, time.Local)
	var paths []string
	for _, c := range []color.Color{color.Black, color.White} {
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, c)
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		name, _, _, ok := a.saveImage(b.Bytes())
		if !ok {
			t.Fatal("no picture")
		}
		p, err := a.pictureFile(Snippet{Image: name, Updated: when})
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
		again, _ := a.pictureFile(Snippet{Image: name, Updated: when})
		if again != p {
			t.Fatalf("the picture copied again is %q, not %q", again, p)
		}
	}
	if paths[0] == paths[1] || filepath.Dir(paths[0]) != filepath.Dir(paths[1]) {
		t.Fatalf("the pictures are %q", paths)
	}
	one, _ := os.ReadFile(paths[0])
	two, _ := os.ReadFile(paths[1])
	if bytes.Equal(one, two) {
		t.Fatal("the second picture was written over the first")
	}
}
