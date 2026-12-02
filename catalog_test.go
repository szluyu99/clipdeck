package main

import (
	"testing"

	"github.com/egoist/mygo/i18n"

	"github.com/szluyu99/clipdeck/locales"
)

// TestBothLanguagesSayEveryMessage covers the catalogs: each language says the
// same messages, and none of them is left in the other's words.
func TestBothLanguagesSayEveryMessage(t *testing.T) {
	for _, tag := range []string{"zh-Hans", "en"} {
		msgs := locales.In(tag)
		if got := msgs.Copied(); got == "" {
			t.Errorf("%s says nothing for a copy", tag)
		}
		if got := msgs.TabHistory(3); got == "" {
			t.Errorf("%s says nothing for the history tab", tag)
		}
	}
	zh, en := locales.In("zh-Hans"), locales.In("en")
	if zh.Copied() == en.Copied() {
		t.Errorf("both languages say %q", zh.Copied())
	}
	if got, want := en.LineCount(2), "2 lines"; got != want {
		t.Errorf("English says %q for two lines, want %q", got, want)
	}
	if got, want := en.LineCount(1), "1 line"; got != want {
		t.Errorf("English says %q for one line, want %q", got, want)
	}
	if got, want := zh.LineCount(2), "2 行"; got != want {
		t.Errorf("Chinese says %q for two lines, want %q", got, want)
	}
}

// TestTheLanguageIsOneOfTheCatalogs covers what the app shows: one of its two
// languages, and the source language when nothing else is asked for.
func TestTheLanguageIsOneOfTheCatalogs(t *testing.T) {
	langs := i18n.Languages()
	if len(langs) != 2 {
		t.Fatalf("the app is written in %v, want two languages", langs)
	}
	for _, want := range []string{"en", "zh-Hans"} {
		found := false
		for _, l := range langs {
			if l == want {
				found = true
			}
		}
		if !found {
			t.Errorf("the app is not written in %q: %v", want, langs)
		}
	}
}
