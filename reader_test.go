package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// ⌘L reads a copy the row cuts short in the panel whole, and Escape puts it
// away.
func TestCmdLReadsTheWholeCopy(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if tt.HasText("结尾标记XYZ") {
		t.Fatal("the row shows the end of the copy already")
	}
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	if !tt.HasText("结尾标记XYZ") {
		t.Fatalf("⌘L showed no whole copy: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("结尾标记XYZ") {
		t.Fatal("Escape left the reader up")
	}
}

// The reader's search counts the matches in the copy, Enter and ⇧Enter go
// between them round the ends, and Escape clears it before it closes.
func TestTheReaderSearchesTheCopy(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 520)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	tt.Frame()
	tt.Type("行")
	tt.Frame()
	if len(a.read.hits) != 3 || !tt.HasText(locales.ReadMatch("1", "3")) {
		t.Fatalf("行 found %d, the count says %q", len(a.read.hits), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.read.at != 1 {
		t.Errorf("Enter showed match %d, want 1", a.read.at)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if a.read.at != 2 {
		t.Errorf("⇧Enter twice from the second showed %d, want the last, 2", a.read.at)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.reading.ID == "" || a.read.query != "" {
		t.Fatalf("the first Escape: reading %q, query %q; want the search cleared, the copy still read", a.reading.ID, a.read.query)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.reading.ID != "" {
		t.Fatal("the second Escape left the reader up")
	}
}

// A match far down a long log is scrolled to: the list builds the lines in
// view only, and the line of the match is one of them.
func TestTheReaderScrollsToAMatch(t *testing.T) {
	a := testApp(t)
	var b strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&b, "log line %d\n", i)
	}
	b.WriteString("needle-at-the-end")
	a.store.History[0].Body = b.String()
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 520)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	tt.Frame()
	if tt.HasText("needle-at-the-end") {
		t.Fatal("the end of the log is in view before the search")
	}
	tt.Type("needle")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("needle-at-the-end") && !tt.HasText("-at-the-end") {
		t.Fatalf("the search did not scroll to its match: %q", tt.Texts())
	}
}

// The reader copies the copy as its row would: the whole text.
func TestTheReaderCopiesTheWholeText(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.copied != longBody {
		t.Fatalf("the reader copied %q, want the whole %q", a.copied, longBody)
	}
}
