package main

import (
	"encoding/json"
	"github.com/szluyu99/clipdeck/locales"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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
	// Files are the paths of the files a copy in the Finder put on the
	// clipboard, which carries no text of them: copying one again puts the
	// files back, not their names. Body holds the paths too, a line each, so
	// that a search finds the copy by them as it finds a text.
	Files []string `json:"files,omitempty"`
	// LinkTitle is the title of the page a copied link opens, which its row
	// shows over the address once it was fetched.
	LinkTitle string `json:"link_title,omitempty"`
	// Count is how many times the copy was made, from when the app began
	// counting: a copy made again is one row however often it is made.
	Count int `json:"count,omitempty"`
	// Source is the application the copy came from, which the row shows an
	// icon of: a history is easier to read by where its lines came from than by
	// the lines alone.
	Source Source `json:"source,omitempty"`
	// HTML and RTF are the formatting a text was copied with, from a web page
	// or a document: copied again, the text is put back with it, so that it
	// pastes into a document as it was. See richcopy.go.
	HTML string `json:"html,omitempty"`
	RTF  string `json:"rtf,omitempty"`
	// ImageText is the text read in a picture, which a search finds it by;
	// ImageScan is the version of the reading the picture had, which a picture
	// of no text has too: 0, none; a later version reads it again. See ocr.go.
	ImageText string `json:"image_text,omitempty"`
	ImageScan int    `json:"image_scan,omitempty"`
	// ImageCodes are what the QR codes and barcodes in a picture say.
	ImageCodes []string `json:"image_codes,omitempty"`
}
type Store struct {
	Snippets     []Snippet `json:"snippets"`
	History      []Snippet `json:"history,omitempty"`
	PositionMode string    `json:"position_mode,omitempty"` // top, center, bottom, mouse, caret or last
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
	// SnippetsHotkey shows the panel on the snippets; empty: none, so that the
	// app takes no keys the user did not give it.
	SnippetsHotkey string `json:"snippets_hotkey,omitempty"`
	// MaxHistory is how many copies the history keeps; 0: defaultMaxHistory.
	MaxHistory int `json:"max_history,omitempty"`
	// KeepDays is how long a copy is kept, in days; 0 keeps them all. Both
	// limits hold: a copy goes when the history is longer than MaxHistory, and
	// when it is older than KeepDays. A pinned copy goes by neither.
	KeepDays int `json:"keep_days,omitempty"`
	// MaxText is the longest text the history records, in characters: 0 is
	// defaultMaxText, and a negative number has no limit. A copy past it is not
	// recorded at all — a log of tens of megabytes copied by mistake would
	// otherwise be rewritten to disk with every later copy, and half of it is
	// not worth keeping, since pasting half of what was copied is wrong.
	MaxText int `json:"max_text,omitempty"`
	// PreviewChars is how much of a text the card shows, in characters; 0 is
	// defaultPreviewChars. The card is for telling a copy apart, not reading
	// it, so its start is enough.
	PreviewChars int `json:"preview_chars,omitempty"`
	// KeepSearch keeps what narrowed the list — the query, the kind, the app —
	// when the panel closes, so it opens again as it was left. By default it
	// opens on the whole history.
	KeepSearch bool `json:"keep_search,omitempty"`
	// RowLines is how many lines of a copy of several lines its row draws; 0
	// is defaultRowLines. A copy of no more lines is drawn whole, with no card.
	RowLines int `json:"row_lines,omitempty"`
	// HideMenuBar takes the icon of ClipDeck out of the menu bar, where it
	// is otherwise, a way to the panel when the shortcut cannot be had.
	HideMenuBar bool `json:"hide_menu_bar,omitempty"`
	// HideDock takes the app out of the Dock: a clipboard tool is reached by its
	// shortcut and its menu bar icon, and an icon in the Dock is one the user
	// clicks by mistake. The app still has windows and a menu bar.
	HideDock bool `json:"hide_dock,omitempty"`
	// Theme is the panel's colours: "system", "light" or "dark".
	Theme string `json:"theme,omitempty"`
	// Zoom scales the panel and the settings, as a browser zooms a page: 1 is
	// the size they are made with, and 0 is 1. It is how the panel fits a
	// screen that is larger or smaller than the one it was made for, and eyes
	// that want the rows bigger.
	Zoom float32 `json:"zoom,omitempty"`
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
	// AutoSpace copies a text with a space between Chinese and the Latin
	// words and numbers in it, as it is set to be read.
	AutoSpace bool `json:"auto_space,omitempty"`
	// PlainText copies a text without the formatting it was copied with,
	// which ⏎ otherwise puts back; ⇧⏎ does the other.
	PlainText bool `json:"plain_text,omitempty"`
	// IgnoredApps are the apps whose copies the history leaves out: a bank's,
	// a terminal's full of tokens. See ignore.go.
	IgnoredApps []Source `json:"ignored_apps,omitempty"`
	// PanelW and PanelH are the size the user gave the panel; zero, the panel
	// takes the width it is made with and the height its rows need.
	PanelW int `json:"panel_width,omitempty"`
	PanelH int `json:"panel_height,omitempty"`
	// Welcome is set on a store made at the first launch, and taken away when
	// the user puts the welcome away: the panel opens by itself that once, and
	// says how it is used. A store from before it was there has none, and an
	// app in use is not welcomed again.
	Welcome bool `json:"welcome,omitempty"`
	// RowButtons are the buttons of the chosen row for each kind of row, by the
	// names in rowactions.go: in the order the row shows them, "-" before one
	// that does not show. A kind it does not name shows every button it has,
	// in the order they were made in. Their keys work either way.
	RowButtons map[string][]string `json:"row_buttons,omitempty"`
	// NoLinkTitles keeps the app from visiting copied links for their titles.
	NoLinkTitles bool `json:"no_link_titles,omitempty"`
	// MergeJoin is what goes between the texts copied as one, by its place in
	// mergeJoins: 0 is a line break.
	MergeJoin int `json:"merge_join,omitempty"`
	// Stats are the copies counted, which the settings show.
	Stats copyStats `json:"stats,omitzero"`
	// SettingsPage is the page of the settings last shown, which they open on.
	SettingsPage string `json:"settings_page,omitempty"`
}

// zoomChoices are the sizes the settings offer, as percentages.
var zoomChoices = []float32{.85, 1, 1.15, 1.3}

// zoom is the scale the panel is drawn at: the choice, or 1 when none was made,
// kept within what a window can lay out.
func (s Store) zoom() float32 {
	if s.Zoom <= 0 {
		return 1
	}
	if s.Zoom < .5 {
		return .5
	}
	if s.Zoom > 2 {
		return 2
	}
	return s.Zoom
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
	defaultMaxHistory = 2000
)

// The history lengths the settings offer.
// maxHistoryChoices are the lengths the settings offer; -1 keeps every copy,
// which the age limit then bounds.
var maxHistoryChoices = []int{100, 300, 500, 1000, 2000, 5000, -1}

func (s Store) hotkey() string {
	if s.Hotkey == "" {
		return defaultHotkey
	}
	return s.Hotkey
}

// defaultMaxText is the longest text the history records unless the settings
// say otherwise: a million characters, a few megabytes, far past a long
// document and short of a log copied by mistake.
const defaultMaxText = 1_000_000

// maxTextChoices are the limits the settings offer; -1 is none.
var maxTextChoices = []int{100_000, 1_000_000, -1}

// maxText is the longest text the history records, 0 for no limit.
func (s Store) maxText() int {
	switch {
	case s.MaxText == 0:
		return defaultMaxText
	case s.MaxText < 0:
		return 0
	}
	return s.MaxText
}

// tooLong reports whether a copy's text is past the limit the store sets.
func (s Store) tooLong(text string) bool {
	max := s.maxText()
	// The bytes are an upper bound on the characters: most copies are short
	// enough to answer without counting.
	if max <= 0 || len(text) <= max {
		return false
	}
	return utf8.RuneCountInString(text) > max
}

// keepDays is how many days a copy is kept, 0 for no limit.
func (s Store) keepDays() int {
	if s.KeepDays < 0 {
		return 0
	}
	return s.KeepDays
}

func (s Store) maxHistory() int {
	switch {
	case s.MaxHistory < 0:
		return math.MaxInt
	case s.MaxHistory == 0:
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
	// The folder is the owner's too: a store of an older build was made in one
	// others can list, and a file name is a thing copied. It is closed before
	// the file in it is read, which is as much as a file can be.
	os.Chmod(filepath.Dir(path), 0700)
	db := dbPath(path)
	fromJSON := path
	if _, err := os.Stat(db); err == nil {
		s, err := readStoreDB(db)
		if err == nil {
			os.Chmod(db, 0600)
			return checkedStore(s)
		}
		// A log that cannot be read is kept for what is in it, and the
		// store before the log, if there is one, is the next best.
		setAside(db, err)
		fromJSON = path + jsonBackupExt
	}
	b, e := os.ReadFile(fromJSON)
	if e != nil {
		return Store{Snippets: seed(), PositionMode: "top", Welcome: true}
	}
	// A store that was saved keeps its snippets as they are, none included:
	// only a file that cannot be read starts over with the examples.
	var s Store
	if json.Unmarshal(b, &s) != nil {
		return checkedStore(Store{Snippets: seed()})
	}
	// A store made before it was written for its owner alone is readable by
	// everyone on the machine, and the copy kept of it is the owner's alone.
	os.Chmod(fromJSON, 0600)
	s = checkedStore(s)
	// The store of an older version goes into the log, and is kept beside it
	// under another name: the log is the store from now on.
	if fromJSON == path {
		if err := writeStoreDB(db, s); err != nil {
			log.Printf("store: moving %s into %s: %v", path, db, err)
		} else {
			os.Rename(path, path+jsonBackupExt)
		}
	}
	return s
}

// jsonBackupExt is added to the name of the JSON store of an older version once
// it is moved into the log: it stays, in case the log is lost.
const jsonBackupExt = ".bak"

// checkedStore is s with what an older store may have wrong put right.
func checkedStore(s Store) Store {
	if !validPosition(s.PositionMode) {
		s.PositionMode = "top" // "fixed", from older files, was the top
	}
	return s
}

// saveStore writes s as the whole store at path, which is what the storeWriter
// does a change at a time.
func saveStore(path string, s Store) error { return writeStoreDB(dbPath(path), s) }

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
func matching(xs []Snippet, q string) []Snippet { return matchingWith(xs, q, nil) }

// matchingWith is matching with the texts as a search compares them taken from
// keys, which folds each copy's text once and keeps it for the keystrokes that
// follow: folding the whole history again for every letter typed was most of
// what a search cost.
func matchingWith(xs []Snippet, q string, keys *searchKeys) []Snippet {
	q = oneSpace(strings.ToLower(q))
	out := make([]Snippet, 0, len(xs))
	if q == "" {
		return append(out, xs...)
	}
	for _, x := range xs {
		f := keys.fold(x)
		if strings.Contains(f.title, q) ||
			x.LinkTitle != "" && containsFold(x.LinkTitle, q) ||
			strings.Contains(f.key, q) ||
			containsFold(oneSpace(imageLabel(x)), q) ||
			x.ImageText != "" && containsFold(oneSpace(x.ImageText), q) ||
			slices.ContainsFunc(x.ImageCodes, func(c string) bool { return containsFold(c, q) }) {
			out = append(out, x)
		}
	}
	return out
}

// searchKeys are the texts of the copies as a search compares them — on one
// line, in lower case — kept for the next keystroke.
//
// They are kept by the copy's ID, not by its text: the text is what a search
// compares, and hashing it is what the cache was there to save. A history of
// two thousand copies of four thousand characters is eight megabytes to hash
// for every keystroke, where the ID is a few dozen bytes. What the fold was
// made from is kept beside it, and compared before it is used, so that an
// edited snippet is folded again.
type searchKeys struct {
	kept, used map[string]foldedText
}

// foldedText is one copy as a search compares it: the two texts it was made
// from, and the two it compares.
type foldedText struct {
	body, title      string // what it was made from
	key, titleFolded string // what a search compares
}

// fold is x as a search compares it, made once and kept.
func (k *searchKeys) fold(x Snippet) foldedText {
	if k == nil {
		return foldedText{
			body: x.Body, title: x.Title,
			key: strings.ToLower(oneSpace(x.Body)), titleFolded: strings.ToLower(x.Title),
		}
	}
	if x.ID == "" {
		// Nothing to keep it by: two copies without an ID would be one.
		return foldedText{
			body: x.Body, title: x.Title,
			key: strings.ToLower(oneSpace(x.Body)), titleFolded: strings.ToLower(x.Title),
		}
	}
	have, ok := k.kept[x.ID]
	if ok && have.body == x.Body && have.title == x.Title {
		k.use(x.ID, have)
		return have
	}
	f := foldedText{
		body:        x.Body,
		title:       x.Title,
		key:         strings.ToLower(oneSpace(x.Body)),
		titleFolded: strings.ToLower(x.Title),
	}
	k.use(x.ID, f)
	return f
}

// use keeps f for the next keystroke in place of what was kept before.
func (k *searchKeys) use(id string, f foldedText) {
	if k == nil {
		return
	}
	if k.used == nil {
		k.used = make(map[string]foldedText, len(k.kept))
	}
	k.used[id] = f
}

// done ends a search: the copies it asked for are the ones kept, so that the
// deleted ones do not stay.
func (k *searchKeys) done() {
	if k == nil {
		return
	}
	k.kept, k.used = k.used, nil
}

// oneSpace is s with every run of whitespace a single space, and none at
// either end: what a row shows of a text of several lines, and what a search
// compares against.
func oneSpace(s string) string {
	// Most copies are on one line with single spaces already: they are
	// returned as they are, without the words split and joined again, which
	// for every row of a long history was most of what making the list cost.
	if oneSpaced(s) {
		return s
	}
	return strings.Join(strings.Fields(s), " ")
}

// oneSpaced reports whether s is as oneSpace makes it: no space at either
// end, and none between its words but one plain space.
func oneSpaced(s string) bool {
	space := true // a space at the start is one too many
	for _, r := range s {
		if !unicode.IsSpace(r) {
			space = false
			continue
		}
		if r != ' ' || space {
			return false
		}
		space = true
	}
	return !space || s == ""
}

// saveSnippet keeps text among the snippets, at the end, unless one already
// holds it. It reports whether it added one.
func saveSnippet(s *Store, text string, now time.Time) bool {
	text = trimCopy(text)
	if text == "" {
		return false
	}
	for _, x := range s.Snippets {
		if x.isText() && x.Body == text {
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
	now := time.Now()
	if bumpHistory(s, func(x Snippet) bool { return x.Image == name }, from, now) {
		return true
	}
	s.History = append([]Snippet{{ID: "history-" + now.Format("20060102150405.000000000"), Title: locales.ClipboardImage(), Image: name, W: w, H: h, Updated: now, Source: from}}, s.History...)
	trimHistory(s, max)
	return true
}

// bumpHistory moves the copy that is, to the top of the history, as copied
// now, and reports whether there was one. The row keeps its id, so the panel's
// choice stays with it, and its pin; it takes the app it came from this time
// when that is known, and keeps the one it had when it is not.
func bumpHistory(s *Store, is func(Snippet) bool, from Source, now time.Time) bool {
	for i, x := range s.History {
		if !is(x) {
			continue
		}
		x.Updated = now
		if from.known() {
			x.Source = from
		}
		copy(s.History[1:i+1], s.History[:i])
		s.History[0] = x
		return true
	}
	return false
}

// trimHistoryByAge drops the copies older than the store keeps, the pinned
// staying: a history that only counted its length would grow a copy a day
// older for as long as copies are few.
func trimHistoryByAge(s *Store, now time.Time) {
	days := s.keepDays()
	if days <= 0 {
		return
	}
	oldest := now.AddDate(0, 0, -days)
	kept := s.History[:0]
	for _, x := range s.History {
		if x.Pinned || x.Updated.After(oldest) {
			kept = append(kept, x)
		}
	}
	s.History = kept
}

// trimHistory drops the oldest copies past max, the pinned staying.
//
// One pass, forward, and in place: the newest copies are at the front of the
// history, so the ones kept are written down over the ones dropped, which
// never runs ahead of the reading. Removing one at a time and copying the rest
// after it is a copy of the whole history per copy dropped, and a length cut
// to a tenth makes that a hundred copies of it.
func trimHistory(s *Store, max int) {
	trimHistoryByAge(s, time.Now())
	if max < 0 || len(s.History) <= max {
		return
	}
	unpinned := 0
	for _, x := range s.History {
		if !x.Pinned {
			unpinned++
		}
	}
	// As many go as the history is past the length, and no more than there
	// are to give: a history of pinned copies alone keeps them all.
	drop := len(s.History) - max
	if drop > unpinned {
		drop = unpinned
	}
	if drop <= 0 {
		return
	}
	// The newest unpinned copies are the ones kept: the rest go, wherever the
	// pinned ones sit among them.
	keep := unpinned - drop
	kept := s.History[:0]
	for _, x := range s.History {
		if !x.Pinned {
			if keep == 0 {
				continue
			}
			keep--
		}
		kept = append(kept, x)
	}
	// The tail the shorter history no longer reaches is left for the garbage
	// collector: the copies in it are still referred to otherwise.
	clear(s.History[len(kept):])
	s.History = kept
}

// addFilesHistoryFrom puts the files copied at paths at the top of the history,
// unless the history holds the same files already, which go to the top instead.
func addFilesHistoryFrom(s *Store, paths []string, from Source, max int) bool {
	if len(paths) == 0 {
		return false
	}
	now := time.Now()
	if bumpHistory(s, func(x Snippet) bool { return slices.Equal(x.Files, paths) }, from, now) {
		return true
	}
	files := slices.Clone(paths)
	s.History = append([]Snippet{{ID: "history-" + now.Format("20060102150405.000000000"), Title: locales.ClipboardFiles(), Body: strings.Join(files, "\n"), Files: files, Updated: now, Source: from}}, s.History...)
	trimHistory(s, max)
	return true
}

// isText reports whether x is a copied text: not a picture, and not files,
// whose Body is their paths.
func (x Snippet) isText() bool { return x.Image == "" && len(x.Files) == 0 }

// filesName is what a row of files says: the name of the one file, or of the
// first and how many there are.
func filesName(x Snippet) string {
	if len(x.Files) == 0 {
		return ""
	}
	name := filepath.Base(x.Files[0])
	if len(x.Files) == 1 {
		return name
	}
	return locales.FilesLabel(name, len(x.Files))
}

// filesPlace is where the first of the files is, as a row says it under their
// name: the folder, with the home folder as ~.
func filesPlace(x Snippet) string {
	if len(x.Files) == 0 {
		return ""
	}
	dir := filepath.Dir(x.Files[0])
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if dir == home {
			return "~"
		}
		if rest, ok := strings.CutPrefix(dir, home+string(filepath.Separator)); ok {
			return filepath.Join("~", rest)
		}
	}
	return dir
}

// keepItem keeps a history item among the snippets, at the end, unless one
// already holds the same text, picture or files. It reports whether it added
// one.
func keepItem(s *Store, x Snippet, now time.Time) bool {
	if len(x.Files) > 0 {
		for _, y := range s.Snippets {
			if slices.Equal(y.Files, x.Files) {
				return false
			}
		}
		s.Snippets = append(s.Snippets, Snippet{
			ID: "snip-" + now.Format("20060102150405.000000000"), Title: filesName(x),
			Body: x.Body, Files: slices.Clone(x.Files), Updated: now,
		})
		return true
	}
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
	now := time.Now()
	// A text copied again is the newest copy: the row it has goes to the top,
	// pinned or not as it was, with the app it was copied from this time when
	// the app is known.
	if bumpHistory(s, func(x Snippet) bool { return x.isText() && x.Body == text }, from, now) {
		return true
	}
	s.History = append([]Snippet{{ID: "history-" + now.Format("20060102150405.000000000"), Title: locales.ClipboardHistory(), Body: text, Updated: now, Source: from}}, s.History...)
	// Past the limit the oldest copies go, the pinned staying.
	trimHistory(s, max)
	return true
}

// The places the panel can open at, as the settings name them.
var (
	positionModes = []string{"top", "center", "bottom", "mouse", "caret", "last"}

	positionLabels = func() []string {
		return []string{locales.PlaceTop(), locales.PlaceCenter(), locales.PlaceBottom(), locales.PlaceMouse(), locales.PlaceCaret(), locales.PlaceLast()}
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
	return x.isText() && strings.Contains(trimCopy(x.Body), "\n")
}

// choiceOf is the index of v among the choices a setting offers, or fallback
// for a value the settings do not offer, which reads as the default.
func choiceOf[T comparable](choices []T, v T, fallback int) int {
	for i, c := range choices {
		if c == v {
			return i
		}
	}
	return fallback
}

// keepDaysChoices are the ages the settings offer, in days; 0 keeps them all.
var keepDaysChoices = []int{7, 30, 90, 0}

// keepDaysLabels names the ages, in the language the app shows.
func keepDaysLabels() []string {
	return []string{
		locales.KeepDays7(), locales.KeepDays30(), locales.KeepDays90(), locales.KeepDaysAll(),
	}
}

// keepDaysChoice is the index of the age chosen, for ui.Segmented.
func (a *app) keepDaysChoice() int {
	return choiceOf(keepDaysChoices, a.store.keepDays(), 3) // keep them all
}

// setKeepDaysChoice takes the index a segmented control reports.
func (a *app) setKeepDaysChoice(choice int) {
	if choice < 0 || choice >= len(keepDaysChoices) {
		return
	}
	a.store.KeepDays = keepDaysChoices[choice]
	// The copies that are too old go now, rather than at the next copy: the
	// setting says what the history holds, and it should hold it at once.
	trimHistory(&a.store, a.store.maxHistory())
	a.save()
	a.refresh()
	a.settingsChanged()
}

// maxTextLabels names the text limits, in the language the app shows.
func maxTextLabels() []string {
	return []string{locales.MaxText100K(), locales.MaxText1M(), locales.MaxTextNone()}
}

// maxTextChoice is the index of the limit chosen, for the settings' select: a
// limit the settings do not offer reads as the default.
func (a *app) maxTextChoice() int {
	n := a.store.MaxText
	if n == 0 {
		n = defaultMaxText
	}
	return choiceOf(maxTextChoices, n, 1)
}

// defaultPreviewChars is how much of a text the card shows unless the settings
// say otherwise.
const defaultPreviewChars = 5000

// previewChoices are the lengths the settings offer for the card.
var previewChoices = []int{1000, 5000, 20000}

// previewChars is how much of a text the card shows.
func (s Store) previewChars() int {
	if s.PreviewChars <= 0 {
		return defaultPreviewChars
	}
	return s.PreviewChars
}

// previewLabels names the card's lengths, in the language the app shows.
func previewLabels() []string {
	out := make([]string, len(previewChoices))
	for i, n := range previewChoices {
		out[i] = locales.PreviewChars(n)
	}
	return out
}

// previewChoice is the index of the card's length, for the settings: a length
// they do not offer reads as the default.
func (a *app) previewChoice() int {
	return choiceOf(previewChoices, a.store.previewChars(), 1)
}

// defaultRowLines is how many lines a row draws unless the settings say
// otherwise.
const defaultRowLines = 2

// rowLinesChoices are the counts the settings offer.
var rowLinesChoices = []int{1, 2, 3, 5}

// rowLines is how many lines of a copy its row draws.
func (s Store) rowLines() int {
	if s.RowLines <= 0 {
		return defaultRowLines
	}
	return s.RowLines
}

// rowLinesChoice is the index of the count chosen, for the settings.
func (a *app) rowLinesChoice() int {
	return choiceOf(rowLinesChoices, a.store.rowLines(), 1)
}
