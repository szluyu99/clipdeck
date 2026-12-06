package main

import (
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// app is the whole of ClipDeck while it runs. Its fields are grouped by how
// long they live: what the user keeps, what changes as they use it, what a
// single frame works out, where the windows are, and what the tests put in
// place of the system.
type app struct {
	// Kept: written to the store, and read back at the next launch.
	store Store
	path  string // where the store is written

	// The list: what it shows, and what it is made from.
	rows        []Snippet
	query       string  // the search, as typed
	tab         int     // tabHistory or tabSnippets
	kind        int     // the kind the list is narrowed to, one of filterKinds
	filterKinds []int   // the kinds the filter offers: all, and those the list holds
	selected    int     // the row the keys act on, -1 for none
	version     int     // counts the changes to the store, for refreshRows
	rowsMade    rowsFor // what rows were made from
	pinned      bool    // the panel stays when the pointer clicks elsewhere
	bothKinds   bool    // the list holds more than one kind, so the filter says something
	found       string  // how many rows the search found, when it found any

	// What a frame works out, and the next one may reuse: none of it outlives
	// the panel being open.
	ctx           atomic.Pointer[ui.Context]
	list          ui.ListState
	modifiers     ui.Modifiers // the modifier keys held as this frame was drawn
	ensureVisible bool
	rowCut        bool                  // the row being built cut its text short
	cutRows       map[string]bool       // the rows a frame cut short at their end, by copy: the next frame marks them
	quitting      bool                  // the app is quitting: the settings' window closes rather than hides
	header        [2]string             // the tabs, as they are said
	labels        labels                // the words of the panel, said once per language
	rowShapes     []rowShape            // what each row draws, and what a search marks in it
	filesGone     map[string]bool       // the rows of files moved or deleted since, by ID
	kinds         map[string]kindMemo   // the kind of each copy, by ID, as kindOf worked it out
	titles        titles                // the links' pages asked for their titles
	cardJSON      cardJSON              // the JSON the card shows, laid out
	merge         []string              // the copies chosen to be copied as one, in the order chosen
	settingsQuery string                // what the settings' search is looking for
	top           topCopies             // the copies made most, as the statistics show them
	folders       map[string]bool       // the rows of one folder, by ID
	filesChecked  map[string]bool       // the rows findGoneFiles looked at while the panel is up
	fileIcons     map[string]*ui.Bitmap // the Finder's icons of copied files, by path
	actsBuf       []rowAct              // the chosen row's buttons, kept for the next frame's
	candsBuf      []rowAct              // the buttons it can have, before they are laid out
	snipsBuf      []rowAct              // the snippets' own of them
	buttonsGroup  int                   // the kind of row the settings show the buttons of
	buttonsQuery  string                // the search the kind shown was last chosen for
	buttonsList   ui.ListState          // the settings' list of them
	searchKeys    searchKeys            // the copies' texts as a search compares them, kept between keystrokes
	fromApp       Source                // the app the history is narrowed to; none when ID is empty
	rowAges       []string              // how old each row is, as said
	ages          ages                  // the rows' ages, worked out
	agesAt        time.Time             // when the ages were said
	lineTexts     []string              // how many lines a copy has, by that number
	thumbs        map[string]*ui.Bitmap // the small copies of pictures, by name
	thumbOrder    []string              // the same, the one drawn longest ago first
	thumbsMaking  thumbsMaking          // the small copies being made beside the frame
	pictures      map[string]*ui.Bitmap // the whole ones, by name
	sourceIcons   map[string]*ui.Bitmap // the applications' icons, by bundle id
	chosenLast    int                   // the choice this frame leaves for the next
	hovering      bool                  // the pointer is on a row in this frame
	hoverKey      string                // the row the pointer rests on
	hoverSince    time.Time             // when it came to rest there
	hoverX        float32               // where the pointer is, in window DIPs, on that row
	hoverY        float32
	pendingRect   ui.Rect    // the row the pointer came to rest on
	cardAnchor    ui.Rect    // the row the card shows, which places it
	cardHovered   bool       // the pointer is on the card: it stays
	cardRect      ui.Rect    // where the card is, in window DIPs
	cardItem      Snippet    // what the card shows
	rowRect       ui.Rect    // the row the pointer is on, in window DIPs
	lastHoverID   string     // the row the pointer was last seen on
	kbdMoved      bool       // the keys moved the choice since the pointer did
	frozen        bool       // the rows moved under a still pointer: it chooses nothing until it moves
	hoverStale    bool       // hoverX and hoverY are from before the panel last opened
	openedPointer mygo.Point // where the pointer was on the screen as the panel opened
	stillOpened   bool       // it has not moved on the screen since
	pending       []func()   // row actions, run once the list is built
	opened        bool       // the panel has taken its first frame
	opens         int        // how many times the panel was called up, keying the frame that comes in
	wantFocus     bool       // ⌘F asked for the search field
	confirmClear  bool       // the clear button asks once before it clears
	editing       Snippet    // the snippet the panel is editing
	editTitle     string
	editBody      string
	editFocus     bool // the editor's body takes the keys as it opens
	editCopy      bool // the editor changes a copy to copy it, not a snippet to keep

	// The store's file, written beside the main thread.
	saves storeWriter
	// The pictures nothing refers to any more, deleted beside it.
	pruner imagePruner

	// The windows and the tray.
	win               *mygo.Window
	settingsWin       *mygo.Window
	tray              *mygo.Tray
	trayIcon          trayIcon // the picture the menu bar shows now
	flashes           int      // the ticks shown, so that a tick's end is its own
	pausedUntil       time.Time
	ignoreNext        bool                        // the next copy made elsewhere is not recorded
	cleared           *cleared                    // what the menu's last clearing took, to put back
	afterFn           func(time.Duration, func()) // the tests' timer; nil waits
	queue             *pasteQueue                 // the rows a ⌘V pastes one by one, while it runs
	keys              shortcutHooks
	winWidth          int // the size the panel was last given by the app
	winHeight         int
	panelWasUp        bool      // the panel was up before the settings took the screen
	recording         bool      // the settings wait for a new hotkey
	hotkeyErr         string    // why the last hotkey did not register
	recordingSnippets bool      // the settings wait for a new snippets hotkey
	snippetsHotkeyErr string    // why the snippets hotkey did not register
	keysBack          time.Time // when the keys may be asked for again
	languagesOnce     sync.Once
	languageTags      []string // the tags of the settings' languages, "" for the system's
	languageNames     []string // their names, in themselves
	chosen            string   // the tag the user chose

	// Said to the user.
	copied     string // what the last copy wrote, for the tests
	echo       echoOf // the last copy the panel changed from its row's text
	spaced     spacedRow
	copiedAt   time.Time
	tabDir     int       // which way the list came in: -1 left, 1 right, 0 not at all
	flashID    string    // the row that says it was copied, while the mark is due
	flashAt    time.Time // the frame that first showed it, by the frame's clock
	flashFresh bool      // the mark was made since the last frame

	// What the tests put in place of the system; nil is the system.
	write                      func(string) error   // puts text on the clipboard
	writeImage                 func([]byte) error   // puts a PNG on the clipboard
	writeFiles                 func([]string) error // puts files on the clipboard
	pasteTo                    func() error         // types the paste
	ringFn                     func()               // plays the copy's sound
	settingsHide               func()               // hides the settings window
	saveAs                     func(title, name string) (string, error)
	openAs                     func(title string) (string, error)
	chooseApp                  func() (string, error)            // the tests' app chosen in the dialog
	caretOf                    func() (mygo.Rectangle, bool)     // the tests' caret; nil asks the app in front
	writeRich                  func(string, richText) error      // the tests' clipboard for formatted text
	recognize                  func([]byte) (pictureText, error) // the tests' reader of text in pictures
	readingPictures, readAgain bool                              // a picture's text is being read; another came meanwhile
	iconOf                     func(path string) []byte          // an application's icon; nil is the system's
	source                     func() Source                     // the app in front; nil asks macOS
	onMain                     func(func())                      // runs on the main thread; nil sends it there
	dockPolicy                 func(show bool)                   // shows or hides the Dock icon; nil is mygo's
	openURL                    func(url string) error            // opens a link in the browser; nil is mygo's
	shell                      fileShell                         // opens, shows and previews files; the zero value is mygo's
	checkUpdates               func()                            // asks for a newer release; nil is the updater's
	undo                       *undoable                         // the row the last delete took, while it can come back
	toasts                     []toastMsg                        // what the panel's next frame says, beneath the rows
	settingsSaid               []toastMsg                        // what the settings' next frame says
	settingsSized              [2]int                            // the size the app last gave the settings window
	inlineThumbs               bool                              // make the small copies of pictures as they are copied
	offClipboard               func()                            // stops hearing the clipboard
	unregisterKeys             func()                            // lets the global shortcuts go; nil is mygo's
	requestAccess              func()                            // asks for the Accessibility permission, in place of the system
	dev                        bool                              // a build of the source, which says so by its name, its store and its icon
}

// devName is what a build of the source calls itself, and the directory it
// keeps its store in, beneath the user's configuration directory.
const devName = "ClipDeck Dev"

// devHotkey is what a build of the source opens its panel with, when it has
// never been given keys of its own: the installed app holds the default ones.
const devHotkey = "CmdOrCtrl+Shift+B"

// devMarker is the file that scripts/dev-app.sh leaves in the bundle of a
// build of the source, beside its icon: what says at every launch, without an
// environment the Finder does not give an app, that this is not the one the
// user installed.
const devMarker = "clipdeck-dev"

// isDevBuild reports whether this is a build of the source rather than the app
// the user installed: one started with CLIPDECK_DEV set, as the dev server
// starts it, or one whose bundle carries the marker that scripts/dev-app.sh
// writes, as the builds made for trying a change do.
func isDevBuild() bool {
	if os.Getenv("CLIPDECK_DEV") != "" {
		return true
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return markedAsDev(exe)
}

// markedAsDev reports whether the bundle that holds exe, at <bundle>/Contents/
// MacOS/exe, carries devMarker in its Resources.
func markedAsDev(exe string) bool {
	// <bundle>/Contents/MacOS/exe → <bundle>/Contents/Resources.
	_, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(exe)), "Resources", devMarker))
	return err == nil
}

// appIdentity is the name the app goes by, and the directory it keeps what it
// copied in: empty for the app the user installed, which has the name and the
// place the system gives it.
//
// A build of the source is another application as far as the system is
// concerned — its name is the key of the single instance lock and the name of
// its menu bar icon — so the two run beside each other, each recording its own
// copies, rather than the build handing its command line to the installed app
// and exiting.
func appIdentity(dev bool) (name, dir string) {
	if !dev {
		return "ClipDeck", ""
	}
	if home, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(home, devName)
	}
	return devName, dir
}

func main() {
	dev := isDevBuild()
	name, keep := appIdentity(dev)
	mygo.App.SetName(name)
	if keep != "" {
		mygo.App.SetPath(mygo.PathUserData, keep)
	}
	// Updates, checked in the background once a day and offered in a window of
	// native UI, as the rest of the app is.
	mygo.Use(native.Plugin)
	// A directory of files to read updates from, in place of the releases, for
	// trying the whole way without publishing one.
	// A development build is told the manifest of the app macOS ships, which is
	// the only one the releases have for the Mac.
	if !useLocalFeed() {
		if src := feedFor(updateTarget()); src != nil {
			mygo.Updater.SetSource(src)
		}
	}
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
	a := &app{store: loadStore(dir + "/snippets.json"), selected: 0, path: dir + "/snippets.json", dev: dev}
	if dev {
		// The system gives a shortcut to one application, so a build of the
		// source that runs beside the installed app cannot have its keys: it
		// starts on keys of its own, which the settings show and change.
		if a.store.Hotkey == "" {
			a.store.Hotkey = devHotkey
		}
	}
	a.refresh()
	mygo.App.WhenReady(func() {
		// The app's place in the Dock is set before the menu bar icon is made:
		// changing it after takes the status item away with the Dock icon, and
		// a hidden Dock then left the app with neither.
		a.syncDock()
		a.ensurePanel()
		a.newSettingsWindow()
		a.syncMenuBar()
		// The pictures of the history are read for their text, after the
		// launch, which they would otherwise slow.
		time.AfterFunc(5*time.Second, func() { a.main(a.readPictures) })
		// The first launch shows the panel, which says how it is called up:
		// an app that starts in the menu bar alone is easily thought not to
		// have started at all.
		if a.store.Welcome {
			a.show()
		}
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
			// The clipboard is read here, at once, so that the copy taken is the
			// one that was announced; what the app in front is called is asked
			// on a goroutine of its own, since asking costs a process and about
			// ten milliseconds, and this is the thread that draws.
			// Files come first: the Finder puts no text of a file on the
			// clipboard, and an app that puts their names there as well means
			// the files, not the names. A picture's file copied in the Finder
			// is the file too, not the icon that comes with it.
			if files, _ := mygo.Clipboard.ReadFiles(); len(files) > 0 {
				a.takeFiles(files)
				return
			}
			text, image := mygo.Clipboard.ReadText(), []byte(nil)
			if text == "" {
				image = mygo.Clipboard.ReadImage()
			} else if rich := readRich(); !rich.empty() {
				a.takeRichCopy(text, rich)
				return
			}
			a.takeCopy(text, image)
		})
		if e := mygo.GlobalShortcut.Register(a.store.hotkey(), a.toggle); e != nil {
			// The keys may still be a quitting instance's a moment: the
			// settings offer to try again, and the menu bar opens the panel.
			a.hotkeyErr = e.Error()
			log.Printf("hotkey: %v", e)
		}
		if acc := a.store.SnippetsHotkey; acc != "" {
			if e := mygo.GlobalShortcut.Register(acc, a.toggleSnippets); e != nil {
				a.snippetsHotkeyErr = e.Error()
				log.Printf("snippets hotkey: %v", e)
			}
		}
	})
	// The windows close as the app quits, the settings' too, which otherwise
	// only hides; a quit another listener cancels leaves them as they were.
	// See quit.go.
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.beforeQuit() })
	mygo.App.OnQuitCanceled(a.quitCanceled)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.willQuit() })
	mygo.App.Run()
}
