package main

import (
	"log"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

type app struct {
	store         Store
	rows          []Snippet
	query         string
	tab           int          // tabHistory or tabSnippets
	kind          int          // filterAll, filterText or filterImages
	bothKinds     bool         // the list holds text and pictures both, so the filter says something
	found         string       // how many rows the search found, when it found any
	modifiers     ui.Modifiers // the modifier keys held as this frame was drawn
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
	wasChosen     int     // the row chosen when the last frame was built
	chosenLast    int     // the choice this frame leaves for the next
	rowCut        bool    // the row being built cut its text short
	hotkeyErr     string  // why the last hotkey did not register
	recording     bool    // the settings wait for a new hotkey
	tray          *mygo.Tray
	winWidth      int // the size the panel was last given by the app
	winHeight     int
	settingsHide  func()                                   // hides the settings window; nil is MyGo's
	inlineThumbs  bool                                     // make the small copies of pictures as they are copied, as the tests do
	saveAs        func(title, name string) (string, error) // asks where a backup goes; nil is the system's
	openAs        func(title string) (string, error)       // asks for a backup; nil is the system's
	panelWasUp    bool
	keysBack      time.Time
	editing       Snippet // the snippet the panel is editing
	editTitle     string
	editBody      string
	editFocus     bool // the editor's body takes the keys as it opens
	copiedAt      time.Time
	ages          ages     // the rows' ages, as they are said
	rowTexts      []string // the one line each row shows of its copy
	labels        labels   // the words of the panel, said once per language
	rowAges       []string // how old each row is, as said
	agesAt        time.Time
	header        [2]string // the tabs, as they are said
	lineTexts     []string  // how many lines a copy has, by that number
	languagesOnce sync.Once
	languageTags  []string     // the tags of the settings' languages, "" for the system's
	languageNames []string     // their names, in themselves
	chosen        string       // the tag the user chose
	pasteTo       func() error // types the paste; nil is the system's
	ringFn        func()       // plays the copy's sound; nil is the system's
}

func main() {
	mygo.App.SetName("ClipDeck")
	// Updates, checked in the background once a day and offered in a window of
	// native UI, as the rest of the app is.
	mygo.Use(native.Plugin)
	// One ClipDeck at a time. A second launch hands its command line to the
	// first and exits, rather than running beside it: two instances record every
	// copy twice, and each fights the other for the global shortcut, so the
	// shortcut seems to work once in two presses.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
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
				updaterMenuItem(),
				mygo.Separator(),
				{Label: locales.SettingsMenu(), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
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
		// A launch while this one runs is someone asking for the panel.
		mygo.App.OnSecondInstance(func([]string, string) { a.ensurePanel(); a.show() })
		a.offClipboard = mygo.Clipboard.OnChanged(func() {
			// A copy a password manager marked secret is not recorded: it
			// belongs on the clipboard, not in a file of everything copied.
			if concealed() {
				return
			}
			text := mygo.Clipboard.ReadText()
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
