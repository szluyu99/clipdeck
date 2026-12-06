package main

import (
	"log"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The two lists the panel shows: what was copied, latest first, and what was
// kept, in the order it was kept.
const (
	tabHistory = iota
	tabSnippets
)

const (
	panelWidth      = 560 // the width the panel is made with
	minPanelWidth   = 420 // the narrowest it lets itself be dragged: narrower and the rows have no room
	minPanelHeight  = 164 // the height of an empty panel
	rowHeight       = 46
	filterBarHeight = 26 // the kinds of a list that holds text and pictures both
	maxVisibleRows  = 8  // how many rows a panel that sizes itself shows
	maxPanelHeight  = 1200
	maxPanelWidth   = 1200
)

// panelHeight is the height a panel that sizes itself takes: its rows, up to
// the five that fit their size, and the header and the footer around them.
func (a *app) panelHeight() int {
	// The height of the rows that show, added up: a row of several lines draws
	// two of them and takes the height of what it draws, so a panel counting
	// every row as one line cuts the last one short. The list scrolls, so only
	// the rows in view matter.
	last := len(a.rows)
	if last > maxVisibleRows {
		last = maxVisibleRows
	}
	h := minPanelHeight
	if a.welcoming() {
		h += welcomeHeight
	}
	if a.merging() {
		h += mergeBarHeight
	}
	if a.paused() {
		h += pauseBarHeight
	}
	if a.queueing() {
		h += queueBarHeight
	}
	for i := 0; i < last; i++ {
		h += a.rowHeight(i)
	}
	if a.editing.ID == "" && (a.showsFilterBar() || a.found != "") {
		// One line above the rows for the kinds' bar, which also carries the
		// count of a search; a list of one kind gives the count a line of its
		// own. Either way the line is counted, so the rows keep their room.
		h += filterBarHeight
	}
	return h
}

// rowHeight is how tall row i is: the height a row is made with, or what it
// takes to draw the two lines of a copy of several lines, whichever is more.
// The numbers are the ones the layout gives: a row's padding, and a line of
// text at the size the rows draw it.
func (a *app) rowHeight(i int) int {
	// A row's own height, and the space the list keeps between it and the next:
	// the layout measures both, and a panel that leaves the space out is short
	// by a little for every row it shows.
	h := rowHeight - 4
	if i >= 0 && i < len(a.rows) && i < len(a.rowShapes) {
		// A row is as tall as what it draws and the room kept above and
		// below it, once that is more than the height it is made with.
		// Measured, not guessed: a line of the rows' text at the size they
		// draw it, and the thumbnail of a picture.
		var drawn float64
		switch {
		case a.rows[i].Image != "":
			drawn = thumbHeight
		case a.tab == tabSnippets:
			drawn = 2*lineText + 3 // the title, and the text under it
		default:
			drawn = float64(a.rowShapes[i].lines) * lineText
		}
		h = max(h, int(math.Ceil(drawn))+2*rowPadY)
	}
	return h + rowPitch
}

const (
	// lineText is the height of one line of a row's text at the size the rows
	// draw it, as the layout measures it.
	lineText = 15.32
	// rowPadY is the room a row keeps above and below what it draws.
	rowPadY = 10
	// thumbHeight is how tall a picture's row draws its thumbnail.
	thumbHeight = 30
	// rowPitch is the space the list keeps between two rows, as the layout
	// measures it.
	rowPitch = 2
)

// panelSize is the size the panel takes: the one the user dragged it to, or
// the width it is made with and the height its rows need.
func (a *app) panelSize() (int, int) {
	// The rows are measured in the points the panel draws in, which the zoom
	// makes larger on the screen: the window, in the screen's points, is that
	// much larger too, or a panel at 130% has the room of one at 77%. A size
	// the user dragged it to is the screen's already, and kept as it is.
	z := a.store.zoom()
	w, h := a.store.PanelW, a.store.PanelH
	if w <= 0 {
		w = zoomed(panelWidth, z)
	}
	if h <= 0 {
		h = zoomed(a.panelHeight(), z)
	}
	return max(w, zoomed(minPanelWidth, z)), h
}

// zoomed is n points of the panel's drawing, at zoom z, in the screen's.
func zoomed(n int, z float32) int { return int(float32(n)*z + .5) }

// resizePanel gives the panel the size its rows need, while the user has not
// dragged it to one of their own.
func (a *app) resizePanel() {
	if a.win == nil || a.store.PanelH > 0 {
		return
	}
	w, h := a.panelSize()
	// Only when it changed: setting the size of a window makes the renderer
	// take its surface anew, which a frame of the same rows does not need.
	if a.winHeight == h && a.winWidth == w {
		return
	}
	a.setPanelSize(w, h)
}

// setPanelSize sizes the panel, remembering that the app did it, so that the
// window telling of a resize is the user's.
func (a *app) setPanelSize(w, h int) {
	a.winWidth, a.winHeight = w, h
	a.win.SetSize(w, h)
}

// keepPanelSize stores the size the user dragged the panel to, which it then
// opens at.
func (a *app) keepPanelSize() {
	if a.win == nil || a.win.IsDestroyed() {
		return
	}
	w, h := a.win.Size()
	if w == a.winWidth && h == a.winHeight {
		return // the app sized it, not the user
	}
	if w == a.store.PanelW && h == a.store.PanelH {
		return
	}
	a.store.PanelW, a.store.PanelH = max(w, minPanelWidth), h
	a.save()
}

// panelOrigin places a w×h panel by the pointer p as a menu opens: its
// top-left corner at the pointer, flipped to the other side of the pointer
// where the screen's work area wa ends, and kept inside wa.
func panelOrigin(p mygo.Point, w, h int, wa mygo.Rectangle) mygo.Point {
	const gap = 6
	x, y := p.X+gap, p.Y+gap
	if x+w > wa.X+wa.Width {
		x = p.X - gap - w
	}
	if y+h > wa.Y+wa.Height {
		y = p.Y - gap - h
	}
	return mygo.Point{X: clampInt(x, wa.X, wa.X+wa.Width-w), Y: clampInt(y, wa.Y, wa.Y+wa.Height-h)}
}

func clampInt(v, lo, hi int) int {
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}

func (a *app) show() {
	// The files are looked at again as the panel comes up: they may have
	// moved while it was away.
	a.forgetFileChecks()
	a.findGoneFiles()
	if a.win == nil {
		return
	}
	a.opening()
	a.resizePanel()
	a.opened = false // the search field takes the keys again
	a.opens++        // a new frame, which comes in
	w, h := a.panelSize()
	a.setPanelSize(w, h)
	p := mygo.Screen.CursorScreenPoint()
	// The window's first frames still have the pointer where it was in the
	// panel the last time it was up, and then where it is: only the screen
	// says the pointer did not move. See the rows in view.go.
	a.openedPointer, a.stillOpened = p, true
	workArea := func(p mygo.Point) mygo.Rectangle { return mygo.Screen.DisplayNearestPoint(p).WorkArea }
	o := panelPlace(a.store, p, w, h, workArea)
	if a.store.PositionMode == "caret" {
		if r, ok := a.caret(); ok {
			o = caretOrigin(r, w, h, workArea(mygo.Point{X: r.X, Y: r.Y}))
		}
	}
	a.win.SetPosition(o.X, o.Y)
	a.win.Show()
}

// panelPlace says where a w×h panel opens, by the settings: at the top, the
// middle or the bottom of the screen the pointer p is on, by p as a menu
// opens, or where it was last. workArea gives the work area of the screen
// nearest a point.
func panelPlace(s Store, p mygo.Point, w, h int, workArea func(mygo.Point) mygo.Rectangle) mygo.Point {
	wa := workArea(p)
	mid := wa.X + (wa.Width-w)/2
	switch s.PositionMode {
	case "mouse", "caret":
		// The caret's place is asked of the app in front, by show: where it
		// does not say, the pointer is the place nearest the hand.
		return panelOrigin(p, w, h, wa)
	case "center":
		return mygo.Point{X: mid, Y: wa.Y + (wa.Height-h)/2}
	case "bottom":
		return mygo.Point{X: mid, Y: wa.Y + wa.Height - h - 80}
	case "last":
		if s.HasLast {
			// The screen it was on may have gone: it is kept on the one
			// nearest to where it was.
			last := mygo.Point{X: s.LastX, Y: s.LastY}
			wa := workArea(last)
			return mygo.Point{X: clampInt(last.X, wa.X, wa.X+wa.Width-w), Y: clampInt(last.Y, wa.Y, wa.Y+wa.Height-h)}
		}
	}
	return mygo.Point{X: mid, Y: wa.Y + 72}
}

// caretOrigin places a w×h panel under the caret r, its left edge at the
// caret, as a completion list opens: above it where the work area wa ends
// below, and kept inside wa. The line typed on stays in sight.
func caretOrigin(r mygo.Rectangle, w, h int, wa mygo.Rectangle) mygo.Point {
	const gap = 4
	x, y := r.X, r.Y+r.Height+gap
	if y+h > wa.Y+wa.Height {
		y = r.Y - gap - h
	}
	return mygo.Point{X: clampInt(x, wa.X, wa.X+wa.Width-w), Y: clampInt(y, wa.Y, wa.Y+wa.Height-h)}
}

// caret is the caret of the app in front: the tests', or the system's.
func (a *app) caret() (mygo.Rectangle, bool) {
	if a.caretOf != nil {
		return a.caretOf()
	}
	return caretRect()
}

// hide puts the panel away, keeping where it was for the "last" position.
func (a *app) hide() {
	if a.win == nil {
		return
	}
	if a.win.IsVisible() {
		b := a.win.Bounds()
		if !a.store.HasLast || a.store.LastX != b.X || a.store.LastY != b.Y {
			a.store.LastX, a.store.LastY, a.store.HasLast = b.X, b.Y, true
			a.save()
		}
	}
	a.hideCard()
	a.merge = nil // a merge is gathered while the panel is up
	a.win.Hide()
}

// togglePinned pins the panel, which then stays when the pointer clicks
// elsewhere, or unpins it.
func (a *app) togglePinned() {
	a.pinned = !a.pinned
	a.invalidate()
}

// blurred hides the panel as the user goes elsewhere, unless it is pinned or a
// snippet is being edited, which a stray click must not put away.
func (a *app) blurred() {
	if a.pinned || a.editing.ID != "" || a.win == nil || !a.win.IsVisible() {
		return
	}
	a.hide()
}

// keysQuiet is how long the panel lets the keys of a window that closed go by:
// the Escape that closed the settings is not the panel's.
const keysQuiet = 250 * time.Millisecond

// panelKeys says whether the keys reaching the panel are the panel's own: not
// while the settings window is up, and not right after one of the app's own
// windows closed on a key.
func (a *app) panelKeys() bool {
	if a.settingsShown() {
		return false
	}
	return time.Now().After(a.keysBack)
}

// settingsShown says whether the settings window is on screen.
func (a *app) settingsShown() bool {
	return a.settingsWin != nil && a.settingsWin.IsVisible() && !a.settingsWin.IsDestroyed()
}

func (a *app) toggle() {
	a.ensurePanel()
	if a.win == nil {
		return
	}
	if a.win.IsVisible() {
		a.hide()
		return
	}
	// With a hotkey of their own for the snippets, this one is the history's:
	// each opens its list. Without one, the panel opens where it was left.
	if a.store.SnippetsHotkey != "" && a.tab != tabHistory {
		a.tab = tabHistory
		a.selected = 0
	}
	a.show()
	if !a.win.IsVisible() {
		log.Printf("toggle: the panel did not show")
	}
}

// ensurePanel makes the panel window, or makes it again if it is gone: a
// window whose close was allowed leaves nothing to show, and the shortcut
// would do nothing at all.
func (a *app) ensurePanel() {
	if a.win != nil && !a.win.IsDestroyed() {
		return
	}
	if a.win != nil {
		log.Printf("the panel window is gone: making it anew")
	}
	startW, startH := a.panelSize()
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "ClipDeck", Width: startW, Height: startH,
		// The user may drag the panel to the size they want: only as narrow
		// as its rows still fit, and as tall as the screen holds.
		MinWidth: minPanelWidth, MinHeight: minPanelHeight,
		MaxWidth: maxPanelWidth, MaxHeight: maxPanelHeight,
		Hidden: true, Frameless: true, Panel: true, CornerRadius: 12, Content: ui.View(a.view)})
	w.OnBlur(a.blurred)
	w.OnResize(a.keepPanelSize)
	a.win = w
}

// pointerInside reports whether the pointer is over this window's frame.
func (a *app) pointerInside() bool {
	if a.win == nil {
		return true // under go test there is no window
	}
	b := a.win.Bounds()
	p := mygo.Screen.CursorScreenPoint()
	return p.X >= b.X && p.X < b.X+b.Width && p.Y >= b.Y && p.Y < b.Y+b.Height
}

// move shifts the choice by d rows, wrapping at the ends, and keeps the row in
// view.
func (a *app) move(d int) {
	if len(a.rows) == 0 {
		return
	}
	if a.selected < 0 {
		a.selected = 0
		return
	}
	n := a.selected + d
	if n < 0 {
		n = 0
	}
	if n >= len(a.rows) {
		n = len(a.rows) - 1
	}
	if n == a.selected {
		return
	}
	a.selected = n
	a.ensureVisible = true
	a.kbdMoved = true
	a.frozen = true // the list scrolls under a still pointer, which did not choose
	a.hideCard()
}

// opening makes the rows the panel opens on: the whole history, unless the
// settings keep the search it was left with.
func (a *app) opening() {
	if !a.store.KeepSearch {
		a.resetSearch()
	}
	a.refresh()
	// It opens on the newest copy, the one most likely wanted: the choice
	// left from the last time followed its row down as copies came in while
	// the panel was away, and ⏎ would copy that old one.
	if !a.store.KeepSearch && len(a.rows) > 0 {
		a.selected = 0
		a.ensureVisible = true
	}
	// The panel comes up under a pointer resting wherever it was: the row
	// that lands under it was not pointed at, and choosing it would have ⏎
	// copy something other than the newest copy. The pointer chooses again
	// once it moves, as after the keys moved the choice.
	a.frozen = true
	a.kbdMoved = true
	a.hoverStale = true
	a.hideCard()
}

// resetSearch lets go of what narrowed the list, as the panel opens: the query,
// the kind and the app, and the choice goes back to the first row.
func (a *app) resetSearch() {
	if a.query == "" && a.kind == filterAll && a.fromApp.ID == "" && a.when == whenAll {
		return
	}
	a.query = ""
	a.kind = filterAll
	a.fromApp = Source{}
	a.when = whenAll
	a.selected = 0
	a.ensureVisible = true
}
