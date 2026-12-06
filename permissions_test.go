package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestOnlyItsOwnerReadsWhatIsKept covers the files the app writes: the store
// holds every copy the user made, and a clipboard is where passwords and
// private notes go by, so the files are the user's alone.
func TestOnlyItsOwnerReadsWhatIsKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no mode bits to read")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "kept", "snippets.json")

	a := &app{path: path}
	a.inlineThumbs = true // no frame waits for a picture's small copy
	a.store = Store{Snippets: []Snippet{{ID: "s1", Title: "A password", Body: "hunter2"}}}
	a.save()
	a.saved()

	if m := modeOf(t, dbPath(path)); m.Perm() != 0600 {
		t.Errorf("the store is %v, not 0600", m.Perm())
	}
	if m := modeOf(t, filepath.Dir(path)); m.Perm() != 0700 {
		t.Errorf("the store's folder is %v, not 0700", m.Perm())
	}

	// A picture is as private as the text it was taken of.
	name, _, _, ok := a.saveImage(pngOf(t, 4, 4))
	if !ok {
		t.Fatal("the picture was not saved")
	}
	if m := modeOf(t, a.imagePath(name)); m.Perm() != 0600 {
		t.Errorf("a picture is %v, not 0600", m.Perm())
	}
	if m := modeOf(t, filepath.Dir(a.imagePath(name))); m.Perm() != 0700 {
		t.Errorf("the images folder is %v, not 0700", m.Perm())
	}

	// A backup is the same snippets in a file people put anywhere.
	out := filepath.Join(dir, "backup.json")
	b := makeBackup(a.store, time.Now(), func(string) ([]byte, error) { return nil, os.ErrNotExist })
	if err := writeBackup(out, b); err != nil {
		t.Fatal(err)
	}
	if m := modeOf(t, out); m.Perm() != 0600 {
		t.Errorf("a backup is %v, not 0600", m.Perm())
	}
}

// TestAStoreFromBeforeIsClosedToOthers covers the store a copy of the app wrote
// before the files were its owner's: reading it closes it, so that the copies
// already in it are not left for anyone on the machine.
func TestAStoreFromBeforeIsClosedToOthers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no mode bits to read")
	}
	path := filepath.Join(t.TempDir(), "snippets.json")
	if err := os.WriteFile(path, []byte(`{"snippets":[{"ID":"s1","Title":"t","Body":"b"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if m := modeOf(t, path); m.Perm() != 0644 {
		t.Fatalf("the test's own file is %v, not 0644", m.Perm())
	}
	loadStore(path)
	// Read, it is moved into the log, and kept beside it as it was.
	for _, p := range []string{dbPath(path), path + jsonBackupExt} {
		if m := modeOf(t, p); m.Perm() != 0600 {
			t.Errorf("after reading it, %s is %v, not 0600", filepath.Base(p), m.Perm())
		}
	}
	// The folder too: a file name is a thing copied, and the folder of an
	// older build could be listed by anyone on the machine.
	if m := modeOf(t, filepath.Dir(path)); m.Perm() != 0700 {
		t.Errorf("after reading the store, its folder is %v, not 0700", m.Perm())
	}
}

// TestTheThumbnailIsMadeBesideTheCopy covers what a picture costs: the small
// copy is made as it is saved, so that a row decodes 128 pixels a side rather
// than the whole screenshot, and it is written for its owner alone as well.
func TestTheThumbnailIsMadeBesideTheCopy(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "snippets.json")}
	a.inlineThumbs = true
	name, _, _, ok := a.saveImage(pngOf(t, 300, 200))
	if !ok {
		t.Fatal("the picture was not saved")
	}
	if m := modeOf(t, a.thumbPath(name)); m.Perm() != 0600 {
		t.Errorf("the small copy is %v, not 0600", m.Perm())
	}
	// Its longer side is the row's, not the picture's: 300×200 becomes
	// 128×85 and not the whole screenshot.
	b := a.thumb(name)
	if b == nil {
		t.Fatal("the small copy cannot be read")
	}
	if w, h := b.Size(); w != thumbSide || h != 200*thumbSide/300 {
		t.Errorf("the small copy is %d×%d, not %d×%d", w, h, thumbSide, 200*thumbSide/300)
	}
}

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return fi.Mode()
}

// pngOf is a solid picture of w×h pixels, which the app saves as any other.
func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 20, 40, 200, 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
