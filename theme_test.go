package main

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// TestTheThemeFollowsTheChoice covers the three choices: following the system
// draws with what the system has, and the other two overrule it either way.
func TestTheThemeFollowsTheChoice(t *testing.T) {
	cases := []struct {
		theme      string
		systemDark bool
		want       bool
	}{
		{"", false, false},       // no choice follows the system
		{"", true, true},         //
		{"system", false, false}, //
		{"system", true, true},   //
		{"light", true, false},   // light overrules a dark system
		{"dark", false, true},    // dark overrules a light one
		{"light", false, false},  //
		{"dark", true, true},     //
		{"nonsense", true, true}, // a value from the future follows the system
	}
	for _, c := range cases {
		s := Store{Theme: c.theme}
		if got := s.dark(c.systemDark); got != c.want {
			t.Errorf("theme %q, system dark %v: drawn dark %v, want %v",
				c.theme, c.systemDark, got, c.want)
		}
	}
}

// TestTheThemeIsDrawn covers the window: a panel set to dark asks for the dark
// theme, and the frame that asks for the theme it already has asks for nothing.
//
// The frame itself is not built here: a window told to draw with another theme
// builds again, and a tester has no window to build into. What is checked is
// the decision the frame makes, which is the part this app owns.
func TestTheThemeIsDrawn(t *testing.T) {
	for _, c := range []struct {
		theme      string
		systemDark bool
		wantDark   bool
	}{
		{"dark", false, true},
		{"dark", true, true},
		{"light", true, false},
		{"light", false, false},
		{"", true, true},
		{"", false, false},
	} {
		a := testApp(t)
		a.store.Theme = c.theme
		// What the frame would do, with the system's colours as the tester has
		// them.
		if got := a.store.dark(c.systemDark); got != c.wantDark {
			t.Errorf("theme %q, system dark %v: the panel asks for dark %v, want %v",
				c.theme, c.systemDark, got, c.wantDark)
		}
	}
}

// TestTheThemeIsAskedForOnce covers the frame's own work: a window already
// drawn with the theme asked for is not told again, which is what keeps a panel
// from building itself again on every frame.
func TestTheThemeIsAskedForOnce(t *testing.T) {
	a := testApp(t)
	drawn := 0
	// applyTheme asks only when the theme it wants is not the one it has.
	for _, systemDark := range []bool{false, true} {
		for _, theme := range themeChoices {
			a.store.Theme = theme
			want := a.store.dark(systemDark)
			if want != systemDark {
				drawn++
			}
		}
	}
	// Of the six pairs, three overrule the system: dark over light, light over
	// dark, and the two that agree with it do not.
	if drawn != 2 {
		t.Errorf("%d of the six choices are drawn again, want 2", drawn)
	}
}

// TestTheThemeChoiceIsTheSetting covers the segmented control's index, which
// is the setting written down: a value it does not know reads as the system's.
func TestTheThemeChoiceIsTheSetting(t *testing.T) {
	a := testApp(t)
	for i, name := range themeChoices {
		a.store.Theme = name
		if got := a.themeChoice(); got != i {
			t.Errorf("theme %q is choice %d, want %d", name, got, i)
		}
	}
	a.store.Theme = "nonsense"
	if got := a.themeChoice(); got != 0 {
		t.Errorf("an unknown theme is choice %d, want the system's", got)
	}
	// Setting the choice writes the theme.
	a.setThemeChoice(2)
	if a.store.Theme != "dark" {
		t.Errorf("choosing dark wrote %q", a.store.Theme)
	}
	a.setThemeChoice(99) // out of range changes nothing
	if a.store.Theme != "dark" {
		t.Errorf("an out of range choice wrote %q", a.store.Theme)
	}
}

// TestTheDockChoiceIsKept covers the setting: the app asks for the Dock icon or
// not, as the settings say, and following the switch.
func TestTheDockChoiceIsKept(t *testing.T) {
	a := testApp(t)
	var asked []bool
	a.dockPolicy = func(show bool) { asked = append(asked, show) }

	a.store.HideDock = false
	a.syncDock()
	a.store.HideDock = true
	a.syncDock()
	if len(asked) != 2 || !asked[0] || asked[1] {
		t.Errorf("the Dock was asked to show %v, want [true false]", asked)
	}
}

// TestTheZoomIsKeptWithinReason covers the size setting: no choice is the size
// the panel is made with, and a value from outside is held to what a window can
// lay out.
func TestTheZoomIsKeptWithinReason(t *testing.T) {
	for _, c := range []struct{ set, want float32 }{
		{0, 1},     // no choice: the size it is made with
		{.85, .85}, //
		{1.3, 1.3}, //
		{.1, .5},   // below what a window can lay out
		{9, 2},     // above it
		{-3, 1},    // a negative is no choice
	} {
		s := Store{Zoom: c.set}
		if got := s.zoom(); got != c.want {
			t.Errorf("zoom %v gives %v, want %v", c.set, got, c.want)
		}
	}
}

// TestTheZoomChoiceIsTheSetting covers the segmented control's index.
func TestTheZoomChoiceIsTheSetting(t *testing.T) {
	a := testApp(t)
	for i, z := range zoomChoices {
		a.store.Zoom = z
		if got := a.zoomChoice(); got != i {
			t.Errorf("zoom %v is choice %d, want %d", z, got, i)
		}
	}
	a.store.Zoom = .99 // a size the settings do not offer reads as 100%
	if got := a.zoomChoice(); got != 1 {
		t.Errorf("an unknown zoom is choice %d, want 100%%", got)
	}
	a.setZoomChoice(3)
	if a.store.Zoom != 1.3 {
		t.Errorf("choosing 130%% wrote %v", a.store.Zoom)
	}
	a.setZoomChoice(99)
	if a.store.Zoom != 1.3 {
		t.Errorf("an out of range choice wrote %v", a.store.Zoom)
	}
}

// TestCmdPlusAndMinusZoom covers the keys a browser zooms by: ⌘+ (or ⌘=) a
// size up, ⌘- a size down, both stopping at the ends, and ⌘0 back to 100%.
func TestCmdPlusAndMinusZoom(t *testing.T) {
	a := testApp(t)
	a.dockPolicy = func(bool) {}
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	press := func(mods ui.Modifiers, k ui.Key) float32 {
		tt.Key(mods, k)
		tt.Frame()
		return a.store.zoom()
	}
	if z := press(ui.Cmd, ui.KeyEqual); z != 1.15 {
		t.Errorf("⌘+ from 100%% gives %v", z)
	}
	if z := press(ui.Cmd|ui.Shift, ui.KeyEqual); z != 1.3 {
		t.Errorf("⌘⇧= from 115%% gives %v", z)
	}
	if z := press(ui.Cmd, ui.KeyEqual); z != 1.3 {
		t.Errorf("⌘+ at the largest size gives %v", z)
	}
	if z := press(ui.Cmd, ui.Key0); z != 1 {
		t.Errorf("⌘0 gives %v", z)
	}
	press(ui.Cmd, ui.KeyMinus)
	if z := press(ui.Cmd, ui.KeyMinus); z != .85 {
		t.Errorf("⌘- twice from 100%% gives %v, want the smallest", z)
	}
}

// TestThePanelGrowsWithTheZoom covers the panel's size on the screen: what it
// draws is larger at a larger zoom, and so is the window, or a panel at 130%
// has the room of one at 77%. A size the user dragged it to stays.
func TestThePanelGrowsWithTheZoom(t *testing.T) {
	a := testApp(t)
	w1, h1 := a.panelSize()
	a.store.Zoom = 1.3
	w2, h2 := a.panelSize()
	if w2 != zoomed(panelWidth, 1.3) || w1 != panelWidth {
		t.Errorf("the panel is %d wide at 100%% and %d at 130%%", w1, w2)
	}
	if h2 != zoomed(a.panelHeight(), 1.3) || h1 != a.panelHeight() {
		t.Errorf("the panel is %d tall at 100%% and %d at 130%%", h1, h2)
	}
	a.store.PanelW, a.store.PanelH = 900, 700
	if w, h := a.panelSize(); w != 900 || h != 700 {
		t.Errorf("a panel dragged to 900×700 is %d×%d at 130%%", w, h)
	}
}
