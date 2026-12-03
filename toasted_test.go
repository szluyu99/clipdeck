package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// toasted is everything the app queued to say, in the panel and the settings,
// since the frames last showed it.
func (a *app) toasted() string {
	var b strings.Builder
	for _, m := range append(append([]toastMsg{}, a.toasts...), a.settingsSaid...) {
		b.WriteString(m.text)
		b.WriteString("\n")
	}
	return b.String()
}

// TestAPasteThatFailedIsSaidAndGoes covers what a copy whose paste the system
// did not allow says: a toast, with the way to the permission, that goes after
// a while. The line at the panel's foot it used to be stayed until the choice
// moved, which on a panel left open was never.
func TestAPasteThatFailedIsSaidAndGoes(t *testing.T) {
	a := testApp(t)
	a.pasteTo = func() error { return errors.New(locales.PasteNeedsAccess()) }
	a.store.PasteAfterCopy = true
	tt := ui.NewTester(a.view, panelWidth, 420)
	tt.Frame()
	a.selected = 0
	a.copy()
	tt.Frame()
	msg := locales.CopiedNotPasted(locales.PasteNeedsAccess())
	if !tt.HasText(msg) || !tt.HasText(locales.GrantAccess()) {
		t.Fatalf("the toast is not shown: %v", tt.Texts())
	}
	tt.Advance(30 * time.Second)
	tt.Frame()
	if tt.HasText(msg) {
		t.Errorf("the toast is still shown after 30s")
	}
}
