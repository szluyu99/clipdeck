package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
