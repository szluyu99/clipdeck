package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestACopyIsALinkWhenItIsOnlyALink covers what counts as a link: a web address
// and nothing else. A sentence that holds one, an address with no host, and a
// scheme that is not the web's are not opened.
func TestACopyIsALinkWhenItIsOnlyALink(t *testing.T) {
	for body, want := range map[string]bool{
		"https://ku.baidu-int.com/knowledge/HFVrC7hq1Q/Jk_2Ea1IJe": true,
		"  http://example.com/a?b=c#d\n":                           true, // copied with its newline
		"see https://example.com":                                  false,
		"https://":                                                 false,
		"file:///etc/passwd":                                       false,
		"javascript:alert(1)":                                      false,
		"example.com":                                              false,
		"https://a.com\nhttps://b.com":                             false,
		"":                                                         false,
	} {
		if got := linkOf(Snippet{Body: body}) != ""; got != want {
			t.Errorf("%q is a link: %v, want %v", body, got, want)
		}
	}
	if linkOf(Snippet{Body: "https://example.com", Image: "p.png"}) != "" {
		t.Error("a picture is a link")
	}
}

// TestCmdOOpensTheChosenLink covers the shortcut: the chosen copy opens when it
// is a link, the panel goes away behind it, and a copy that is not a link opens
// nothing.
func TestCmdOOpensTheChosenLink(t *testing.T) {
	a := testApp(t)
	var opened []string
	a.openURL = func(u string) error { opened = append(opened, u); return nil }
	a.store.History = append([]Snippet{{ID: "l", Body: "https://example.com/page", Updated: time.Now().Add(time.Minute)}}, a.store.History...)
	a.refresh()
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if a.rows[a.selected].ID != "l" {
		t.Fatalf("the link is not chosen: %q", a.rows[a.selected].ID)
	}
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	if len(opened) != 1 || opened[0] != "https://example.com/page" {
		t.Errorf("⌘O opened %v", opened)
	}
	// The row says it can be opened, for a reader and for the pointer.
	if _, ok := tt.Access(a.said(nil).openLink); !ok {
		t.Error("the chosen link has no open action")
	}

	// A copy that is not a link: ⌘O does nothing, and there is no action.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	if len(opened) != 1 {
		t.Errorf("⌘O on a copy that is not a link opened %v", opened)
	}
	if _, ok := tt.Access(a.said(nil).openLink); ok {
		t.Error("a copy that is not a link has an open action")
	}
}
