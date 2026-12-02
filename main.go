package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

type app struct {
	store         Store
	rows          []Snippet
	query         string
	tab           int // tabHistory or tabSnippets
	selected      int
	ctx           *ui.Context
	path          string
	notice        string
	win           *mygo.Window
	settingsWin   *mygo.Window
	list          ui.ListState
	ensureVisible bool
	lastHoverID   string    // the row the pointer was last seen on
	kbdMoved      bool      // the keys moved the choice since the pointer did
	pending       []func()  // row actions, run once the list is built
	hoverKey      string    // the row the pointer rests on
	hoverSince    time.Time // when it came to rest there
	hoverX        float32   // where the pointer is, in window DIPs, on that row
	hoverY        float32
	pendingRect   ui.Rect            // the row the pointer came to rest on
	cardAnchor    ui.Rect            // the row the card shows, which places it
	frozen        bool               // the rows moved under a still pointer: it chooses nothing until it moves
	hovering      bool               // the pointer is on a row in this frame
	wantFocus     bool               // ⌘F asked for the search field
	opened        bool               // the panel has taken its first frame
	confirmClear  bool               // the clear button asks once before it clears
	write         func(string) error // puts text on the clipboard; nil is MyGo's
	copied        string             // what the last copy wrote, for the tests
	offClipboard  func()
	writeImage    func([]byte) error // puts a PNG on the clipboard; nil is MyGo's
	rowRect       ui.Rect            // the hovered row, in window DIPs
	cardHovered   bool               // the pointer is on the card: it stays
	cardRect      ui.Rect            // where the card is, in window DIPs
	cardItem      Snippet            // what the card shows
	thumbs        map[string]*ui.Bitmap
	pictures      map[string]*ui.Bitmap
	rowsMade      rowsFor // what a.rows were made from
	version       int     // counts the changes to the store, for refreshRows
	pinned        bool    // the panel stays when the pointer clicks elsewhere
	rowCut        bool    // the row being built cut its text short
	hotkeyErr     string  // why the last hotkey did not register
	recording     bool    // the settings wait for a new hotkey
	tray          *mygo.Tray
	winWidth      int // the size the panel was last given by the app
	winHeight     int
	settingsHide  func() // hides the settings window; nil is MyGo's
	inlineThumbs  bool   // make the small copies of pictures as they are copied, as the tests do
	panelWasUp    bool
	keysBack      time.Time
	editing       Snippet // the snippet the panel is editing
	editTitle     string
	editBody      string
	editFocus     bool // the editor's body takes the keys as it opens
	copiedAt      time.Time
	pasteTo       func() error // types the paste; nil is the system's
	ringFn        func()       // plays the copy's sound; nil is the system's
}

// The two lists the panel shows: what was copied, latest first, and what was
// kept, in the order it was kept.
const (
	tabHistory = iota
	tabSnippets
)

// rowsFor is what the rows were made from: refreshRows makes them again
// only when it changed.
type rowsFor struct {
	tab, history, snippets int
	query                  string
	version                int
}

// refreshRows makes the rows again if what they show changed since the last
// frame; a frame where only the pointer moved keeps them.
func (a *app) refreshRows() {
	k := rowsFor{a.tab, len(a.store.History), len(a.store.Snippets), a.query, a.version}
	if k == a.rowsMade {
		return
	}
	a.refresh()
}

func (a *app) refresh() {
	a.rowsMade = rowsFor{a.tab, len(a.store.History), len(a.store.Snippets), a.query, a.version}
	if a.tab == tabSnippets {
		a.rows = matching(a.store.Snippets, a.query)
	} else {
		a.rows = filterSnippets(a.store.History, a.query)
	}
	if len(a.rows) == 0 {
		a.selected = -1
	} else if a.selected >= len(a.rows) {
		a.selected = 0
	}
}

const (
	panelWidth     = 560 // the width the panel is made with
	minPanelWidth  = 420 // the narrowest it lets itself be dragged: narrower and the rows have no room
	minPanelHeight = 164 // the height of an empty panel
	rowHeight      = 46
	maxVisibleRows = 5 // how many rows a panel that sizes itself shows
	maxPanelHeight = 1200
	maxPanelWidth  = 1200
)

// panelHeight is the height a panel that sizes itself takes: its rows, up to
// the five that fit their size, and the header and the footer around them.
func (a *app) panelHeight() int {
	rows := len(a.rows)
	if rows > maxVisibleRows {
		rows = maxVisibleRows
	}
	return minPanelHeight + rows*rowHeight
}

// panelSize is the size the panel takes: the one the user dragged it to, or
// the width it is made with and the height its rows need.
func (a *app) panelSize() (int, int) {
	w, h := a.store.PanelW, a.store.PanelH
	if w <= 0 {
		w = panelWidth
	}
	if h <= 0 {
		h = a.panelHeight()
	}
	return max(w, minPanelWidth), h
}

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
	if a.win == nil {
		return
	}
	a.refresh()
	a.resizePanel()
	a.opened = false // the search field takes the keys again
	w, h := a.panelSize()
	a.setPanelSize(w, h)
	p := mygo.Screen.CursorScreenPoint()
	o := panelPlace(a.store, p, w, h, func(p mygo.Point) mygo.Rectangle {
		return mygo.Screen.DisplayNearestPoint(p).WorkArea
	})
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
	case "mouse":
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

// setHotkey asks the system for the keys of acc in place of the ones in
// place. The new ones are asked for first, so that a refusal leaves the old
// ones working, and keys the app already holds under another name are not
// asked for twice, which the system refuses.
func (a *app) setHotkey(acc string) error {
	old := a.store.hotkey()
	if !mygo.GlobalShortcut.IsRegistered(acc) {
		if err := mygo.GlobalShortcut.Register(acc, a.toggle); err != nil {
			// A registration of ours may still hold the keys under a name of
			// its own: take everything away and ask once more.
			mygo.GlobalShortcut.UnregisterAll()
			if again := mygo.GlobalShortcut.Register(acc, a.toggle); again != nil {
				if e := mygo.GlobalShortcut.Register(old, a.toggle); e != nil {
					log.Printf("hotkey %s: %v", old, e)
				}
				return again
			}
		}
	}
	if normAccel(acc) != normAccel(old) {
		mygo.GlobalShortcut.Unregister(old)
	}
	a.store.Hotkey = storedHotkey(acc)
	return nil
}

// setMaxHistory keeps n copies in the history, dropping the oldest past it.
func (a *app) setMaxHistory(n int) {
	a.store.MaxHistory = n
	if n == defaultMaxHistory {
		a.store.MaxHistory = 0
	}
	trimHistory(&a.store, a.store.maxHistory())
	a.pruneImages()
}

// clearHistory empties the clipboard history, the snippets staying. The
// first click asks, the second clears.
func (a *app) clearHistory() {
	if !a.confirmClear {
		a.confirmClear = true
		a.notice = "再点一次确认清空"
		return
	}
	kept := pinnedOnly(a.store.History)
	n := len(a.store.History) - len(kept)
	a.store.History = kept
	a.confirmClear = false
	a.hideCard()
	a.save()
	a.pruneImages()
	a.refresh()
	a.resizePanel()
	a.notice = fmt.Sprintf("已清空 %d 条历史", n)
	a.invalidate()
}

// save writes the store, after a change to it.
func (a *app) save() {
	a.version++
	if err := saveStore(a.path, a.store); err != nil {
		log.Printf("save: %v", err)
	}
}

func (a *app) invalidate() {
	if a.ctx != nil {
		a.ctx.Invalidate()
	}
}

// later runs fn once the list is built: what a row's buttons do changes the
// rows, which the list is still building when it hears the click.
func (a *app) later(fn func()) { a.pending = append(a.pending, fn) }

func (a *app) flush() {
	if len(a.pending) > 0 {
		a.frozen = true
	}
	for len(a.pending) > 0 {
		fns := a.pending
		a.pending = nil
		for _, fn := range fns {
			fn()
		}
	}
}

// selectID chooses the row showing item id, if one does.
func (a *app) selectID(id string) bool {
	for i, x := range a.rows {
		if x.ID == id {
			a.selected = i
			return true
		}
	}
	return false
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

// copy is the panel's default action: the copy, and the paste the settings ask
// for after it.
func (a *app) copy() {
	a.copyWith(a.store.PasteAfterCopy)
}

// copyWith copies the chosen row, and pastes it into the app the panel was
// opened over when paste says so.
func (a *app) copyWith(paste bool) {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}

	x := a.rows[a.selected]
	text := x.Body
	write := a.write
	if write == nil {
		write = func(s string) error { return mygo.Clipboard.Write(transfer.TextData(s)) }
	}
	if x.Image != "" {
		text = "image:" + x.Image
		write = func(string) error {
			data, err := os.ReadFile(a.imagePath(x.Image))
			if err != nil {
				return err
			}
			if a.writeImage != nil {
				return a.writeImage(data)
			}
			return mygo.Clipboard.WriteImage(data)
		}
	}
	if err := write(text); err != nil {
		a.notice = "复制失败：" + err.Error()
	} else {
		a.copied = text
		a.copiedAt = time.Now()
		a.afterCopy(paste)
	}
	if a.ctx != nil {
		a.ctx.Invalidate()
	}
}

// afterCopy says what a copy does next: the sound the settings ask for, then
// the paste, or the panel left open or put away as its settings say.
func (a *app) afterCopy(paste bool) {
	a.notice = ""
	if a.store.CopySound {
		a.ring()
	}
	if paste {
		if err := a.paste(); err != nil {
			// The copy stands, and the panel stays to say what happened to
			// the paste: a notice on a panel that closed behind the copy
			// would be read by nobody.
			a.notice = "已复制，没粘贴：" + err.Error()
			a.invalidate()
		}
		return
	}
	if a.store.KeepOpen || a.pinned {
		a.notice = "已复制"
		a.invalidate()
		return
	}
	a.hide()
}

// paste puts the panel away and types ⌘V into the app that has the keys again,
// which is the one the panel was opened over.
func (a *app) paste() error {
	if a.pasteTo == nil {
		if err := canPaste(); err != nil {
			return err
		}
	}
	a.hide()
	if a.pasteTo != nil {
		return a.pasteTo()
	}
	return pasteCommandV()
}

// copyEcho is how long after a copy of its own the app takes a change of the
// clipboard to be that copy, and not one the user made elsewhere.
const copyEcho = 500 * time.Millisecond

// ring plays what tells the user a copy was made.
func (a *app) ring() {
	if a.ringFn != nil {
		a.ringFn()
		return
	}
	beep()
}

// recorded rings for a copy taken into the history from elsewhere: the user
// pressed ⌘C in another app, and the app has it now. A copy the app made
// itself rang as it was made, and does not ring twice.
func (a *app) recorded() {
	if !a.store.CopySound || time.Since(a.copiedAt) < copyEcho {
		return
	}
	a.ring()
}

// switchTab shows the other list, its first row chosen.
func (a *app) switchTab(tab int) {
	a.tab = tab
	a.selected = 0
	a.ensureVisible = true
	a.hideCard()
	a.confirmClear = false
	a.refresh()
	a.resizePanel()
	if a.ctx != nil {
		a.ctx.Invalidate()
	}
}

// keepSelected saves the history row chosen among the snippets, so that newer
// copies do not push it out.
func (a *app) keepSelected() {
	if a.tab != tabHistory || a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	// The count on the snippets tab says it was kept: no notice is needed.
	if keepItem(&a.store, a.rows[a.selected], time.Now()) {
		a.save()
	}
	if a.ctx != nil {
		a.ctx.Invalidate()
	}
}

// removeSelected deletes the chosen row, from the history or the snippets.
func (a *app) removeSelected() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	a.remove(a.rows[a.selected].ID)
}

// remove deletes item id from the list showing, the choice staying in place.
func (a *app) remove(id string) {
	if a.tab == tabSnippets {
		a.store.Snippets = removeID(a.store.Snippets, id)
	} else {
		a.store.History = removeID(a.store.History, id)
	}
	a.save()
	a.pruneImages()
	a.hideCard()
	a.lastHoverID = ""
	a.refresh()
	if a.selected >= len(a.rows) {
		a.selected = len(a.rows) - 1
	}
	a.resizePanel()
	a.invalidate()
}

// togglePin pins history item id to the top, or unpins it.
func (a *app) togglePin(id string) {
	if a.tab != tabHistory {
		return
	}
	for i := range a.store.History {
		if a.store.History[i].ID == id {
			a.store.History[i].Pinned = !a.store.History[i].Pinned
		}
	}
	a.save()
	a.refresh()
	a.selectID(id)
	a.ensureVisible = true
	a.invalidate()
}

// moveSnippet moves the chosen snippet d places, while the whole list shows:
// a filtered list has no order of its own to change.
func (a *app) moveSnippet(d int) {
	if a.tab != tabSnippets || a.query != "" || a.selected < 0 {
		return
	}
	to := a.selected + d
	if to < 0 || to >= len(a.store.Snippets) {
		return
	}
	xs := a.store.Snippets
	xs[a.selected], xs[to] = xs[to], xs[a.selected]
	a.selected = to
	a.ensureVisible = true
	a.save()
	a.refresh()
	a.invalidate()
}

// reorder moves the snippets at rows to before row to, as a drag drops them.
func (a *app) reorder(rows []int, to int) {
	if a.tab != tabSnippets || a.query != "" || len(rows) == 0 {
		return
	}
	id := a.store.Snippets[rows[0]].ID
	a.store.Snippets = moveRows(a.store.Snippets, rows, to)
	a.save()
	a.refresh()
	a.selectID(id)
	a.invalidate()
}

// defaultHoverDelay is how long the pointer rests on a row before its card
// shows, unless the settings say otherwise.
const defaultHoverDelay = 300 * time.Millisecond

// hoverDelay is the wait before a preview shows; negative: no preview.
func (a *app) hoverDelay() time.Duration {
	switch ms := a.store.HoverDelayMs; {
	case ms < 0:
		return -1
	case ms == 0:
		return defaultHoverDelay
	default:
		return time.Duration(ms) * time.Millisecond
	}
}

func (a *app) view(c *ui.Context) {
	a.ctx = c
	a.refreshRows()
	t := c.Theme()
	// The keys are asked at the window's level: the search field takes the
	// arrows and Escape for itself, and would leave them unhandled. They are
	// only this window's while the settings or the editor are not in front of
	// it: a visible window hears a key that is not meant for it.
	editing := a.editing.ID != ""
	keys := a.panelKeys() && !editing
	if keys && !editing && (c.Shortcut(0, ui.KeyEscape) || c.Shortcut(ui.Cmd, ui.KeyW)) {
		a.hide()
	}
	// ⌘1…⌘9 choose the row of that number.
	for n, k := range digitKeys {
		if keys && !editing && c.Shortcut(ui.Cmd, k) && n < len(a.rows) {
			if a.selected == n {
				// ⌘ and the number of the chosen row copy it, as Enter does.
				a.later(a.copy)
				continue
			}
			a.selected = n
			a.ensureVisible = true
			a.kbdMoved = true
			a.hideCard()
		}
	}
	if keys && c.Shortcut(ui.Cmd, ui.KeyR) && a.selected >= 0 && a.selected < len(a.rows) && a.tab == tabSnippets {
		x := a.rows[a.selected]
		a.later(func() { a.openEditor(x) })
	}
	// ⌘E edits the chosen snippet's title and text, in the panel itself.
	if keys && a.tab == tabSnippets && c.Shortcut(ui.Cmd, ui.KeyE) && a.selected >= 0 && a.selected < len(a.rows) {
		x := a.rows[a.selected]
		a.later(func() { a.openEditor(x) })
	}
	if keys && c.Shortcut(ui.Cmd, ui.KeyF) {
		a.wantFocus = true
	}
	// ⌘↩ does the other of what Enter does: the copy is the app's default
	// action, pasting the one the settings may ask for.
	// A key held down asks again every frame: ⌘↩ is one copy.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyEnter) && time.Since(a.copiedAt) > 250*time.Millisecond {
		a.copyWith(!a.store.PasteAfterCopy)
	}
	if keys && !editing && c.Shortcut(0, ui.KeyDown) {
		a.move(1)
	}
	if keys && !editing && c.Shortcut(0, ui.KeyUp) {
		a.move(-1)
	}
	if keys && !editing && (c.Shortcut(0, ui.KeyTab) || c.Shortcut(ui.Shift, ui.KeyTab)) {
		a.switchTab(1 - a.tab)
	}
	if keys && c.Shortcut(ui.Cmd, ui.KeyS) {
		a.keepSelected()
	}
	// ⌘D deletes the chosen row: the search field keeps every Backspace for
	// itself, ⌘⌫ included, so a letter it lets through does it.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyD) {
		a.removeSelected()
	}
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyP) && a.selected >= 0 && a.selected < len(a.rows) {
		a.togglePin(a.rows[a.selected].ID)
	}
	// ⌘[ and ⌘] move the chosen snippet: the search field keeps the arrows
	// with a modifier, as ⌥↑, for its caret.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyBracketLeft) {
		a.moveSnippet(-1)
	}
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyBracketRight) {
		a.moveSnippet(1)
	}
	a.flush()
	if a.editing.ID != "" {
		// The panel becomes the editor, its rows waiting behind it.
		a.editorKeys(c)
		if a.editing.ID != "" {
			ui.Column(c).Fill().Padding(14).Gap(8).Children(func() { a.editorView(c) })
		}
		return
	}
	var f ui.Element
	// The whole panel moves it, wherever nothing else takes the press:
	// its margins, the header and the bottom bar, between their controls.
	// A double click there does nothing, the panel having one size.
	panel := ui.Column(c).Fill().Padding(14).Gap(8).DragWindow()
	panel.WindowDoubleClicked()
	panel.Children(func() {
		ui.Row(c).Gap(10).Children(func() {
			// The panel has no title bar: its title moves it.
			ui.Text(c, "ClipDeck").FontSize(20).Bold()
			// These are click targets, not a focusable segmented control: arrow
			// keys must remain list navigation keys.
			ui.Text(c, fmt.Sprintf("历史 %d", len(a.store.History))).
				TextColor(func() ui.Color {
					if a.tab == tabHistory {
						return t.Accent
					}
					return t.TextMuted
				}()).
				OnClick(func() { a.switchTab(tabHistory) })
			ui.Text(c, fmt.Sprintf("片段 %d", len(a.store.Snippets))).
				TextColor(func() ui.Color {
					if a.tab == tabSnippets {
						return t.Accent
					}
					return t.TextMuted
				}()).
				OnClick(func() { a.switchTab(tabSnippets) })
			ui.Spacer(c).Grow(1).Height(28)
			f = ui.SearchField(c, &a.query).Width(190).Label("搜索剪贴板")
			if f.Changed() {
				a.refresh()
				a.resizePanel()
				c.Invalidate()
			}
			pinLabel, pinTint := "钉住：点别处不收起", t.TextMuted
			if a.pinned {
				pinLabel, pinTint = "取消钉住", t.Accent
			}
			a.rowAction(c, pinIcon, pinLabel, t.Accent, pinTint, a.togglePinned)
		})
		// The search field takes the keys as the panel opens, and again when
		// ⌘F asks for it.
		if a.wantFocus || !a.opened {
			f.Focus()
			a.wantFocus = false
			a.opened = true
		}
		if f.Submitted() {
			a.copy()
		}
		a.hovering = false
		var hovered Snippet
		var hoveredOK bool
		if len(a.rows) == 0 {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Text(c, a.emptyText()).TextColor(t.TextMuted)
			})
		}
		a.list.Reorder = nil
		if a.tab == tabSnippets && a.query == "" {
			a.list.Reorder = func(rows []int, to int) { a.later(func() { a.reorder(rows, to) }) }
		}
		var hoveredWants bool
		list := ui.List(c, &a.list, len(a.rows), func(i int) {
			x := a.rows[i]
			a.rowCut = false
			id := x.ID
			// Every row has the same height, whatever it shows, and its end
			// keeps the same width: choosing a row, as the pointer does,
			// never moves the rows or their text.
			row := ui.Row(c).Key(x.ID).Height(rowHeight-4).Padding(0, 12, 0, 8).Gap(8).AlignItems(ui.Center).Radius(6).Background(func() ui.Color {
				if i == a.selected {
					return t.Accent.Alpha(.14)
				}
				return ui.Color{}
			}()).Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond}).
				Children(func() {
					// The number ⌘ and it choose the row by.
					// Every row is numbered; ⌘1…⌘9 reach the first nine.
					ui.Text(c, fmt.Sprint(i+1)).FontSize(11).TextColor(t.TextMuted).Width(20).Shrink(0)
					ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						if x.Image != "" {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								if b := a.thumb(x.Image); b != nil {
									ui.Image(c, b).Size(48, 30).Fit(ui.Contain).Radius(4).Shrink(0)
								}
								title := imageLabel(x)
								if a.tab == tabSnippets && x.Title != "" {
									title = x.Title
								}
								ui.Text(c, title).MaxLines(1)
							})
							return
						}
						if a.tab == tabHistory {
							// A copy has no title of its own: its text is what
							// tells it apart.
							a.rowCut = ui.Text(c, rowLine(x.Body)).MaxLines(1).Truncated()
							if n := strings.Count(strings.TrimSpace(x.Body), "\n"); n > 0 {
								ui.Text(c, fmt.Sprintf("%d 行", n+1)).FontSize(11).TextColor(t.TextMuted)
							}
							return
						}
						ui.Text(c, x.Title).Bold().MaxLines(1)
						a.rowCut = ui.Text(c, rowLine(x.Body)).TextColor(t.TextMuted).MaxLines(1).Truncated()
					})
					chosen := i == a.selected
					ui.Row(c).Gap(2).Width(actionsWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
						if a.tab == tabHistory {
							if x.Pinned && !chosen {
								ui.Icon(c, pinIcon).Size(13, 13).TextColor(t.Accent).Label("已置顶")
							}
							if !chosen {
								ui.Text(c, ago(time.Since(x.Updated))).FontSize(11).TextColor(t.TextMuted)
							}
						} else if !chosen {
							ui.Text(c, ago(time.Since(x.Updated))).FontSize(11).TextColor(t.TextMuted)
						}
						// The chosen row shows what can be done to it, in the place
						// of its details.
						if chosen && a.tab == tabHistory {
							pinLabel, pinTint := "置顶（⌘P）", t.TextMuted
							if x.Pinned {
								pinLabel, pinTint = "取消置顶（⌘P）", t.Accent
							}
							a.rowAction(c, pinIcon, pinLabel, t.Accent, pinTint, func() { a.later(func() { a.togglePin(id) }) })
							a.rowAction(c, trashIcon, "删除（⌘D）", t.Danger, t.TextMuted, func() { a.later(func() { a.remove(id) }) })
						}
						if chosen && a.tab == tabSnippets {
							if a.query == "" {
								if i > 0 {
									a.rowAction(c, upIcon, "上移（⌘[）", t.Accent, t.TextMuted, func() { a.later(func() { a.selectID(id); a.moveSnippet(-1) }) })
								}
								if i < len(a.rows)-1 {
									a.rowAction(c, downIcon, "下移（⌘]）", t.Accent, t.TextMuted, func() { a.later(func() { a.selectID(id); a.moveSnippet(1) }) })
								}
							}
							a.rowAction(c, penIcon, "编辑（⌘E）", t.Accent, t.TextMuted, func() {
								a.later(func() { a.selectID(id); a.openEditor(a.rows[a.selected]) })
							})
							a.rowAction(c, trashIcon, "删除（⌘D）", t.Danger, t.TextMuted, func() { a.later(func() { a.remove(id) }) })
						}
					})
				})
			{
				double, single := row.DoubleClicked(), row.Clicked()
				switch {
				case a.store.CopyOnDouble && double:
					a.later(func() { a.selectID(id); a.copy() })
				case single:
					a.selected = i
					if !a.store.CopyOnDouble {
						a.later(func() { a.selectID(id); a.copy() })
					}
				}
			}
			if a.ensureVisible && i == a.selected {
				row.ScrollIntoView()
			}
			// The card covers rows of its own, on their right: the pointer on
			// it is not on the row under it, which must not take the choice.
			if row.Hovered() && !a.cardHovered && !a.pointerOn(a.cardRect) {
				px, py, _ := row.PointerPosition()
				wx, wy := row.LocalToWindow(px, py)
				if a.frozen && (wx != a.hoverX || wy != a.hoverY) {
					a.frozen = false
				}
				a.hoverX, a.hoverY = wx, wy
				if a.frozen {
					// The list changed under a still pointer (a pin, a
					// delete, a move): the row it now rests on was not chosen.
					a.lastHoverID = x.ID
				}
				// Entering a different row is a genuine pointer move. It selects
				// the row again after keyboard navigation and re-enables preview.
				if x.ID != a.lastHoverID {
					a.lastHoverID = x.ID
					a.kbdMoved = false
					a.selected = i
				}
				if !a.kbdMoved {
					hovered, hoveredOK, a.hovering = x, true, true
					hoveredWants = needsPreview(x, a.rowCut)
					a.rowRect = row.Bounds()
				}
			}
		}).ItemKey(func(i int) any { return a.rows[i].ID }).Fill()
		a.ensureVisible = false
		_ = list
		if len(a.pending) > 0 {
			a.flush()
			c.Invalidate()
		}
		// A window does not hear that the pointer left it, so a row can stay
		// hovered while the pointer is elsewhere: the desktop's own position
		// says when it is really on the panel.
		switch {
		case a.hoverDelay() < 0 || !a.pointerInside() || a.kbdMoved:
			a.hideCard()
		case a.cardHovered && a.cardItem.ID != "":
			// The pointer went onto the card: it stays, to be read and
			// scrolled, until the pointer leaves it.
			a.drawCard(c)
		case hoveredOK:
			a.hoverCard(c, hovered, hoveredWants)
		case a.cardItem.ID != "":
			// Off the rows, the card stays only while the pointer is on it.
			a.drawCard(c)
			if !a.cardHovered {
				a.hideCard()
				c.Invalidate() // a frame without it lets it fade out
			}
		default:
			a.hideCard()
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			a.rowAction(c, gearIcon, "设置（⌘,）", t.Accent, t.TextMuted, a.openSettings)
			ui.Spacer(c).Grow(1)
			hint := a.notice
			if hint == "" {
				// What Enter does is the settings' choice; the other one is a
				// key away, and the hint says both.
				if a.store.PasteAfterCopy {
					hint = "⏎ 粘贴 · ⌘⏎ 只复制"
				} else {
					hint = "⏎ 复制 · ⌘⏎ 复制并粘贴"
				}
				if a.tab == tabHistory {
					hint += " · ⌘S 收藏 · ⌘P 置顶 · ⌘D 删除"
				} else {
					hint += " · ⌘E 编辑 · ⌘[ ⌘] 排序 · ⌘D 删除"
				}
			}
			ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
		})
	})
}

// rowAction is a quiet icon button at the end of the chosen row: muted, and
// tinted under the pointer.
func (a *app) rowAction(c *ui.Context, icon *ui.SVG, label string, tint, rest ui.Color, fn func()) {
	b := ui.Box(c).Size(24, 24).Radius(6).Center().KeepFocus().Label(label).Tooltip(label)
	color := rest
	if b.Hovered() {
		b.Background(tint.Alpha(0.12))
		color = tint
	}
	b.Children(func() { ui.Icon(c, icon).Size(14, 14).TextColor(color) })
	if b.Clicked() {
		fn()
	}
}

var upIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5"/><path d="m5 12 7-7 7 7"/></svg>`))

var downIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))

// digitKeys are ⌘1…⌘9's keys, the rows they choose in order.
var digitKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}

// actionsWidth is the end of a row: its details, or the chosen row's
// buttons, four at most.
const actionsWidth = 4*24 + 3*2

var penIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`))

var pinIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 10.8V4h6v6.8l3 3.2v2H6v-2Z"/></svg>`))

var gearIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z"/></svg>`))

var trashIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/></svg>`))

// The choices of the preview delay, in the settings, and what they keep.
var (
	delayLabels = []string{"关闭", "0.3 秒", "0.5 秒", "1 秒"}
	delayValues = []int{-1, 300, 500, 1000}
)

func (a *app) delayChoice() int {
	ms := a.store.HoverDelayMs
	if ms == 0 {
		ms = int(defaultHoverDelay / time.Millisecond)
	}
	for i, v := range delayValues {
		if v == ms {
			return i
		}
	}
	return 1
}

// settingsChanged keeps the settings and shows them on the panel.
func (a *app) settingsChanged() {
	a.save()
	a.refresh()
	a.syncMenuBar()
	a.invalidate()
}

// settingsEscape takes Escape and ⌘W: Escape puts a waiting recording away
// and leaves the window open, as it cancels rather than closes; anywhere else
// it closes the settings, as does ⌘W.
func (a *app) settingsEscape(c *ui.Context) {
	if a.recording {
		// The keys of a recording are its own: none of them closes anything.
		if c.Shortcut(0, ui.KeyEscape) {
			a.cancelRecording()
		}
		return
	}
	if c.Shortcut(0, ui.KeyEscape) || c.Shortcut(ui.Cmd, ui.KeyW) {
		a.closeSettings()
	}
}

// closeSettings hides the settings window, the recording going with it, and
// brings the panel back where it was, which is where the user goes next.
func (a *app) closeSettings() {
	a.recording = false
	a.confirmClear = false
	a.keysBack = time.Now().Add(keysQuiet)
	if a.settingsHide != nil {
		a.settingsHide()
	} else if a.settingsWin != nil {
		a.settingsWin.Hide()
	}
	if a.panelWasUp {
		a.panelWasUp = false
		a.resumePanel()
	}
}

// resumePanel shows the panel where it was, as the window over it closes,
// with the search field taking the keys again.
func (a *app) resumePanel() {
	if a.win == nil || a.win.IsDestroyed() {
		return
	}
	a.opened = false
	a.win.Show()
	a.win.Focus()
	a.wantFocus = true
}

// settingsView is the settings window: grouped rows, each a label with its
// explanation on the left and its control on the right, as macOS settings.
func (a *app) settingsView(c *ui.Context) {
	t := c.Theme()
	a.settingsEscape(c)
	group := func(title string, rows func()) {
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, title).FontSize(11).Bold().TextColor(t.TextMuted).Padding(0, 4)
			ui.Column(c).Radius(10).Background(t.Surface).Border(1, t.Border).Children(rows)
		})
	}
	first := true
	item := func(label, detail string, control func()) {
		if !first {
			ui.Divider(c).Margin(0, 12)
		}
		first = false
		ui.Row(c).Padding(10, 14).Gap(16).AlignItems(ui.Center).Children(func() {
			// The words take what the control leaves: a control whose text is
			// cut for want of room shows "…" where its label should be.
			ui.Column(c).Gap(2).Basis(0).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, label).FontSize(13)
				if detail != "" {
					ui.Text(c, detail).FontSize(11).TextColor(t.TextMuted).Shrink(1)
				}
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(control)
		})
	}
	section := func(title string, rows func()) {
		group(title, func() { first = true; rows() })
	}
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).Padding(20, 22).Gap(18).Children(func() {
			section("通用", func() {
				item("唤起快捷键", a.hotkeyDetail(), func() { a.hotkeyControl(c) })
				if a.win != nil {
					item("登录时启动", "开机后 ClipDeck 在后台运行，随时可唤起", func() {
						on := mygo.App.OpenAtLogin()
						if ui.Switch(c, &on).Label("登录时启动").Changed() {
							if err := mygo.App.SetOpenAtLogin(on); err != nil {
								a.notice = "设置登录启动失败：" + err.Error()
							}
						}
					})
				}
				item("出现在菜单栏", "菜单栏的图标随时能打开面板；关掉后只能用快捷键", func() {
					on := a.store.menuBar()
					if ui.Switch(c, &on).Label("出现在菜单栏").Changed() {
						a.store.HideMenuBar = !on
						a.syncMenuBar()
						a.settingsChanged()
					}
				})
			})
			section("历史", func() {
				item("最多保存", "超出后最早的历史被删除，置顶的不算在内", func() {
					labels := make([]string, len(maxHistoryChoices))
					cur := fmt.Sprintf("%d 条", a.store.maxHistory())
					for k, n := range maxHistoryChoices {
						labels[k] = fmt.Sprintf("%d 条", n)
					}
					if ui.Select(c, &cur, labels).Width(110).Label("最多保存").Changed() {
						for k, l := range labels {
							if l == cur {
								a.setMaxHistory(maxHistoryChoices[k])
							}
						}
						a.settingsChanged()
					}
				})
				n := len(a.store.History) - len(pinnedOnly(a.store.History))
				item("清空历史", fmt.Sprintf("删除 %d 条未置顶的历史，置顶的和片段保留", n), func() {
					label := "清空历史"
					if a.confirmClear {
						label = "确认清空"
					}
					// The words of a button are cut when the row runs out of
					// room, which leaves "清空…" in its place: it keeps its width.
					if ui.Button(c, label).MinWidth(92).Shrink(0).Disabled(n == 0).Clicked() {
						a.clearHistory()
					}
				})
			})
			section("复制", func() {
				item("按回车时", "「粘贴到刚才的应用」需要辅助功能权限；粘贴时面板总是收起", func() {
					way := 0
					if a.store.PasteAfterCopy {
						way = 1
					}
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						if ui.Segmented(c, &way, "只复制", "复制并粘贴").Label("按回车时").Changed() {
							a.store.PasteAfterCopy = way == 1
							a.settingsChanged()
						}
						if a.store.PasteAfterCopy {
							if err := canPaste(); err != nil {
								ui.Button(c, "去授权").MinWidth(72).Shrink(0).OnClick(openAccessibilitySettings)
							}
						}
					})
				})
				item("复制音效", "复制时响一下系统的提示音：在别的应用里复制、存进历史时响，在面板里复制也响", func() {
					on := a.store.CopySound
					if ui.Switch(c, &on).Label("复制音效").Changed() {
						a.store.CopySound = on
						a.settingsChanged()
						if on {
							a.ring() // the sound is heard as it is turned on
						}
					}
				})
				item("复制方式", "双击复制时，单击只选中条目", func() {
					way := 0
					if a.store.CopyOnDouble {
						way = 1
					}
					if ui.Segmented(c, &way, "单击", "双击").Label("复制方式").Changed() {
						a.store.CopyOnDouble = way == 1
						a.settingsChanged()
					}
				})
				item("复制后关闭面板", "关闭时，复制完面板自动收起；面板钉住时总是保留", func() {
					closeAfter := !a.store.KeepOpen
					if ui.Switch(c, &closeAfter).Label("复制后关闭面板").Changed() {
						a.store.KeepOpen = !closeAfter
						a.settingsChanged()
					}
				})
			})
			section("面板", func() {
				item("出现位置", "跟随鼠标时面板角落对着指针；上次位置记住你把面板拖到的地方", func() {
					where := positionLabels[0]
					for k, m := range positionModes {
						if m == a.store.PositionMode {
							where = positionLabels[k]
						}
					}
					if ui.Select(c, &where, positionLabels).Width(130).Label("出现位置").Changed() {
						for k, l := range positionLabels {
							if l == where {
								a.store.PositionMode = positionModes[k]
							}
						}
						a.settingsChanged()
					}
				})
				item("悬浮预览", "只在内容显示不全时出现：多行文本、过长的一行、图片", func() {
					choice := a.delayChoice()
					if ui.Segmented(c, &choice, delayLabels...).Label("悬浮预览").Changed() {
						a.store.HoverDelayMs = delayValues[choice]
						a.settingsChanged()
					}
				})
			})
		})
	})
}

// openSettings shows the settings window, making it anew if it was closed
// for good.
func (a *app) openSettings() {
	if a.settingsWin == nil || a.settingsWin.IsDestroyed() {
		a.newSettingsWindow()
	}
	if a.settingsWin == nil {
		return
	}
	a.confirmClear = false
	// The panel floats above every other window, the settings included: it
	// goes while the settings show, so that they can be read and moved, and
	// comes back as they close.
	a.panelWasUp = a.win != nil && !a.win.IsDestroyed() && a.win.IsVisible()
	if a.panelWasUp {
		a.hide()
	}
	a.settingsWin.Show()
	a.settingsWin.Focus()
}

func (a *app) newSettingsWindow() {
	if a.win == nil {
		return // under go test there are no windows
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "ClipDeck 设置",
		// Wide enough that every row fits its label, its explanation and its
		// control: a control cut short shows "…" where its words should be.
		Width: 620, Height: 620, MinWidth: 560, MinHeight: 420,
		Hidden: true, Content: ui.View(a.settingsView),
	})
	// Closing the window hides it, so that the settings open again.
	w.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		a.closeSettings()
	})
	a.settingsWin = w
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
	a.notice = ""
	a.ensureVisible = true
	a.kbdMoved = true
	a.hideCard()
}

func main() {
	mygo.App.SetName("ClipDeck")
	dir, e := mygo.App.Path(mygo.PathUserData)
	if e != nil {
		log.Fatal(e)
	}
	a := &app{store: loadStore(dir + "/snippets.json"), selected: 0, path: dir + "/snippets.json"}
	a.refresh()
	mygo.App.WhenReady(func() {
		a.ensurePanel()
		a.newSettingsWindow()
		a.syncMenuBar()
		// The default menu's View menu takes ⌘R for Reload: this menu keeps
		// the app and Edit menus, and the settings, for ⌘,.
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Label: "ClipDeck", Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				mygo.Separator(),
				{Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			}},
			{Role: mygo.RoleEditMenu},
			{Role: mygo.RoleWindowMenu},
		}))
		a.offClipboard = mygo.Clipboard.OnChanged(func() {
			text := strings.TrimSpace(mygo.Clipboard.ReadText())
			changed := false
			if text != "" {
				changed = addHistory(&a.store, text, a.store.maxHistory())
			} else if name, w, h, ok := a.saveImage(mygo.Clipboard.ReadImage()); ok {
				changed = addImageHistory(&a.store, name, w, h, a.store.maxHistory())
			}
			if changed {
				a.pruneImages()
				a.save()
				a.refresh()
				a.recorded()
				if a.ctx != nil {
					a.ctx.Invalidate()
				}
			}
		})
		if e := mygo.GlobalShortcut.Register(a.store.hotkey(), a.toggle); e != nil {
			// The keys may still be a quitting instance's a moment: the
			// settings offer to try again, and the menu bar opens the panel.
			a.hotkeyErr = e.Error()
			log.Printf("hotkey: %v", e)
		}
	})
	mygo.App.OnWillQuit(func(_ *mygo.QuitEvent) {
		if a.offClipboard != nil {
			a.offClipboard()
		}
		mygo.GlobalShortcut.UnregisterAll()
		a.save()
	})
	mygo.App.Run()
}

// hoverCard shows the whole of the row the pointer rests on, in a card at
// the right of the panel, next to the row and never on it: above it where
// there is room, below it otherwise. Where it is depends on the row alone,
// not on where the pointer is on it, so it does not move as the pointer does.
// Once shown, it stays while the pointer crosses other rows on its way to
// it, until one of them is rested on as long; on the card it stays, to be
// read and scrolled.
//
// A row whose text shows whole, as most copies are short, has nothing more
// to show: resting on it puts the card away instead (wants false).
func (a *app) hoverCard(c *ui.Context, x Snippet, wants bool) {
	now := c.Now()
	if x.ID != a.hoverKey {
		a.hoverKey, a.hoverSince = x.ID, now
		a.pendingRect = a.rowRect
	}
	if a.cardItem.ID != "" && x.ID != a.cardItem.ID {
		// The pointer went to another row: what the card shows is not what
		// the panel is pointing at any more, and the next preview waits for
		// its own delay.
		a.cardItem, a.cardHovered, a.cardRect = Snippet{}, false, ui.Rect{}
	}
	if wait := a.hoverDelay() - now.Sub(a.hoverSince); wait > 0 {
		c.After(wait)
		return
	} else if !wants {
		a.cardItem, a.cardHovered = Snippet{}, false
		return
	} else if a.cardItem.ID != x.ID || a.cardAnchor != a.pendingRect {
		a.cardItem, a.cardAnchor = x, a.pendingRect
	}
	a.drawCard(c)
}

// needsPreview reports whether the card has more to show than the row:
// a picture, text of several lines, or a line the row cut short.
func needsPreview(x Snippet, cut bool) bool {
	return x.Image != "" || cut || strings.Contains(strings.TrimSpace(x.Body), "\n")
}

// hideCard puts the hover card away.
func (a *app) hideCard() {
	a.hoverKey, a.cardHovered = "", false
	a.cardItem = Snippet{}
	// The big picture of the card is up to 4 MB decoded: it goes with it.
	a.pictures = nil
}

func (a *app) drawCard(c *ui.Context) {
	x, r := a.cardItem, a.cardAnchor
	t := c.Theme()
	w, h := c.Size()
	const cardW, gap, margin = float32(340), float32(2), float32(8)
	left := w - cardW - margin
	above, below := r.Y-gap-margin, h-(r.Y+r.H)-gap-margin
	fromBottom := above >= below
	slide := float32(6)
	if !fromBottom {
		slide = -6
	}
	ui.Overlay(c, func() {
		card := ui.Column(c.Key("hover-" + x.ID)).Absolute().Left(left).Width(cardW)
		if fromBottom {
			card = card.Bottom(h - r.Y + gap).MaxHeight(above)
		} else {
			card = card.Top(r.Y + r.H + gap).MaxHeight(below)
		}
		card.Padding(12, 14).Gap(6).Radius(10).
			Background(t.Surface).Border(1, t.Border).
			Shadow(0, 6, 22, 0, ui.RGBA(0, 0, 0, 0.18)).
			AttachedOrigin().
			Transition(ui.ElementTransition{
				Duration: 150 * time.Millisecond, ExitDuration: 100 * time.Millisecond,
				Enter: &ui.Motion{Y: slide, Scale: 0.98},
				Exit:  &ui.Motion{Y: slide, Scale: 0.98},
			}).
			Children(func() {
				ui.Row(c).Gap(8).Shrink(0).Children(func() {
					title, size := x.Title, fmt.Sprintf("%d 字", len([]rune(x.Body)))
					if x.Image != "" {
						title, size = "图片", fmt.Sprintf("%d×%d", x.W, x.H)
					}
					ui.Text(c, title).FontSize(11).TextColor(t.TextMuted).MaxLines(1).Grow(1)
					ui.Text(c, size).FontSize(11).TextColor(t.TextMuted)
				})
				ui.Scroll(c).Shrink(1).Scrollbars(true).Children(func() {
					if x.Image != "" {
						if b := a.picture(x.Image); b != nil {
							ui.Image(c, b).Width(cardW - 28).Fit(ui.Contain)
						}
						return
					}
					body, cut := previewText(x.Body)
					ui.Text(c, body).FontSize(12.5).LineHeight(1.4).Selectable()
					if cut {
						ui.Text(c, "…… 预览只显示开头，复制后可得到全文").FontSize(11).TextColor(t.TextMuted)
					}
				})
			})
		a.cardHovered = card.Hovered()
		a.cardRect = card.Bounds()
		if !a.cardHovered {
			// The pointer may be over the card a frame before it says so: the
			// bounds answer now, where the hover lags behind a frame.
			a.cardHovered = a.pointerOn(a.cardRect)
		}
	})
}

// pointerOn says whether the pointer is over r, a rectangle of the panel.
func (a *app) pointerOn(r ui.Rect) bool {
	if a.win == nil || r.W <= 0 || r.H <= 0 {
		return false
	}
	b := a.win.Bounds()
	p := mygo.Screen.CursorScreenPoint()
	x, y := float32(p.X-b.X), float32(p.Y-b.Y)
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// imagePath is where the picture file name is kept.
// emptyText says why the list is empty.
func (a *app) emptyText() string {
	switch {
	case a.query != "":
		return "没有匹配的条目"
	case a.tab == tabSnippets:
		return "还没有片段：在历史里选中一条，按 ⌘S 收藏"
	}
	return "复制点什么，它会出现在这里"
}

// ago says how long ago, as a row's corner shows it.
func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	}
	return fmt.Sprintf("%d 天前", int(d.Hours()/24))
}

// rowLine is the start of a text folded onto one line, as a row shows it:
// a row shows one line, and laying out a whole long copy, a log of
// megabytes, to show its start would take the frame.
func rowLine(s string) string { return oneLine(head(s, 400)) }

// previewMax is as much of a text as the card lays out.
const previewMax = 20000

// previewText is the start of a text the card shows, and whether it is cut.
func previewText(s string) (string, bool) {
	h := head(s, previewMax)
	return h, len(h) < len(s)
}

// head is at most the first n bytes of s, cut between runes.
func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// oneLine folds a text onto one line for a row.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// openAccessibilitySettings takes the user to where the system's Accessibility
// permission is given, which pasting into another app is not allowed without.
func openAccessibilitySettings() {
	mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility")
}
