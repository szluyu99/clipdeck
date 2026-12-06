package main

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A copied text is often one step from what is wanted: a parameter to decode,
// a string to escape for JSON, a timestamp in a log to read as a date. The
// text's Copy As menu has these, the ones that mean something for the text
// at hand: a decode of what is not encoded is not offered.

// textForm is one way a text can be copied: what the menu calls it, and the
// text it copies.
type textForm struct {
	label, text string
}

// maxFormText is the longest text the menu offers forms of: past it, a form
// is megabytes worked out as the menu opens, for a log no one converts.
const maxFormText = 1 << 20

// textForms are the forms of s the menu offers, in its order.
func textForms(s string, now time.Time) []textForm {
	if s == "" || len(s) > maxFormText {
		return nil
	}
	var out []textForm
	add := func(label, text string) {
		if text != "" && text != s {
			out = append(out, textForm{label, text})
		}
	}
	trimmed := strings.TrimSpace(s)
	// A timestamp is read as a date, a date as a timestamp.
	if t, ok := timestampOf(trimmed); ok {
		add(locales.FormDate(), t.Local().Format("2006-01-02 15:04:05"))
	}
	if t, ok := dateOf(trimmed, now.Location()); ok {
		add(locales.FormTimestamp(), strconv.FormatInt(t.Unix(), 10))
	}
	if strings.Contains(s, "%") {
		if d, err := url.QueryUnescape(trimmed); err == nil {
			add(locales.FormURLDecode(), d)
		}
	}
	add(locales.FormURLEncode(), url.QueryEscape(s))
	if d, ok := jsonUnquote(trimmed); ok {
		add(locales.FormJSONUnescape(), d)
	}
	if b, err := json.Marshal(s); err == nil {
		add(locales.FormJSONEscape(), string(b))
	}
	if d, ok := base64Text(trimmed); ok {
		add(locales.FormBase64Decode(), d)
	}
	add(locales.FormBase64Encode(), base64.StdEncoding.EncodeToString([]byte(s)))
	add(locales.FormUpper(), strings.ToUpper(s))
	add(locales.FormLower(), strings.ToLower(s))
	if strings.Contains(s, "\n") {
		add(locales.FormNoBlankLines(), noBlankLines(s))
		add(locales.FormOneLine(), oneSpace(s))
	}
	return out
}

// timestampOf reads s as a Unix time in seconds or milliseconds, of the years
// a log of today has: a ten or thirteen digit number.
func timestampOf(s string) (time.Time, bool) {
	if len(s) != 10 && len(s) != 13 {
		return time.Time{}, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}, false
	}
	if len(s) == 13 {
		return time.UnixMilli(n), true
	}
	return time.Unix(n, 0), true
}

// dateLayouts are the ways a date is written that are read back as one.
var dateLayouts = []string{
	time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02",
	"2006/01/02 15:04:05", "2006/01/02", time.RFC1123Z, time.RFC1123,
}

// dateOf reads s as a date, in loc when it says no zone.
func dateOf(s string, loc *time.Location) (time.Time, bool) {
	if len(s) < 8 || len(s) > 40 {
		return time.Time{}, false
	}
	for _, l := range dateLayouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// jsonUnquote is s as the string it is, when s is a JSON string in quotes.
func jsonUnquote(s string) (string, bool) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", false
	}
	var out string
	if json.Unmarshal([]byte(s), &out) != nil {
		return "", false
	}
	return out, true
}

// base64Text is what s says, when s is Base64 of a text: a word that happens
// to be Base64 decodes to bytes that are not one, and is not offered.
func base64Text(s string) (string, bool) {
	if len(s) < 8 || strings.ContainsAny(s, " \t\r\n") {
		return "", false
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
		b, err := enc.DecodeString(s)
		if err == nil && len(b) > 0 && utf8.Valid(b) && printable(string(b)) {
			return string(b), true
		}
	}
	return "", false
}

// printable reports whether s is text a person wrote: no control characters
// but the line breaks and tabs a text has.
func printable(s string) bool {
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\r' && r != '\t' || r == 0x7f || r == utf8.RuneError {
			return false
		}
	}
	return true
}

// noBlankLines is s without its empty lines.
func noBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	kept := lines[:0]
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}

// textFormsMenu fills the Copy As menu of the text row id.
func (a *app) textFormsMenu(id string) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		var body string
		for _, r := range a.rows {
			if r.ID == id {
				body = r.Body
			}
		}
		for _, f := range textForms(body, time.Now()) {
			if m.Item(f.label).ID(f.label).Subtitle(cutLabel(oneSpace(f.text))).Chosen() {
				text := f.text
				a.later(func() { a.selectID(id); a.copyText(text) })
			}
		}
	}
}
