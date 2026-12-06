package main

import (
	"errors"
	"strings"
	"testing"
)

// TestAPictureIsFoundByItsText covers the text read in a picture: a picture
// copied is read, and a search finds it by a word in it; the pictures from
// before are read too, and one that cannot be read is not tried again.
func TestAPictureIsFoundByItsText(t *testing.T) {
	a := filesApp(t)
	var asked int
	a.recognize = func(data []byte) (string, error) {
		asked++
		if len(data) > 100 {
			return "错误：连接超时\nconnection timed out", nil
		}
		return "", errors.New("unreadable")
	}
	// A picture from before, never read, and one that cannot be.
	old, w, h, _ := a.saveImage(picturePNG(t, 40, 30))
	addImageHistory(&a.store, old, w, h, 100)
	bad, w2, h2, _ := a.saveImage(onePixelPNG(t))
	addImageHistory(&a.store, bad, w2, h2, 100)
	a.readPictures()
	if asked != 2 {
		t.Fatalf("the pictures from before were read %d times", asked)
	}
	a.query = "连接超时"
	a.refresh()
	if len(a.rows) != 1 || a.rows[0].Image != old {
		t.Fatalf("a search for the picture's text found %d rows", len(a.rows))
	}
	if s := a.rowShape(0); !s.inPicture || !strings.Contains(s.text, "连接超时") || len(s.marks) != 1 {
		t.Fatalf("the row shows %+v", s)
	}
	a.query = "TIMED out"
	a.refresh()
	if len(a.rows) != 1 {
		t.Fatalf("a search in another case found %d rows", len(a.rows))
	}
	a.readPictures()
	if asked != 2 {
		t.Fatal("a picture already read, or unreadable, was read again")
	}
	if got := loadStore(a.waitStore()); got.History[1].ImageText == "" || !got.History[0].ImageRead {
		t.Fatalf("the text read was not kept: %+v", got.History[:2])
	}

	// A picture copied now is read as it is recorded.
	a.query = ""
	a.takeCopy("", picturePNG(t, 50, 30))
	if asked != 3 || a.store.History[0].ImageText == "" {
		t.Fatalf("a picture copied was read %d times: %q", asked, a.store.History[0].ImageText)
	}
}
