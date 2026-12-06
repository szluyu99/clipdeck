package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// TestAHistoryTextIsChangedBeforeItIsCopied covers ⌘E in the history: the
// panel opens the chosen text to change, ⌘⏎ copies what it became, and the
// row stays the copy as it was made.
func TestAHistoryTextIsChangedBeforeItIsCopied(t *testing.T) {
	a := testApp(t)
	a.pinned = true // the panel stays, to be looked at after the copy
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(0, ui.KeyDown) // 第二条
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	if a.editing.ID != "h2" || !a.editCopy || a.editBody != "第二条" {
		t.Fatalf("⌘E opened %q, changing a copy %v, on %q", a.editing.ID, a.editCopy, a.editBody)
	}
	if !tt.HasText(locales.EditCopyHeading()) || !tt.HasText(locales.EditCopyCopy()) {
		t.Fatalf("the panel does not say it changes a copy: %q", tt.Texts())
	}
	a.editBody = "第二条，改过"
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.editing.ID != "" || a.copied != "第二条，改过" {
		t.Fatalf("⌘⏎ copied %q, the editor on %q", a.copied, a.editing.ID)
	}
	if a.store.History[1].Body != "第二条" {
		t.Errorf("the row was changed: %q", a.store.History[1].Body)
	}

	// Escape goes back with nothing copied.
	a.copied = ""
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	a.editBody = "not copied"
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.editing.ID != "" || a.copied != "" {
		t.Fatalf("Escape copied %q, the editor on %q", a.copied, a.editing.ID)
	}

	// With paste after copy, ⌘⏎ pastes and ⇧⌘⏎ only copies.
	pasted := 0
	a.pasteTo = func() error { pasted++; return nil }
	a.store.PasteAfterCopy = true
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyEnter)
	tt.Frame()
	if pasted != 0 || a.copied == "" {
		t.Fatalf("⇧⌘⏎ pasted %d times, copied %q", pasted, a.copied)
	}
	a.show()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if pasted != 1 {
		t.Fatalf("⌘⏎ pasted %d times", pasted)
	}
}

// TestOnlyTextsAreChangedBeforeCopying covers the rows ⌘E leaves alone in the
// history: a picture, files and a path are what they are.
func TestOnlyTextsAreChangedBeforeCopying(t *testing.T) {
	a := filesApp(t)
	name, w, h, ok := a.saveImage(onePixelPNG(t))
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	a.takeCopy("/usr/local/bin", nil)
	a.refresh()
	said := labels{}
	for i, x := range a.rows[:2] {
		a.selected = i
		a.openEditCopy()
		if a.editing.ID != "" {
			t.Fatalf("%q was opened to change", x.Body+x.Image)
		}
		if slices.Contains(actKinds(a.rowActs(i, x, &said, &ui.Theme{})), actEditCopy) {
			t.Fatalf("%q offers to be changed", x.Body+x.Image)
		}
	}
}

// TestAPictureIsCopiedAsOtherFormats covers the picture's "copy as" menu: a
// Markdown image of a file that stays, a data URL of the picture itself, and a
// JPEG file no larger than it should be.
func TestAPictureIsCopiedAsOtherFormats(t *testing.T) {
	a := filesApp(t)
	a.pinned = true
	pic := picturePNG(t, 2400, 1200)
	name, w, h, ok := a.saveImage(pic)
	if !ok {
		t.Fatal("no picture")
	}
	addImageHistory(&a.store, name, w, h, 100)
	a.refresh()
	var files []string
	a.writeFiles = func(p []string) error { files = p; return nil }
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	choose := func(item string) {
		t.Helper()
		if err := tt.Click(locales.CopyAsMenu()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatalf("%v: the menu has %q", err, tt.Menu())
		}
		tt.Frame()
		tt.Frame()
	}

	choose(locales.CopyAsMarkdown())
	if !strings.HasPrefix(a.copied, "![") || !strings.HasSuffix(a.copied, ".png>)") {
		t.Fatalf("Markdown copied %q", a.copied)
	}
	p := a.copied[strings.Index(a.copied, "(<")+2 : len(a.copied)-2]
	if have, err := os.ReadFile(p); err != nil || !bytes.Equal(have, pic) {
		t.Fatalf("the Markdown links to %q: %v", p, err)
	}

	choose(locales.CopyAsDataURL())
	data, found := strings.CutPrefix(a.copied, "data:image/png;base64,")
	if got, err := base64.StdEncoding.DecodeString(data); !found || err != nil || !bytes.Equal(got, pic) {
		t.Fatalf("the data URL is not the picture: %.40q", a.copied)
	}

	choose(locales.CopyAsJPEG())
	if len(files) != 1 || filepath.Ext(files[0]) != ".jpg" {
		t.Fatalf("the JPEG copied %q", files)
	}
	f, err := os.Open(files[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil || cfg.Width != jpegEdge || cfg.Height != jpegEdge/2 {
		t.Fatalf("the JPEG is %dx%d: %v", cfg.Width, cfg.Height, err)
	}
	if !allExported(files) {
		t.Error("the JPEG copied would be recorded as a copy of files")
	}
}

// TestASmallPictureIsNotEnlarged covers compressPicture on a picture smaller
// than the edge: it keeps its size, and its clear pixels are white.
func TestASmallPictureIsNotEnlarged(t *testing.T) {
	out, err := compressPicture(onePixelPNG(t))
	if err != nil {
		t.Fatal(err)
	}
	img, _, err := image.Decode(bytes.NewReader(out))
	if err != nil || img.Bounds().Dx() != 1 {
		t.Fatalf("a pixel came out %v: %v", img.Bounds(), err)
	}
}
