package main

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// Some apps are copied from for nothing worth keeping, or for what is not to
// be kept: a bank's account numbers, a terminal's tokens, a remote desktop's
// every selection. Their copies stay on the clipboard, to be pasted, and out
// of the history. Password managers say so of their own copies (conceal.go);
// these are the apps the user names.
//
// They are named in the settings, from the apps the history has copies of or
// any app chosen in a dialog, and from the filter bar, where the history
// narrowed to one app's copies is one press from leaving that app out.

// ignores reports whether copies made in from are not to be recorded. An app
// is known by its bundle identifier, or by its name when it has none.
func (s Store) ignores(from Source) bool {
	return slices.ContainsFunc(s.IgnoredApps, func(x Source) bool { return sameApp(x, from) })
}

// sameApp reports whether x and y are one application.
func sameApp(x, y Source) bool {
	if x.ID != "" || y.ID != "" {
		return x.ID == y.ID
	}
	return x.Name != "" && x.Name == y.Name
}

// ignoreApp leaves the copies made in from out of the history, from now on.
// The copies it has already are the user's to keep or delete.
func (a *app) ignoreApp(from Source) bool {
	if !from.known() || a.store.ignores(from) {
		return false
	}
	a.store.IgnoredApps = append(a.store.IgnoredApps, from)
	slices.SortStableFunc(a.store.IgnoredApps, func(x, y Source) int { return cmp.Compare(x.Name, y.Name) })
	a.settingsChanged()
	return true
}

// recordApp records the copies made in from again.
func (a *app) recordApp(from Source) bool {
	n := len(a.store.IgnoredApps)
	a.store.IgnoredApps = slices.DeleteFunc(a.store.IgnoredApps, func(x Source) bool { return sameApp(x, from) })
	if len(a.store.IgnoredApps) == n {
		return false
	}
	if len(a.store.IgnoredApps) == 0 {
		a.store.IgnoredApps = nil
	}
	a.settingsChanged()
	return true
}

// toggleIgnoreFrom leaves the app the history is narrowed to out of it, or
// records it again, and says so, with the way back.
func (a *app) toggleIgnoreFrom() {
	from := a.fromApp
	if !from.known() {
		return
	}
	if a.store.ignores(from) {
		if a.recordApp(from) {
			a.toasts = append(a.toasts, toastMsg{text: locales.AppRecorded(from.Name), action: locales.Undo(),
				run: func() { a.ignoreApp(from) }})
		}
	} else if a.ignoreApp(from) {
		a.toasts = append(a.toasts, toastMsg{text: locales.AppIgnored(from.Name), action: locales.Undo(),
			run: func() { a.recordApp(from) }})
	}
	a.invalidate()
}

// appsToIgnore are the apps the history has copies of and still records,
// by name: the ones the user has copied from are the ones to choose among.
func (a *app) appsToIgnore() []Source {
	var apps []Source
	for _, x := range a.store.History {
		s := x.Source
		if !s.known() || a.store.ignores(s) || slices.ContainsFunc(apps, func(y Source) bool { return sameApp(s, y) }) {
			continue
		}
		apps = append(apps, s)
	}
	slices.SortStableFunc(apps, func(x, y Source) int { return cmp.Compare(x.Name, y.Name) })
	return apps
}

// chooseAppToIgnore asks for an app in a dialog, for one the history has no
// copies from yet.
func (a *app) chooseAppToIgnore() {
	var path string
	var err error
	if a.chooseApp != nil {
		path, err = a.chooseApp()
	} else {
		var paths []string
		paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       locales.IgnoreAppChoose(),
			DefaultPath: "/Applications",
			Filters:     []mygo.FileFilter{{Name: "App", Extensions: []string{"app"}}},
		})
		if len(paths) > 0 {
			path = paths[0]
		}
	}
	if err != nil || path == "" {
		return // cancelled, which the dialog says itself
	}
	from, err := appAt(path)
	if err != nil {
		a.toastSettings(locales.IgnoreAppFailed(err.Error()))
		return
	}
	a.ignoreApp(from)
}

// ignoredAppsControls are the settings' rows for the apps not recorded: a
// menu that adds one, and a row with a way back for each.
func (a *app) ignoredAppsControls(c *ui.Context, item func(label, detail string, control func())) {
	item(locales.RowIgnoredApps(), locales.DetailIgnoredApps(), func() {
		apps := a.appsToIgnore()
		labels := make([]string, 0, len(apps)+2)
		labels = append(labels, locales.IgnoreAppAdd())
		for _, s := range apps {
			labels = append(labels, s.Name)
		}
		labels = append(labels, locales.IgnoreAppOther())
		cur := labels[0]
		if ui.Select(c, &cur, labels).Width(150).Label(locales.RowIgnoredApps()).Changed() {
			k := slices.Index(labels, cur)
			switch {
			case k == len(labels)-1:
				a.later(a.chooseAppToIgnore)
			case k > 0:
				from := apps[k-1]
				a.later(func() { a.ignoreApp(from) })
			}
		}
	})
	for _, s := range a.store.IgnoredApps {
		from := s
		item(s.Name, s.ID, func() {
			if ui.Button(c, locales.IgnoreAppRemove()).Shrink(0).Clicked() {
				a.later(func() { a.recordApp(from) })
			}
		})
	}
}

// ignoreFromButton is the filter bar's way to leave the app it is narrowed
// to out of the history, or to record it again.
func (a *app) ignoreFromButton(c *ui.Context) {
	if !a.filtering() {
		return
	}
	label := locales.IgnoreThisApp()
	if a.store.ignores(a.fromApp) {
		label = locales.RecordThisApp()
	}
	t := c.Theme()
	// A box with a label of its own, as the bar's other targets are.
	box := ui.Box(c).Height(20).Padding(0, 6).Radius(5).Shrink(0).TabStop(false).Label(label).KeepFocus()
	color := t.TextMuted
	if box.Hovered() {
		color = t.Text
		box = box.Background(t.Text.Alpha(.06))
	}
	box.Children(func() { ui.Text(c, label).FontSize(12).TextColor(color).SingleLine() })
	if box.Clicked() {
		a.later(a.toggleIgnoreFrom)
	}
}
