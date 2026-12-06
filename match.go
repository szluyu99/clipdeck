package main

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// A search over long copies finds words far from where a row starts: a
// document matched on its fiftieth line still showed its first two, and nothing
// said why it was there. While there is a query, a row shows where it matched,
// and the words that matched are marked.

// matchLead is how many characters of a line a row keeps before the word it
// matched, so that the word is read in what it was written in.
const matchLead = 12

// matchFar is how far into a line a match may be before the row starts nearer
// it: a row has room for some thirty characters of Chinese, and a match past
// that is cut from what it shows.
const matchFar = 24

// shapeFor is what a row draws of x while the list is searched for q, which is
// lower case and folded onto single spaces as matching has it: the row's own
// lines when they hold the match, the line that does when they do not, and the
// places of the match in what is drawn.
func shapeFor(x Snippet, q string, title bool, n int) rowShape {
	var shape rowShape
	if title {
		// A snippet's second line is its text on one line.
		shape = rowShape{text: rowLine(x.Body), lines: 1, total: 1}
		if x.IsMultiline() {
			shape.total = strings.Count(trimCopy(x.Body), "\n") + 1
		}
	} else {
		shape = shapeOf(x, n)
	}
	if len(x.Files) > 0 {
		// The row draws the files' name and their folder, two lines, which it
		// draws whole; several files are listed in full by the card.
		total := 2
		if len(x.Files) > 1 {
			total = len(x.Files) + 1
		}
		return rowShape{text: filesName(x), lines: 2, total: total}
	}
	if x.Image != "" && q != "" && !containsFold(oneSpace(imageLabel(x)), q) {
		// Found by the text in it, a picture shows the line it was found by.
		if line, _, ok := matchedLine(x.ImageText, q); ok {
			text := window(line, q)
			return rowShape{text: text, lines: 1, total: 1, marks: marks(text, q), inPicture: true}
		}
	}
	if q == "" || x.Image != "" {
		return shape
	}
	if !containsFold(oneSpace(shape.text), q) {
		if line, next, ok := matchedLine(x.Body, q); ok {
			// One ellipsis says the row starts past where the copy does, the
			// lines above the match or the start of its own.
			shape.text = window(line, q)
			if !strings.HasPrefix(shape.text, "…") {
				shape.text = "…" + strings.TrimLeft(shape.text, " \t")
			}
			if shape.lines > 1 && next != "" {
				shape.text += "\n" + next
				shape.lines = 2
			} else {
				shape.lines = 1
			}
		}
	} else if shape.lines == 1 {
		shape.text = window(shape.text, q)
	}
	shape.marks = marks(shape.text, q)
	return shape
}

// matchedLine is the first line of body that holds q, and the line after it.
func matchedLine(body, q string) (line, next string, ok bool) {
	rest := trimCopy(body)
	for rest != "" {
		l, after, _ := strings.Cut(rest, "\n")
		if containsFold(oneSpace(l), q) {
			n, _, _ := strings.Cut(after, "\n")
			return l, n, true
		}
		rest = after
	}
	return "", "", false
}

// window starts a line nearer its match, when the match is too far in to be
// drawn: a few characters before it, after an ellipsis that says the line goes
// on to the left.
func window(line, q string) string {
	i := indexFold(line, q)
	if i < 0 {
		return line
	}
	at := utf8.RuneCountInString(line[:i])
	if at < matchFar {
		return line
	}
	r := []rune(line)
	return "…" + string(r[at-matchLead:])
}

// marks are the places of q in s, in bytes, for the spans that mark them.
func marks(s, q string) [][2]int {
	if q == "" {
		return nil
	}
	low := strings.ToLower(s)
	// A letter whose lower case is longer or shorter would move every place
	// after it: such a text is drawn unmarked rather than marked wrong.
	if len(low) != len(s) {
		return nil
	}
	var out [][2]int
	for from := 0; from < len(low); {
		i := strings.Index(low[from:], q)
		if i < 0 {
			break
		}
		out = append(out, [2]int{from + i, from + i + len(q)})
		from += i + len(q)
	}
	return out
}

// indexFold is the place of q, lower case, in s, ignoring case.
func indexFold(s, q string) int {
	if i := strings.Index(s, q); i >= 0 {
		return i
	}
	low := strings.ToLower(s)
	if len(low) != len(s) {
		return -1
	}
	return strings.Index(low, q)
}

// markedText draws a row's text with its marks as highlighted spans, or as a
// plain text when nothing is marked, which is the cheaper of the two.
func markedText(c *ui.Context, shape rowShape, color ui.Color, mark ui.Color) ui.Element {
	if len(shape.marks) == 0 {
		e := ui.Text(c, shape.text)
		if color != (ui.Color{}) {
			e = e.TextColor(color)
		}
		return e.MaxLines(shape.lines)
	}
	spans := make([]ui.Span, 0, 2*len(shape.marks)+1)
	at := 0
	for _, m := range shape.marks {
		if m[0] > at {
			spans = append(spans, ui.Span{Text: shape.text[at:m[0]]})
		}
		spans = append(spans, ui.Span{Text: shape.text[m[0]:m[1]], Background: mark, Radius: 3})
		at = m[1]
	}
	if at < len(shape.text) {
		spans = append(spans, ui.Span{Text: shape.text[at:]})
	}
	e := ui.RichText(c, spans...)
	if color != (ui.Color{}) {
		e = e.TextColor(color)
	}
	return e.MaxLines(shape.lines)
}
