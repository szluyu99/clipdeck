package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// richApp is a test app whose clipboard keeps what formatting is written.
func richApp(t *testing.T) (*app, *richText) {
	t.Helper()
	a := testApp(t)
	a.pinned = true
	var got richText
	a.writeRich = func(text string, r richText) error { a.copied, got = text, r; return nil }
	a.write = func(text string) error { a.copied, got = text, richText{}; return nil }
	return a, &got
}

// TestATextKeepsItsFormatting covers a copy from a web page: its HTML and RTF
// are kept with the row, and ⏎ puts them back with the text, ⇧⏎ the text
// alone.
func TestATextKeepsItsFormatting(t *testing.T) {
	a, got := richApp(t)
	rich := richText{HTML: "<b>粗体</b>", RTF: `{\rtf1 \b 粗体}`}
	a.takeRichCopy("粗体", rich)
	x := a.store.History[0]
	if x.Body != "粗体" || x.HTML != rich.HTML || x.RTF != rich.RTF {
		t.Fatalf("the row kept %+v", x)
	}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	a.selected = 0
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.copied != "粗体" || *got != rich {
		t.Fatalf("⏎ copied %q with %+v", a.copied, *got)
	}
	a.copiedAt = a.copiedAt.Add(-time.Second)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if a.copied != "粗体" || !got.empty() {
		t.Fatalf("⇧⏎ copied %q with %+v", a.copied, *got)
	}
	// Plain in the settings, ⏎ is plain and ⇧⏎ keeps the formatting.
	a.store.PlainText = true
	a.copiedAt = a.copiedAt.Add(-time.Second)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !got.empty() {
		t.Fatalf("⏎ with plain text set copied %+v", *got)
	}
	a.copiedAt = a.copiedAt.Add(-time.Second)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if *got != rich {
		t.Fatalf("⇧⏎ with plain text set copied %+v", *got)
	}
}

// TestFormattingIsKeptWithinReason covers what is not kept: markup past the
// limit, and the formatting of a row copied again without any, which keeps
// its own. A text spaced is copied plain, since its formatting is the
// unspaced text's.
func TestFormattingIsKeptWithinReason(t *testing.T) {
	a, got := richApp(t)
	a.takeRichCopy("页面", richText{HTML: strings.Repeat("<p>x</p>", maxRich), RTF: `{\rtf1 页面}`})
	if x := a.store.History[0]; x.HTML != "" || x.RTF == "" {
		t.Fatalf("a page of markup was kept: html %d, rtf %q", len(x.HTML), x.RTF)
	}
	a.takeCopy("页面", nil)
	if x := a.store.History[0]; x.RTF == "" {
		t.Fatal("copied again plain, the row lost its formatting")
	}
	a.takeRichCopy("用Go写的工具", richText{HTML: "<i>用Go写的工具</i>"})
	a.refresh()
	a.selected = 0
	a.copyOther()
	if a.copied != "用 Go 写的工具" || !got.empty() {
		t.Fatalf("spaced, it copied %q with %+v", a.copied, *got)
	}
}
