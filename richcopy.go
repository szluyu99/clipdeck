package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// A copy from a web page or a document is more than its text: the clipboard
// has its HTML and its RTF as well, which a document it is pasted into keeps
// the fonts, the links and the lists of. The history kept the text alone,
// which pasted a table as lines and a link as its words. It keeps both now,
// for a text, and copies them back with it; ⇧⏎, or a setting, copies the
// text plain.

// htmlFormat is HTML's, as mygo names it; rtfFormat is RTF's, which macOS
// gives the type public.rtf.
const (
	htmlFormat = transfer.HTML
	rtfFormat  = transfer.Format("text/rtf")
)

// maxRich is the most of each format a row keeps. A page copied whole is
// megabytes of markup for a few lines of text, kept in memory with every row:
// past this the text is kept plain, which is what it pastes as anywhere.
const maxRich = 64 << 10

// richText is the formatting of a copied text.
type richText struct{ HTML, RTF string }

func (r richText) empty() bool { return r.HTML == "" && r.RTF == "" }

// kept is r with the formats too large to keep left out.
func (r richText) kept() richText {
	if len(r.HTML) > maxRich {
		r.HTML = ""
	}
	if len(r.RTF) > maxRich {
		r.RTF = ""
	}
	return r
}

// rich reports whether the row x was copied with formatting.
func (x Snippet) rich() bool { return x.HTML != "" || x.RTF != "" }

// readRich reads the formatting of the text on the clipboard, if it has any.
func readRich() richText {
	var r richText
	if b, err := mygo.Clipboard.ReadFormat(htmlFormat); err == nil {
		r.HTML = string(b)
	}
	if b, err := mygo.Clipboard.ReadFormat(rtfFormat); err == nil {
		r.RTF = string(b)
	}
	return r
}

// keepsFormat reports whether copying x puts its formatting back: the
// settings say, and plain says the other way.
func (a *app) keepsFormat(x Snippet, plain bool) bool {
	return x.rich() && a.store.PlainText == plain
}

// richWriter is what puts formatted text on the clipboard: the tests', or the
// system's, one item offering the text, its HTML and its RTF, for the app it
// is pasted into to take the one it reads.
func (a *app) richWriter() func(string, richText) error {
	if a.writeRich != nil {
		return a.writeRich
	}
	return func(text string, r richText) error {
		reps := []transfer.Representation{transfer.Bytes(transfer.Text, []byte(text))}
		if r.HTML != "" {
			reps = append(reps, transfer.Bytes(htmlFormat, []byte(r.HTML)))
		}
		if r.RTF != "" {
			reps = append(reps, transfer.Bytes(rtfFormat, []byte(r.RTF)))
		}
		return mygo.Clipboard.Write(transfer.New(transfer.NewItem(reps...)))
	}
}
