package main

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/szluyu99/clipdeck/locales"
)

// A space between Chinese and the Latin letters and digits written among it —
// "用 Go 写的 3 个工具" rather than "用Go写的3个工具" — is how much of what is
// written in Chinese is set, and what a text copied from a chat or a document
// written in a hurry lacks. The panel copies a text with them put in.
//
// Only a space is ever added, and only where the two meet with nothing
// between: a text already spaced is left as it is, and punctuation, quotes and
// brackets are not touched, so code and quoted strings come out the same.

// isCJK reports whether r is a letter of Chinese, Japanese or Korean: the
// ideographs, and the kana and the hangul they are written with. Their
// punctuation is not: no space goes after "，".
func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Bopomofo)
}

// latinStart reports whether r, after a CJK letter, begins what is set apart
// from it: a word, a number, a tag or a mention.
func latinStart(r rune) bool { return isAlnum(r) || r == '@' || r == '#' || r == '$' }

// latinEnd reports whether r, before a CJK letter, ends what is set apart:
// a word, a number, or a percentage.
func latinEnd(r rune) bool { return isAlnum(r) || r == '%' }

func isAlnum(r rune) bool {
	return r < utf8.RuneSelf && ('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9')
}

// spaceBetween reports whether a space goes between prev and r.
func spaceBetween(prev, r rune) bool {
	return isCJK(prev) && latinStart(r) || latinEnd(prev) && isCJK(r)
}

// needsSpacing reports whether spaceCJK would change s. A text of ASCII alone
// has no CJK to space from, and is answered without reading it as runes.
func needsSpacing(s string) bool {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return false
	}
	prev := rune(-1)
	for _, r := range s {
		if prev >= 0 && spaceBetween(prev, r) {
			return true
		}
		prev = r
	}
	return false
}

// spaceCJK is s with a space put between each CJK letter and a Latin word or
// number that touches it.
func spaceCJK(s string) string {
	if !needsSpacing(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + len(s)/8)
	prev := rune(-1)
	for _, r := range s {
		if prev >= 0 && spaceBetween(prev, r) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// spaceable reports whether x is a text the spacing is for: something written.
// JSON, a link, a path or a colour is data, whose strings are not the panel's
// to change.
func (a *app) spaceable(x Snippet) bool {
	return x.isText() && a.kindOf(x) == groupText
}

// spacedRow says, for the chosen row, whether spacing changes it: asked each
// frame the row is drawn, it is worked out once for the row and the store's
// version, a long text read rune by rune being too much for every frame.
type spacedRow struct {
	id      string
	version int
	changes bool
}

// spacingChanges reports whether x is a text that spacing would change.
func (a *app) spacingChanges(x Snippet) bool {
	if a.spaced.id == x.ID && a.spaced.version == a.version {
		return a.spaced.changes
	}
	changes := a.spaceable(x) && needsSpacing(x.Body)
	a.spaced = spacedRow{id: x.ID, version: a.version, changes: changes}
	return changes
}

// copiedText is what copying the text x writes: spaced when the settings say
// so, or the other way round when other says to — ⌥⏎ copies as the setting
// does not.
func (a *app) copiedText(x Snippet, other bool) string {
	if a.store.AutoSpace != other && a.spaceable(x) {
		return spaceCJK(x.Body)
	}
	return x.Body
}

// echoWait is how long after the panel's changed copy a copy of the same text
// is still taken for it.
const echoWait = 3 * time.Second

// echoOf is a copy the panel wrote that is not a row's text as it is: heard
// back from the clipboard, it is the row used again, not a new copy.
type echoOf struct {
	text, id string
}

// heardEcho reports whether text is the panel's own changed copy of a row,
// heard back, and takes it for that row copied again.
func (a *app) heardEcho(text string) bool {
	// The next copy heard is the one to compare, whenever it comes: the
	// clipboard is watched by polling, which can hear it later than copyEcho.
	e := a.echo
	a.echo = echoOf{}
	if e.text == "" || text != e.text || time.Since(a.copiedAt) >= echoWait {
		return false
	}
	if bumpHistory(&a.store, func(x Snippet) bool { return x.ID == e.id }, Source{}, time.Now()) {
		a.save()
		a.refresh()
		a.selectID(e.id)
		a.invalidate()
	}
	return true
}

// spaceLabel is what the button that copies the other way says.
func (a *app) spaceLabel() string {
	if a.store.AutoSpace {
		return locales.CopyUnspaced()
	}
	return locales.CopySpaced()
}
