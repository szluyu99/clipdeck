//go:build darwin

package main

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// TestFilesAreWrittenAsTheFinderReadsThem writes files to the real clipboard
// and reads them back as the Finder does, by public.file-url: that type empty
// is what made the Finder say the items might have been deleted. It replaces
// what the clipboard holds, so it runs only when asked for:
//
//	CLIPDECK_PASTEBOARD_TEST=1 go test -run TestFilesAreWrittenAsTheFinderReadsThem .
func TestFilesAreWrittenAsTheFinderReadsThem(t *testing.T) {
	if os.Getenv("CLIPDECK_PASTEBOARD_TEST") == "" {
		t.Skip("writes to the clipboard; set CLIPDECK_PASTEBOARD_TEST=1")
	}
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "报告 (1).pdf"), filepath.Join(dir, "notes.txt")}
	for _, p := range paths {
		if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeFiles(paths); err != nil {
		t.Fatal(err)
	}
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(objc.RegisterName("generalPasteboard"))
	items := board.Send(objc.RegisterName("pasteboardItems"))
	n := objc.Send[int](items, objc.RegisterName("count"))
	if n != len(paths) {
		t.Fatalf("the clipboard holds %d items for %d files", n, len(paths))
	}
	for i := 0; i < n; i++ {
		item := items.Send(objc.RegisterName("objectAtIndex:"), uintptr(i))
		s := item.Send(objc.RegisterName("stringForType:"), objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "public.file-url"))
		if s == 0 {
			t.Fatalf("item %d has no public.file-url", i)
		}
		raw := objc.Send[string](s, objc.RegisterName("UTF8String"))
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "file" {
			t.Fatalf("item %d is %q", i, raw)
		}
		// The temporary folder is under /var, which is /private/var: the URL
		// names the same file either way.
		got, _ := filepath.EvalSymlinks(u.Path)
		want, _ := filepath.EvalSymlinks(paths[i])
		if got != want {
			t.Fatalf("item %d names %q, not %q", i, got, want)
		}
	}
}
