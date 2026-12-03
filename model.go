package main

import (
	"encoding/json"
	"github.com/szluyu99/clipdeck/locales"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

type Snippet struct {
	ID, Title, Body string
	Updated         time.Time
	// Pinned keeps a history row at the top, and out of the trimming and
	// the clearing of the history.
	Pinned bool `json:",omitempty"`
	// Image names a copied picture, a PNG file in the images folder beside
	// the store; W and H are its size in pixels. Such an item has no Body.
	Image string `json:"image,omitempty"`
	W     int    `json:"w,omitempty"`
	H     int    `json:"h,omitempty"`
	// Source is the application the copy came from, which the row shows an
	// icon of: a history is easier to read by where its lines came from than by
	// the lines alone.
	Source Source `json:"source,omitempty"`
}
type Store struct {
	Snippets     []Snippet `json:"snippets"`
	History      []Snippet `json:"history,omitempty"`
	PositionMode string    `json:"position_mode,omitempty"` // top, center, bottom, mouse or last
	// LastX and LastY are where the panel was when it last hid, for the
	// "last" position; HasLast says they were kept.
	LastX   int  `json:"last_x,omitempty"`
	LastY   int  `json:"last_y,omitempty"`
	HasLast bool `json:"has_last,omitempty"`
	// The zero values are the defaults, so that older files read as before.
	KeepOpen     bool `json:"keep_open_after_copy,omitempty"` // copying leaves the panel open
	CopyOnDouble bool `json:"copy_on_double_click,omitempty"` // a click chooses, a double click copies
	HoverDelayMs int  `json:"hover_delay_ms,omitempty"`       // 0: default, -1: no preview
	// Hotkey shows and hides the panel, as GlobalShortcut takes it;
	// empty: defaultHotkey.
	Hotkey string `json:"hotkey,omitempty"`
	// MaxHistory is how many copies the history keeps; 0: defaultMaxHistory.
	MaxHistory int `json:"max_history,omitempty"`
	// HideMenuBar takes the icon of ClipDeck out of the menu bar, where it
	// is otherwise, a way to the panel when the shortcut cannot be had.
	HideMenuBar bool `json:"hide_menu_bar,omitempty"`
	// HideDock takes the app out of the Dock: a clipboard tool is reached by its
	// shortcut and its menu bar icon, and an icon in the Dock is one the user
	// clicks by mistake. The app still has windows and a menu bar.
	HideDock bool `json:"hide_dock,omitempty"`
	// Theme is the panel's colours: "system", "light" or "dark".
	Theme string `json:"theme,omitempty"`
	// HideTitle takes the app's name out of the panel's corner, which leaves the
	// room to the search field. The menu bar and the window's own menu still say
	// which app this is, so the name is a matter of taste.
	HideTitle bool `json:"hide_title,omitempty"`
	// CopySound plays the system's alert when a copy is made, so that copying
	// a panel that closes behind it is heard as well as seen.
	CopySound bool `json:"copy_sound,omitempty"`
	// PasteAfterCopy pastes into the app the panel was opened over, instead of
	// leaving the copy on the clipboard for the user to paste.
	PasteAfterCopy bool `json:"paste_after_copy,omitempty"`
	// PanelW and PanelH are the size the user gave the panel; zero, the panel
	// takes the width it is made with and the height its rows need.
	PanelW int `json:"panel_width,omitempty"`
	PanelH int `json:"panel_height,omitempty"`
}

// themeChoices are the colours the settings offer, in the order they show.
var themeChoices = []string{"system", "light", "dark"}

// themeName is the theme chosen, "system" when none was.
func (s Store) themeName() string {
	for _, t := range themeChoices {
		if s.Theme == t {
			return t
		}
	}
	return "system"
}

// dark reports whether the panel draws dark: its own choice, or the system's
// when it follows it.
func (s Store) dark(systemDark bool) bool {
	switch s.themeName() {
	case "dark":
		return true
	case "light":
		return false
	}
	return systemDark
}

// menuBar says whether the menu bar shows the icon of ClipDeck.
func (s Store) menuBar() bool { return !s.HideMenuBar }

const (
	defaultHotkey     = "CmdOrCtrl+Shift+Space"
	defaultMaxHistory = 100
)

// The history lengths the settings offer.
var maxHistoryChoices = []int{50, 100, 200, 500, 1000}

func (s Store) hotkey() string {
	if s.Hotkey == "" {
		return defaultHotkey
	}
	return s.Hotkey
}

func (s Store) maxHistory() int {
	if s.MaxHistory <= 0 {
		return defaultMaxHistory
	}
	return s.MaxHistory
}

func seed() []Snippet {
	now := time.Now()
	return []Snippet{
		{ID: "git-status", Title: "Git status", Body: "git status --short", Updated: now},
		{ID: "commit", Title: "Commit staged changes", Body: "git add . && git commit -m \"<message>\"", Updated: now},
		{ID: "ssh-prod", Title: "SSH production", Body: "ssh user@example.com", Updated: now},
	}
}
func loadStore(path string) Store {
	b, e := os.ReadFile(path)
	if e != nil {
		return Store{Snippets: seed(), PositionMode: "top"}
	}
	// A store that was saved keeps its snippets as they are, none included:
	// only a file that cannot be read starts over with the examples.
	var s Store
	if json.Unmarshal(b, &s) != nil {
		s = Store{Snippets: seed()}
	}
	if !validPosition(s.PositionMode) {
		s.PositionMode = "top" // "fixed", from older files, was the top
	}
	return s
}
func saveStore(path string, s Store) error {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	// Written beside its name and moved onto it: the file is written on every
	// copy, and one caught half written would read as no file at all, which
	// starts the store over with the examples.
	tmp := path + ".tmp"
	if e := os.WriteFile(tmp, b, 0644); e != nil {
		return e
	}
	if e := os.Rename(tmp, path); e != nil {
		os.Remove(tmp)
		return e
	}
	return nil
}

// sortHistory puts a history in the order it shows: the pinned first, then the
// latest first.
func sortHistory(xs []Snippet) []Snippet {
	sort.SliceStable(xs, func(i, j int) bool {
		if xs[i].Pinned != xs[j].Pinned {
			return xs[i].Pinned
		}
		return xs[i].Updated.After(xs[j].Updated)
	})
	return xs
}

// removeID takes the item id out of xs.
func removeID(xs []Snippet, id string) []Snippet {
	for i, x := range xs {
		if x.ID == id {
			return append(xs[:i:i], xs[i+1:]...)
		}
	}
	return xs
}

// pinnedOnly keeps the pinned items of xs.
func pinnedOnly(xs []Snippet) []Snippet {
	var out []Snippet
	for _, x := range xs {
		if x.Pinned {
			out = append(out, x)
		}
	}
	return out
}

// moveRows moves the items at rows, in their order, to before the item at
// to (len(xs) for the end), as a list's Reorder asks.
func moveRows(xs []Snippet, rows []int, to int) []Snippet {
	moving := make(map[int]bool, len(rows))
	var picked []Snippet
	for _, r := range rows {
		if r >= 0 && r < len(xs) && !moving[r] {
			moving[r] = true
			picked = append(picked, xs[r])
		}
	}
	out := make([]Snippet, 0, len(xs))
	at := -1
	for i, x := range xs {
		if i == to && at < 0 {
			at = len(out)
		}
		if !moving[i] {
			out = append(out, x)
		}
	}
	if at < 0 {
		at = len(out)
	}
	return append(out[:at], append(picked, out[at:]...)...)
}

// matching keeps the items matching q, in their order.
//
// Both sides are searched as a row draws them: a text of several lines as the
// one line its row shows, the newlines between the lines become spaces, and any
// run of whitespace in the query a single space. So a search for what is on
// screen finds it, across a line break too, and a paste that left two spaces
// where the row draws one still finds the row.
func matching(xs []Snippet, q string) []Snippet {
	q = oneSpace(strings.ToLower(q))
	out := make([]Snippet, 0, len(xs))
	if q == "" {
		return append(out, xs...)
	}
	for _, x := range xs {
		if containsFold(x.Title, q) ||
			containsFold(oneSpace(x.Body), q) ||
			containsFold(oneSpace(imageLabel(x)), q) {
			out = append(out, x)
		}
	}
	return out
}

// oneSpace is s with every run of whitespace a single space, and none at
// either end: what a row shows of a text of several lines, and what a search
// compares against.
func oneSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// saveSnippet keeps text among the snippets, at the end, unless one already
// holds it. It reports whether it added one.
func saveSnippet(s *Store, text string, now time.Time) bool {
	text = trimCopy(text)
	if text == "" {
		return false
	}
	for _, x := range s.Snippets {
		if x.Body == text {
			return false
		}
	}
	s.Snippets = append(s.Snippets, Snippet{
		ID: "snip-" + now.Format("20060102150405.000000000"), Title: snippetTitleOf(text),
		Body: text, Updated: now,
	})
	return true
}

// addImageHistory puts the picture saved as file name, w×h pixels, at the
// top of the history, unless the history holds it already: a picture is
// known by its file, named by its content.
func addImageHistory(s *Store, name string, w, h, max int) bool {
	return addImageHistoryFrom(s, name, w, h, Source{}, max)
}

// addImageHistoryFrom is addImageHistory for a picture that knows which
// application it came from.
func addImageHistoryFrom(s *Store, name string, w, h int, from Source, max int) bool {
	if name == "" {
		return false
	}
	for _, x := range s.History {
		if x.Image == name {
			return false
		}
	}
	now := time.Now()
	s.History = append([]Snippet{{ID: "history-" + now.Format("20060102150405.000000000"), Title: locales.ClipboardImage(), Image: name, W: w, H: h, Updated: now, Source: from}}, s.History...)
	trimHistory(s, max)
	return true
}

// trimHistory drops the oldest copies past max, the pinned staying.
func trimHistory(s *Store, max int) {
	for len(s.History) > max {
		i := len(s.History) - 1
		for i >= 0 && s.History[i].Pinned {
			i--
		}
		if i < 0 {
			break
		}
		s.History = append(s.History[:i], s.History[i+1:]...)
	}
}

// keepItem keeps a history item among the snippets, at the end, unless one
// already holds the same text or picture. It reports whether it added one.
func keepItem(s *Store, x Snippet, now time.Time) bool {
	if x.Image == "" {
		return saveSnippet(s, x.Body, now)
	}
	for _, y := range s.Snippets {
		if y.Image == x.Image {
			return false
		}
	}
	s.Snippets = append(s.Snippets, Snippet{
		ID: "snip-" + now.Format("20060102150405.000000000"), Title: imageLabel(x),
		Image: x.Image, W: x.W, H: x.H, Updated: now,
	})
	return true
}

// imageLabel names a picture by its size; it is empty for text.
func imageLabel(x Snippet) string {
	if x.Image == "" {
		return ""
	}
	return locales.ImageLabel(x.W, x.H)
}

// usedImages is the set of picture files the store refers to.
func usedImages(s Store) map[string]bool {
	used := map[string]bool{}
	for _, xs := range [][]Snippet{s.History, s.Snippets} {
		for _, x := range xs {
			if x.Image != "" {
				used[x.Image] = true
			}
		}
	}
	return used
}

// snippetTitleOf names a saved text by its first line, cut short.
func snippetTitleOf(text string) string {
	line := strings.TrimSpace(strings.SplitN(text, "\n", 2)[0])
	if r := []rune(line); len(r) > 32 {
		line = string(r[:32]) + "…"
	}
	return line
}

// trimCopy is what a copy keeps of the whitespace it was copied with: the
// indentation at the start of every line, which a line of code or a column of
// a log means by, and none at the end, where a copy carries the newline that
// ended its last line and whatever the terminal left there. A copy of nothing
// but space is no copy, and comes back empty.
func trimCopy(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return strings.TrimRight(text, " \t\r\n")
}

func addHistory(s *Store, text string, max int) bool {
	return addHistoryFrom(s, text, Source{}, max)
}

// addHistoryFrom is addHistory for a copy that knows which application it came
// from.
func addHistoryFrom(s *Store, text string, from Source, max int) bool {
	text = trimCopy(text)
	if text == "" {
		return false
	}
	for _, x := range s.History {
		if x.Body == text {
			return false
		}
	}
	now := time.Now()
	s.History = append([]Snippet{{ID: "history-" + now.Format("20060102150405.000000000"), Title: locales.ClipboardHistory(), Body: text, Updated: now, Source: from}}, s.History...)
	// Past the limit the oldest copies go, the pinned staying.
	trimHistory(s, max)
	return true
}

// The places the panel can open at, as the settings name them.
var (
	positionModes = []string{"top", "center", "bottom", "mouse", "last"}

	positionLabels = func() []string {
		return []string{locales.PlaceTop(), locales.PlaceCenter(), locales.PlaceBottom(), locales.PlaceMouse(), locales.PlaceLast()}
	}
)

func validPosition(m string) bool {
	for _, x := range positionModes {
		if x == m {
			return true
		}
	}
	return false
}

// containsFold reports whether s holds q, a lower-case query, whatever the
// case of s. Text without upper-case letters, as most copies are, is searched
// as it is, without a lower-case copy of it.
func containsFold(s, q string) bool {
	if strings.Contains(s, q) {
		return true
	}
	for _, r := range s {
		if unicode.IsUpper(r) {
			return strings.Contains(strings.ToLower(s), q)
		}
	}
	return false
}

// IsMultiline reports whether the copy is of more than one line, which a row
// shows two lines of: a block of code or a column of a log is told apart from a
// line of a sentence by its shape, not only by reading it.
func (x Snippet) IsMultiline() bool {
	return x.Image == "" && strings.Contains(trimCopy(x.Body), "\n")
}
