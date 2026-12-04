package main

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/szluyu99/clipdeck/locales"
)

// escapeInSettings sends Escape and builds a frame.
func escapeInSettings(tt *ui.Tester) {
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
}

func TestHotkeyRecording(t *testing.T) {
	cases := []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
		ok   bool
	}{
		{ui.Super | ui.Shift, ui.KeyV, "Cmd+Shift+V", true},
		{ui.Ctrl | ui.Alt, ui.KeySpace, "Ctrl+Alt+Space", true},
		{0, ui.KeyF5, "F5", true},
		{ui.Shift, ui.KeyA, "", false},
		{0, ui.KeyA, "", false},
	}
	for _, c := range cases {
		got, ok := accelFor(c.mods, c.key)
		if runtime.GOOS != "darwin" {
			got = strings.Replace(got, "Super", "Cmd", 1)
		}
		if got != c.want || ok != c.ok {
			t.Errorf("accelFor(%v, %v) = %q, %v; want %q, %v", c.mods, c.key, got, ok, c.want, c.ok)
		}
	}
	if runtime.GOOS == "darwin" {
		if got := hotkeyText(defaultHotkey); got != "⌘⇧Space" {
			t.Errorf("hotkeyText = %q", got)
		}
	}
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if err := tt.Click(hotkeyText(a.store.hotkey())); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recording {
		t.Fatalf("clicking the hotkey box does not record")
	}
	tt.Key(ui.Super|ui.Alt, ui.KeyK)
	tt.Frame()
	if a.recording || !strings.HasSuffix(a.store.Hotkey, "+Alt+K") {
		t.Errorf("recorded %q, recording %v", a.store.Hotkey, a.recording)
	}
	if got := loadStore(a.waitStore()); got.Hotkey != a.store.Hotkey {
		t.Errorf("the hotkey was not saved: %q", got.Hotkey)
	}
}

// TestSettingsGroups covers what the settings offer, and that the occupancy
// numbers that were here are gone.

func TestSettingsGroups(t *testing.T) {
	a := testApp(t)
	a.save()
	texts := allSettingsTexts(a)
	for _, s := range []string{locales.RowHotkey(), locales.RowMenuBar(), locales.RowMaxHistory(), locales.RowClearHistory(), locales.RowCopyMode(), locales.RowPanelPlace(), locales.RowPreview()} {
		if !slices.Contains(texts, s) {
			t.Errorf("the settings lack %q", s)
		}
	}
	for _, s := range []string{"内存", "占用", "图片文件", "刷新"} {
		if slices.Contains(texts, s) {
			t.Errorf("the settings still show %q", s)
		}
	}
}

// TestShrinkImage covers the small copy of a picture: its size, its aspect,
// its colors averaged, and its transparency kept.

func TestEscapeCancelsTheRecordingAndKeepsTheWindow(t *testing.T) {
	a := testApp(t)
	closed := false
	a.settingsHide = func() { closed = true }
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if err := tt.Click(hotkeyText(a.store.hotkey())); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recording {
		t.Fatal("clicking the hotkey box does not record")
	}
	escapeInSettings(tt)
	if a.recording {
		t.Error("Escape left the recording waiting for a key")
	}
	if closed {
		t.Error("Escape closed the settings window while a key was being recorded")
	}
	// A second Escape, with nothing recorded, closes the window as before.
	escapeInSettings(tt)
	if !closed {
		t.Error("Escape no longer closes the settings window")
	}
}

// TestResetToDefaultTakesTheKeysBack covers the other half of that bug: back
// to the default shortcut, the panel must answer to it again.

func TestResetToDefaultTakesTheKeysBack(t *testing.T) {
	a := testApp(t)
	a.store.Hotkey = "Cmd+Shift+K"
	a.save()
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if err := tt.Click(locales.RestoreDefault()); err != nil {
		t.Fatalf("no default button: %v (%q)", err, tt.Texts())
	}
	tt.Frame()
	if a.store.Hotkey != "" {
		t.Errorf("the store keeps %q, want the default", a.store.Hotkey)
	}
	if got := loadStore(a.waitStore()); got.Hotkey != "" {
		t.Errorf("the file keeps %q, want the default", got.Hotkey)
	}
	if !tt.HasText(hotkeyText(defaultHotkey)) {
		t.Errorf("the box does not show the default: %q", tt.Texts())
	}
	if tt.HasText(locales.RestoreDefault()) {
		t.Error("the default button stays with the default shortcut")
	}
}

// TestRetryWhenTheKeysAreNotHad covers a shortcut the system took away: the
// settings say so and offer to try again, rather than looking fine.

func TestRetryWhenTheKeysAreNotHad(t *testing.T) {
	a := testApp(t)
	a.hotkeyErr = "被别的应用占着"
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if !tt.HasText(locales.Retry()) {
		t.Errorf("no retry: %q", tt.Texts())
	}
	if !tt.HasText(locales.HotkeyRefused("被别的应用占着")) {
		t.Errorf("the reason is not shown: %q", tt.Texts())
	}
	a.hotkeyErr = ""
	tt.Frame()
	if tt.HasText(locales.Retry()) {
		t.Error("the retry stays with nothing wrong")
	}
}

// TestHotkeyWrittenTwoWaysIsOneShortcut covers the shapes a person's keys
// take: the same keys must read as the same shortcut, or the system is asked
// for it twice and refuses the second.

func TestHotkeyWrittenTwoWaysIsOneShortcut(t *testing.T) {
	same := [][2]string{
		{"CmdOrCtrl+Shift+Space", "Cmd+Shift+Space"},
		{"CmdOrCtrl+Shift+Space", "Shift+Cmd+Space"},
		{"CommandOrControl+Shift+Space", "Command+Shift+Space"},
		{"Ctrl+Alt+K", "Alt+Ctrl+K"},
	}
	for _, c := range same {
		if normAccel(c[0]) != normAccel(c[1]) {
			t.Errorf("normAccel(%q) = %q, normAccel(%q) = %q; want the same",
				c[0], normAccel(c[0]), c[1], normAccel(c[1]))
		}
	}
	if normAccel("Cmd+Shift+K") == normAccel(defaultHotkey) {
		t.Error("the default is read as a shortcut of its own")
	}
	if got := storedHotkey("Cmd+Shift+Space"); got != "" {
		t.Errorf("the default written out is kept as %q, want nothing", got)
	}
	if got := storedHotkey("Cmd+Shift+K"); got != "Cmd+Shift+K" {
		t.Errorf("storedHotkey = %q", got)
	}
}

// TestSettingsControlsKeepTheirWords covers the button whose label was cut
// short to "清空…": its words are whole now, and it is one label of each state.

func TestSettingsControlsKeepTheirWords(t *testing.T) {
	a := testApp(t)
	a.store.SettingsPage = pageHistory
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if !tt.HasText(locales.ClearNow()) {
		t.Fatalf("no clear button: %q", tt.Texts())
	}
	if tt.HasText("清空…") {
		t.Error("the clear button still asks with a cut label")
	}
	// The row's label and its button say the same words: the button is the
	// one at the end of the row.
	r, ok := tt.Find("清空历史")
	if !ok {
		t.Fatalf("no clear row: %q", tt.Texts())
	}
	tt.ClickAt(800-50, r.Y+r.H/2)
	tt.Frame()
	if !a.confirmClear {
		t.Fatalf("the clear button did not take the click: %q", tt.Texts())
	}
	if !tt.HasText(locales.ClearConfirm()) {
		t.Errorf("the second click does not ask to confirm: %q", tt.Texts())
	}
}

// TestMenuBarSetting covers the switch of the menu bar icon, and its default.

func TestMenuBarSetting(t *testing.T) {
	a := testApp(t)
	if !a.store.menuBar() {
		t.Error("the menu bar icon is off by default")
	}
	a.store.HideMenuBar = true
	a.save()
	if got := loadStore(a.waitStore()); !got.HideMenuBar || got.menuBar() {
		t.Errorf("the setting was not kept: %+v", got)
	}
	tt := ui.NewTester(a.settingsView, 800, 900)
	tt.Frame()
	if !tt.HasText(locales.RowMenuBar()) {
		t.Errorf("the settings lack the menu bar row: %q", tt.Texts())
	}
}

// TestEnterCopiesOrPastes covers the two actions the panel offers: Enter does
// what the settings say, and ⌘↩ the other one.

func TestPanelKeysWaitForAWindowToClose(t *testing.T) {
	a := testApp(t)
	if !a.panelKeys() {
		t.Error("the panel takes no keys at all")
	}
	a.keysBack = time.Now().Add(50 * time.Millisecond)
	if a.panelKeys() {
		t.Error("the panel takes the key that closed the window over it")
	}
	a.keysBack = time.Time{}
	if !a.panelKeys() {
		t.Error("the panel never takes the keys again")
	}
}

// TestTheSoundOfACopy covers what rings: a copy taken into the history from
// another app, and a copy made from the panel, each once.

// TestTheNameCanBeTakenOutOfThePanel covers the setting: with the name hidden
// the panel does not draw it, and the search field takes the room it gave up.
func TestTheNameCanBeTakenOutOfThePanel(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	if !tt.HasText("ClipDeck") {
		t.Fatalf("the name is not drawn by default: %q", tt.Texts())
	}
	// Where the rows start is where the search field's line ends: without the
	// name the field is wider by the room the name gave up.
	searchBefore, okBefore := tt.Find(locales.SearchPlaceholder())
	if !okBefore {
		// The field's own label is what a tester finds it by.
		searchBefore, okBefore = tt.Find("搜索剪贴板")
	}

	a.store.HideTitle = true
	a.refresh()
	tt.Frame()
	if tt.HasText("ClipDeck") {
		t.Errorf("the name is drawn with the setting off: %q", tt.Texts())
	}
	if okBefore {
		searchAfter, okAfter := tt.Find("搜索剪贴板")
		if okAfter && searchAfter.W <= searchBefore.W {
			t.Errorf("the field is %0.f wide without the name and %0.f with it",
				searchAfter.W, searchBefore.W)
		}
	}
}

// TestTheSettingsCheckForUpdates covers the button in the settings: it asks the
// updater, as the menu's item does.
func TestTheSettingsCheckForUpdates(t *testing.T) {
	a := testApp(t)
	asked := 0
	a.checkUpdates = func() { asked++ }
	a.store.SettingsPage = pageAbout
	tt := ui.NewTester(a.settingsView, 800, 2000)
	tt.Frame()
	if err := tt.Click(locales.CheckUpdatesButton()); err != nil {
		t.Fatalf("no update button: %v", err)
	}
	tt.Frame()
	if asked != 1 {
		t.Errorf("the updater was asked %d times", asked)
	}
}

// TestTheSnippetsHaveAShortcutOfTheirOwn covers the second hotkey: none until
// given, recorded as the first is, refused when it is the first's keys, and
// cleared; and each hotkey opens its own list.
func TestTheSnippetsHaveAShortcutOfTheirOwn(t *testing.T) {
	a := testApp(t)
	if a.store.SnippetsHotkey != "" {
		t.Fatalf("a snippets hotkey from the start: %q", a.store.SnippetsHotkey)
	}
	tt := ui.NewTester(a.settingsView, 800, 2000)
	tt.Frame()
	if !tt.HasText(locales.HotkeyNone()) {
		t.Errorf("the snippets hotkey does not say it is not set: %q", tt.Texts())
	}
	if err := tt.Click(locales.HotkeyNone()); err != nil {
		t.Fatalf("no snippets hotkey box: %v", err)
	}
	tt.Frame()
	if !a.recordingSnippets || a.recording {
		t.Fatalf("recording: snippets %v, panel %v", a.recordingSnippets, a.recording)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyJ)
	tt.Frame()
	if a.recordingSnippets || !strings.HasSuffix(a.store.SnippetsHotkey, "+Shift+J") {
		t.Errorf("recorded %q, recording %v", a.store.SnippetsHotkey, a.recordingSnippets)
	}

	// The first hotkey's keys are refused for the second.
	before := a.store.SnippetsHotkey
	a.applySlotHotkey(slotSnippets, a.store.hotkey())
	if a.store.SnippetsHotkey != before || a.snippetsHotkeyErr == "" {
		t.Errorf("the panel's keys were taken for the snippets: %q, err %q", a.store.SnippetsHotkey, a.snippetsHotkeyErr)
	}
	a.applySlotHotkey(slotSnippets, "")
	if a.store.SnippetsHotkey != "" {
		t.Errorf("clearing left %q", a.store.SnippetsHotkey)
	}
}

// TestTheSettingsShowTheNewRows covers the rows the settings gained: the lines
// a row draws, the snippets' shortcut, the sound named for all it covers, and
// the longer histories with a limit-free choice.
func TestTheSettingsShowTheNewRows(t *testing.T) {
	a := testApp(t)
	texts := allSettingsTexts(a)
	for _, want := range []string{
		locales.RowRowLines(), locales.RowSnippetsHotkey(), locales.RowCopySound(),
		locales.CountN(2000), locales.KeepDaysAll(), // 最多保存 now shows the default
		locales.LineCount(3), locales.LineCount(5), // 行内显示的选择
	} {
		if !slices.Contains(texts, want) {
			t.Errorf("the settings lack %q", want)
		}
	}
}

// allSettingsTexts are the words of every page of the settings, each page
// drawn in turn.
func allSettingsTexts(a *app) []string {
	var texts []string
	for _, p := range settingsPages {
		a.store.SettingsPage = p
		tt := ui.NewTester(a.settingsView, 800, 2000)
		tt.Frame()
		texts = append(texts, tt.Texts()...)
	}
	return texts
}
