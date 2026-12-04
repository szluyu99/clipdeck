package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const longBody = "第一行很长的内容 alpha beta gamma\n第二行 delta epsilon\n第三行 zeta eta theta 结尾标记XYZ"

func testApp(t *testing.T) *app {
	t.Helper()
	now := time.Now()
	a := &app{path: filepath.Join(t.TempDir(), "s.json")}
	a.store = Store{
		History: []Snippet{
			{ID: "h1", Title: "剪贴板历史一", Body: longBody, Updated: now},
			{ID: "h2", Title: "剪贴板历史二", Body: "第二条", Updated: now.Add(-time.Minute)},
			{ID: "h3", Title: "剪贴板历史三", Body: "第三条", Updated: now.Add(-2 * time.Minute)},
		},
		Snippets: []Snippet{{ID: "s1", Title: "Git status", Body: "git status --short", Updated: now.Add(-time.Hour)}},
	}
	a.inlineThumbs = true                         // no frame waits for a picture's small copy
	a.iconOf = func(string) []byte { return nil } // no system to ask for icons
	a.store.SettingsPage = pageGeneral            // where most of the settings' tests look
	a.onMain = func(fn func()) { fn() }           // no loop to be sent to
	a.write = func(text string) error { a.copied = text; return nil }
	// The store is written beside the main thread: the test waits for the file
	// before it looks at it, and its folder is not taken away under a write
	// still on its way.
	t.Cleanup(a.saved)
	a.refresh()
	return a
}

// cardShown reports whether the hover card shows: it alone keeps the line
// breaks of the text, where the row folds it onto one line.
// cardShown reports whether the card is up, by the copy it holds rather than
// by the words drawn: the rows draw two lines of a copy of several lines now,
// so a second line in the panel is no longer the card's alone.
func cardShown(a *app) bool { return a.cardItem.ID != "" }

func hover(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	r, ok := tt.Find(title)
	if !ok {
		t.Fatalf("row %q missing: %q", title, tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(defaultHoverDelay + 50*time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
}

// onePixelPNG is a PNG of a single black pixel, for a test that needs a real
// picture where an icon goes.
func onePixelPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.Black)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
