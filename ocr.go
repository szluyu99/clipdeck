package main

import (
	"log"
	"os"
	"time"
)

// A screenshot is most often of text — an error, a chat, a page — and the
// history found it by nothing but its time. Each picture's text is read once,
// beside the main thread, a picture at a time, and kept with its row, where a
// search finds it as it finds a copied text: the new ones as they are copied,
// the ones from before the app read them, after it starts.

// readPictures reads the text of the pictures in the history that have not
// been read, one after another on a goroutine of its own, unless it is doing
// so already: a picture copied while it works is read after the others.
func (a *app) readPictures() {
	if a.readingPictures {
		return // the one reading goes on to it
	}
	name := a.unreadPicture()
	if name == "" {
		return
	}
	a.readingPictures = true
	path := a.imagePath(name)
	recognize := a.recognize
	if recognize == nil {
		recognize = recognizeText
	}
	work := func() {
		text, err := "", error(nil)
		data, err := os.ReadFile(path)
		if err == nil {
			text, err = recognize(data)
		}
		a.main(func() {
			a.readingPictures = false
			if err != nil {
				// A picture that cannot be read is read no more: the reader
				// would fail on it again at every launch.
				log.Printf("text in %s: %v", name, err)
			}
			a.pictureRead(name, text)
			a.readPictures()
		})
	}
	if a.recognize != nil {
		work() // the tests read at once, where they are
		return
	}
	go func() {
		// The reader is a few hundred milliseconds of the machine's: the
		// pictures are read after one another, with a pause between them,
		// and a launch with hundreds of them is a minute of a core's time.
		time.Sleep(pictureReadPause)
		work()
	}()
}

// pictureReadPause is the pause before each picture is read.
const pictureReadPause = 200 * time.Millisecond

// unreadPicture is the newest picture of the history whose text was not read.
func (a *app) unreadPicture() string {
	for _, x := range a.store.History {
		if x.Image != "" && !x.ImageRead {
			return x.Image
		}
	}
	return ""
}

// pictureRead keeps text as the text of the picture name, on every row that
// shows it, and says the rows changed.
func (a *app) pictureRead(name, text string) {
	changed := false
	for i := range a.store.History {
		x := &a.store.History[i]
		if x.Image == name && !x.ImageRead {
			x.ImageText, x.ImageRead = text, true
			changed = true
		}
	}
	if changed {
		a.save()
		a.refresh()
		a.invalidate()
	}
}
