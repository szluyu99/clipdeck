package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestAThumbNotOnDiskIsMadeAside covers a picture copied before the small
// copies were kept: its row must not decode the whole screenshot in the middle
// of a frame. The frame draws the row without the picture, the small copy is
// made beside it, and the next frame draws it.
func TestAThumbNotOnDiskIsMadeAside(t *testing.T) {
	a := &app{path: t.TempDir() + "/s.json"}
	name, _, _, ok := a.saveImage(pngOf(t, 400, 300)) // inlineThumbs is off
	if !ok {
		t.Fatal("the picture was not saved")
	}
	waitFor(t, "the small copy of the save", func() bool {
		_, err := os.Stat(a.thumbPath(name))
		return err == nil
	})
	// As a picture from before would be: the whole one there, no small copy.
	if err := os.Remove(a.thumbPath(name)); err != nil {
		t.Fatal(err)
	}

	if b := a.thumb(name); b != nil {
		t.Error("the whole picture was decoded in the frame, not set aside")
	}
	// It is made beside the frame, and the frame after it draws the picture.
	waitFor(t, "the small copy", func() bool {
		_, err := os.Stat(a.thumbPath(name))
		return err == nil
	})
	if b := a.thumb(name); b == nil {
		t.Fatal("the small copy is not drawn once it is made")
	}
}

// TestTheThumbsLetGoOfTheOldest covers the cache: it holds so many, and the
// one drawn least recently goes rather than all of them, so that a list
// scrolled past and back is not decoded again from the start.
func TestTheThumbsLetGoOfTheOldest(t *testing.T) {
	a := &app{path: t.TempDir() + "/s.json"}
	a.thumbs = map[string]*ui.Bitmap{}
	names := make([]string, thumbCache+3)
	for i := range names {
		names[i] = string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".png"
		a.thumbKeep(names[i], nil)
	}
	if len(a.thumbs) > thumbCache {
		t.Errorf("the cache holds %d, past the %d it keeps", len(a.thumbs), thumbCache)
	}
	// The three drawn first went; the ones after them are still there.
	for _, gone := range names[:3] {
		if _, ok := a.thumbs[gone]; ok {
			t.Errorf("%q is still held after %d more were drawn", gone, thumbCache)
		}
	}
	if _, ok := a.thumbs[names[3]]; !ok {
		t.Errorf("%q went before the three older than it", names[3])
	}
	if _, ok := a.thumbs[names[len(names)-1]]; !ok {
		t.Errorf("the last one drawn is not held")
	}

	// Drawing one again keeps it past the ones not drawn since, which is what
	// tells an LRU from a plain "the oldest first": names[3] was drawn before
	// names[4] was, and is drawn again, so names[4] goes first.
	a.thumbKeep(names[3], nil)
	for i := 0; i < thumbCache-1; i++ {
		a.thumbKeep(fmt.Sprintf("fresh%d.png", i), nil)
	}
	if _, ok := a.thumbs[names[3]]; !ok {
		t.Error("a picture drawn again went before ones older than it")
	}
	if _, ok := a.thumbs[names[4]]; ok {
		t.Error("a picture not drawn since is still held")
	}
}

// TestTheThumbsAreNotMadeTwice covers a list scrolled over a picture that has
// no small copy yet: the frames that ask for it while it is being made do not
// each start one.
func TestTheThumbsAreNotMadeTwice(t *testing.T) {
	a := &app{path: t.TempDir() + "/s.json"}
	a.inlineThumbs = true
	a.thumbsMaking.names = map[string]bool{"x.png": true}
	// A second ask finds it on its way and starts nothing: the name stays on
	// its way, and no file is made, since the picture was never saved.
	a.makeThumbAside("x.png")
	if len(a.thumbsMaking.names) != 1 {
		t.Errorf("a small copy already on its way was started again")
	}
}

func (a *app) thumbDrawn(name string) bool {
	for _, x := range a.thumbOrder {
		if x == name {
			return true
		}
	}
	return false
}

// waitFor waits for cond, failing the test if it never holds. It is the
// condition that is waited for, not a time: the small copies are made beside
// the frame, and how long a decode takes is the machine's business.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%s never came", what)
}

// TestAPictureThatCannotBeMadeIsNotAskedForAgain covers the row whose picture
// is gone: the frame that finds no small copy asks for one once, and the ones
// after it draw the row without, rather than starting a goroutine each.
func TestAPictureThatCannotBeMadeIsNotAskedForAgain(t *testing.T) {
	a := testApp(t)
	a.thumbs = map[string]*ui.Bitmap{}
	if b := a.thumb("nowhere.png"); b != nil {
		t.Error("a picture that is not there was drawn")
	}
	if !a.thumbsMaking.failed("nowhere.png") {
		t.Fatal("a picture that cannot be made is not remembered as such")
	}
	// Asking again starts nothing: the name is no longer on its way, and is
	// known to be unmakeable.
	if len(a.thumbsMaking.names) != 0 {
		t.Errorf("%d small copies are on their way after one that failed", len(a.thumbsMaking.names))
	}
}
