package main

import (
	"bytes"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"encoding/json"
	"fmt"
	"github.com/szluyu99/clipdeck/locales"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The kinds a copied text can be beside a text: a colour, a link, JSON or the
// path of a file that is there. Each is drawn as what it is — a swatch, a
// page's title, a file's icon — and has buttons of its own. The kind is the
// whole copy's: a sentence with a colour in it is a sentence.
const (
	groupColor = "color"
	groupLink  = "link"
	groupJSON  = "json"
	groupPath  = "path"
)

// textKind is the kind of a copied text, by its text alone: the path's is
// asked of the disk, once, when the copy is first seen, and kept with it.
func textKind(body string) string {
	s := strings.TrimSpace(body)
	if s == "" || len(s) > maxKindText {
		return groupText
	}
	if _, ok := parseColor(s); ok {
		return groupColor
	}
	if linkOf(Snippet{Body: s}) != "" {
		return groupLink
	}
	if (s[0] == '{' || s[0] == '[') && json.Valid([]byte(s)) {
		return groupJSON
	}
	if pathOf(s) != "" {
		return groupPath
	}
	return groupText
}

// maxKindText is the longest text a kind is looked for in: two megabytes of
// JSON is worth formatting, and past it a text is a text.
const maxKindText = 2 << 20

// kindMemo is a copy's kind, and the text it was worked out from.
type kindMemo struct {
	body, kind string
}

// kindOf is the kind of x — a picture, files, or one of the kinds of text —
// worked out once for each copy and kept by its ID. A snippet edited since is
// worked out again.
func (a *app) kindOf(x Snippet) string {
	switch {
	case x.Image != "":
		return groupImage
	case len(x.Files) > 0:
		return groupFiles
	}
	if x.ID == "" {
		return textKind(x.Body)
	}
	if m, ok := a.kinds[x.ID]; ok && m.body == x.Body {
		return m.kind
	}
	if a.kinds == nil {
		a.kinds = map[string]kindMemo{}
	}
	k := textKind(x.Body)
	a.kinds[x.ID] = kindMemo{x.Body, k}
	return k
}

// pruneKinds lets go the kinds of copies the user no longer has, which keep
// their whole texts: the IDs of copies are never used again, so a kept kind
// of one deleted or trimmed away is a text held for nothing. It runs once the
// memo has outgrown the store by a margin, not on every refresh.
func (a *app) pruneKinds() {
	have := len(a.store.History) + len(a.store.Snippets)
	if len(a.kinds) <= have+kindsSlack {
		return
	}
	keep := make(map[string]kindMemo, have)
	for _, xs := range [][]Snippet{a.store.History, a.store.Snippets} {
		for _, x := range xs {
			if m, ok := a.kinds[x.ID]; ok {
				keep[x.ID] = m
			}
		}
	}
	a.kinds = keep
}

// kindsSlack is how many kinds of copies gone the memo keeps before it is
// pruned.
const kindsSlack = 200

// pathOf is the absolute path a text is, with ~ for the home folder, when the
// whole of it is one and something is there: "/api/v1/users" is a path to
// nothing on this Mac, and is a text.
func pathOf(s string) string {
	if strings.ContainsAny(s, "\n\r\t") || len(s) > 1024 || strings.Contains(s, "://") {
		return ""
	}
	p := expandPath(s)
	if !filepath.IsAbs(p) || p == "/" {
		return ""
	}
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// maxColorText is the longest a colour is written: hsla() with a little room.
const maxColorText = 64

// rgba is a colour, its channels 0 to 255 and its alpha 0 to 1.
type rgba struct {
	r, g, b uint8
	a       float64
}

// parseColor reads a colour as CSS writes one: #rgb, #rgba, #rrggbb,
// #rrggbbaa, rgb() and rgba(), hsl() and hsla().
func parseColor(s string) (rgba, bool) {
	s = strings.TrimSpace(s)
	// No colour is longer: a long text is not lowered and split to find out.
	if len(s) > maxColorText {
		return rgba{}, false
	}
	s = strings.ToLower(s)
	if hex, ok := strings.CutPrefix(s, "#"); ok {
		return parseHex(hex)
	}
	name, args, ok := cssFunc(s)
	if !ok || len(args) < 3 || len(args) > 4 {
		return rgba{}, false
	}
	alpha := 1.0
	if len(args) == 4 {
		v, ok := cssNumber(args[3], 1)
		if !ok || v < 0 || v > 1 {
			return rgba{}, false
		}
		alpha = v
	}
	switch name {
	case "rgb", "rgba":
		var ch [3]uint8
		for i := range ch {
			v, ok := cssNumber(args[i], 255)
			if !ok || v < 0 || v > 255 {
				return rgba{}, false
			}
			ch[i] = uint8(math.Round(v))
		}
		return rgba{ch[0], ch[1], ch[2], alpha}, true
	case "hsl", "hsla":
		h, ok1 := strconv.ParseFloat(strings.TrimSuffix(args[0], "deg"), 64)
		sat, ok2 := cssNumber(args[1], 1)
		lum, ok3 := cssNumber(args[2], 1)
		if ok1 != nil || !ok2 || !ok3 || !strings.HasSuffix(args[1], "%") || !strings.HasSuffix(args[2], "%") ||
			sat < 0 || sat > 1 || lum < 0 || lum > 1 {
			return rgba{}, false
		}
		r, g, b := hslToRGB(h, sat, lum)
		return rgba{r, g, b, alpha}, true
	}
	return rgba{}, false
}

func parseHex(h string) (rgba, bool) {
	// "#1234" is an issue more often than a colour: a short hex of digits
	// alone is a colour only when it is one grey written short, as #000 or
	// #999 are.
	if (len(h) == 3 || len(h) == 4) && strings.Trim(h, "0123456789") == "" && strings.Count(h, h[:1]) != len(h) {
		return rgba{}, false
	}
	switch len(h) {
	case 3, 4:
		h2 := make([]byte, 0, 8)
		for i := 0; i < len(h); i++ {
			h2 = append(h2, h[i], h[i])
		}
		h = string(h2)
	case 6, 8:
	default:
		return rgba{}, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return rgba{}, false
	}
	if len(h) == 6 {
		return rgba{uint8(v >> 16), uint8(v >> 8), uint8(v), 1}, true
	}
	return rgba{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), float64(uint8(v)) / 255}, true
}

// cssFunc splits "rgb(1, 2, 3)" or "rgb(1 2 3 / .5)" into its name and its
// arguments.
func cssFunc(s string) (string, []string, bool) {
	open := strings.IndexByte(s, '(')
	if open <= 0 || !strings.HasSuffix(s, ")") {
		return "", nil, false
	}
	name, inner := s[:open], s[open+1:len(s)-1]
	inner = strings.ReplaceAll(inner, "/", " ")
	inner = strings.ReplaceAll(inner, ",", " ")
	return name, strings.Fields(inner), true
}

// cssNumber reads a number, or a percentage of max.
func cssNumber(s string, max float64) (float64, bool) {
	pct := strings.HasSuffix(s, "%")
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if err != nil {
		return 0, false
	}
	if pct {
		v = v / 100 * max
	}
	return v, true
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return v, v, v
	}
	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	p := 2*l - q
	ch := func(t float64) uint8 {
		t = math.Mod(t+1, 1)
		var v float64
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < 1.0/2:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		default:
			v = p
		}
		return uint8(math.Round(v * 255))
	}
	return ch(h + 1.0/3), ch(h), ch(h - 1.0/3)
}

// hex writes c as #rrggbb, with its alpha when it has one.
func (c rgba) hex() string {
	if c.a < 1 {
		return fmt.Sprintf("#%02x%02x%02x%02x", c.r, c.g, c.b, uint8(math.Round(c.a*255)))
	}
	return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
}

// rgb writes c as rgb() or rgba().
func (c rgba) rgb() string {
	if c.a < 1 {
		return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.r, c.g, c.b, trimFloat(c.a))
	}
	return fmt.Sprintf("rgb(%d, %d, %d)", c.r, c.g, c.b)
}

// hsl writes c as hsl() or hsla().
func (c rgba) hsl() string {
	r, g, b := float64(c.r)/255, float64(c.g)/255, float64(c.b)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l := (mx + mn) / 2
	var h, s float64
	if d := mx - mn; d != 0 {
		s = d / (1 - math.Abs(2*l-1))
		switch mx {
		case r:
			h = math.Mod((g-b)/d, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h = math.Mod(h*60+360, 360)
	}
	if c.a < 1 {
		return fmt.Sprintf("hsla(%d, %d%%, %d%%, %s)", int(math.Round(h)), int(math.Round(s*100)), int(math.Round(l*100)), trimFloat(c.a))
	}
	return fmt.Sprintf("hsl(%d, %d%%, %d%%)", int(math.Round(h)), int(math.Round(s*100)), int(math.Round(l*100)))
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// prettyJSON is s indented two spaces a level, its keys in the order written.
func prettyJSON(s string) (string, error) {
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(strings.TrimSpace(s)), "", "  "); err != nil {
		return "", err
	}
	return b.String(), nil
}

// compactJSON is s on one line, without the space between its tokens.
func compactJSON(s string) (string, error) {
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(strings.TrimSpace(s))); err != nil {
		return "", err
	}
	return b.String(), nil
}

// copyText copies text, as a row's button made it from the chosen copy: a
// colour written another way, JSON laid out another way.
func (a *app) copyText(text string) {
	write := a.write
	if write == nil {
		write = func(s string) error { return mygo.Clipboard.Write(transfer.TextData(s)) }
	}
	if err := write(text); err != nil {
		a.say(locales.CopyFailed(err.Error()))
		a.invalidate()
		return
	}
	a.copied = text
	a.copiedAt = time.Now()
	a.afterCopy(false)
	a.invalidate()
}

// copyJSON copies the chosen JSON as format lays it out.
func (a *app) copyJSON(format func(string) (string, error)) {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	out, err := format(a.rows[a.selected].Body)
	if err != nil {
		a.say(locales.JsonInvalid(err.Error()))
		a.invalidate()
		return
	}
	a.copyText(out)
}

// linkRow draws a link whose page's title is known: the title, and the
// address under it, quiet.
func linkRow(c *ui.Context, x Snippet, t *ui.Theme) {
	ui.Column(c).Gap(3).MinWidth(0).Children(func() {
		ui.Text(c, x.LinkTitle).MaxLines(1)
		ui.Text(c, strings.TrimSpace(x.Body)).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
	})
}

// kindMark draws what a row of a colour or of JSON shows before its text: the
// colour itself, or the word that says what the text is.
func kindMark(c *ui.Context, x Snippet, kind string, t *ui.Theme) {
	switch kind {
	case groupColor:
		if col, ok := parseColor(x.Body); ok {
			ui.Box(c).Size(16, 16).Radius(4).Shrink(0).Margin(0, 0, 1, 0).
				Background(ui.RGBA(col.r, col.g, col.b, float32(col.a))).Border(1, t.Text.Alpha(.15))
		}
	case groupJSON:
		ui.Row(c).Padding(1, 5, 1, 5).Radius(4).Background(t.Accent.Alpha(.12)).Shrink(0).Children(func() {
			ui.Text(c, locales.FilterJSON()).FontSize(10).Bold().TextColor(t.Accent).MaxLines(1)
		})
	}
}
