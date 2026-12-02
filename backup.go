package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A backup is the snippets and the settings, in one file that another copy of
// the app — or this one, a year later — reads back. The history stays out: a
// clipboard history is what was copied, not what the user built, and a backup
// that held it would carry passwords and private notes into a file people mail
// to themselves.
type backup struct {
	// Format says what this is, so that a file of something else is refused
	// with a reason rather than read as a store.
	Format    string    `json:"format"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	App       string    `json:"app"`
	// Snippets and Settings are what the app keeps.
	Snippets []Snippet `json:"snippets"`
	Settings settings  `json:"settings"`
}

// settings is the store without what a backup does not carry: the history, and
// where the panel happened to be.
type settings struct {
	PositionMode   string `json:"position_mode,omitempty"`
	KeepOpen       bool   `json:"keep_open_after_copy,omitempty"`
	CopyOnDouble   bool   `json:"copy_on_double_click,omitempty"`
	HoverDelayMs   int    `json:"hover_delay_ms,omitempty"`
	Hotkey         string `json:"hotkey,omitempty"`
	MaxHistory     int    `json:"max_history,omitempty"`
	HideMenuBar    bool   `json:"hide_menu_bar,omitempty"`
	CopySound      bool   `json:"copy_sound,omitempty"`
	PasteAfterCopy bool   `json:"paste_after_copy,omitempty"`
	PanelW         int    `json:"panel_width,omitempty"`
	PanelH         int    `json:"panel_height,omitempty"`
}

const (
	backupFormat  = "clipdeck-backup"
	backupVersion = 1
)

// settings takes the store's settings, leaving the history and the place of the
// panel behind.
func (s Store) settings() settings {
	return settings{
		PositionMode:   s.PositionMode,
		KeepOpen:       s.KeepOpen,
		CopyOnDouble:   s.CopyOnDouble,
		HoverDelayMs:   s.HoverDelayMs,
		Hotkey:         s.Hotkey,
		MaxHistory:     s.MaxHistory,
		HideMenuBar:    s.HideMenuBar,
		CopySound:      s.CopySound,
		PasteAfterCopy: s.PasteAfterCopy,
		PanelW:         s.PanelW,
		PanelH:         s.PanelH,
	}
}

// withSettings is the store with those settings in place of its own, the
// history and the place of the panel as they were.
func (s Store) withSettings(c settings) Store {
	s.PositionMode = c.PositionMode
	s.KeepOpen = c.KeepOpen
	s.CopyOnDouble = c.CopyOnDouble
	s.HoverDelayMs = c.HoverDelayMs
	s.Hotkey = c.Hotkey
	s.MaxHistory = c.MaxHistory
	s.HideMenuBar = c.HideMenuBar
	s.CopySound = c.CopySound
	s.PasteAfterCopy = c.PasteAfterCopy
	s.PanelW = c.PanelW
	s.PanelH = c.PanelH
	return s
}

// makeBackup is the store as a backup: its snippets, its settings, no history.
func makeBackup(s Store, now time.Time) backup {
	return backup{
		Format:    backupFormat,
		Version:   backupVersion,
		CreatedAt: now,
		App:       "ClipDeck " + mygo.Version,
		Snippets:  s.Snippets,
		Settings:  s.settings(),
	}
}

// writeBackup writes b to path, beside its name and moved onto it, so that a
// reader never finds half of one.
func writeBackup(path string, b backup) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// readBackup reads a backup file, refusing what is not one, and saying why.
func readBackup(path string) (backup, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return backup{}, err
	}
	var b backup
	if err := json.Unmarshal(data, &b); err != nil {
		return backup{}, errors.New(locales.ImportNotABackup())
	}
	if b.Format != backupFormat {
		return backup{}, errors.New(locales.ImportNotABackup())
	}
	if b.Version > backupVersion {
		return backup{}, fmt.Errorf("%s", locales.ImportTooNew(b.Version))
	}
	return b, nil
}

// mergeBackup puts a backup into the store: its settings, and its snippets
// after the ones this copy has, skipping the ones it already holds. It reports
// how many snippets it added.
func mergeBackup(s *Store, b backup, now time.Time) int {
	*s = s.withSettings(b.Settings)
	have := make(map[string]bool, len(s.Snippets))
	for _, x := range s.Snippets {
		have[bodyKey(x)] = true
	}
	added := 0
	for _, x := range b.Snippets {
		key := bodyKey(x)
		if key == "" || have[key] {
			continue
		}
		have[key] = true
		// An identifier of the other copy would clash with one of this copy's
		// own: the snippet is new here, and takes a new one.
		x.ID = "snip-" + now.Format("20060102150405.000000000") + "-" + strings.TrimPrefix(x.ID, "snip-")
		if x.Updated.IsZero() {
			x.Updated = now
		}
		s.Snippets = append(s.Snippets, x)
		added++
	}
	return added
}

// bodyKey is what tells two snippets apart when a backup is merged: their text,
// or the picture they hold.
func bodyKey(x Snippet) string {
	if x.Image != "" {
		return "image:" + x.Image
	}
	if t := strings.TrimSpace(x.Body); t != "" {
		return "text:" + t
	}
	return ""
}

// exportBackup asks where to write a backup and writes it, saying what it wrote.
func (a *app) exportBackup() {
	path, err := a.askSave(locales.ExportTitle(), "ClipDeck-"+time.Now().Format("2006-01-02")+".json")
	if err != nil {
		a.notice = locales.ExportFailed(err.Error())
		a.invalidate()
		return
	}
	if path == "" {
		return // the user put the dialog away
	}
	b := makeBackup(a.store, time.Now())
	if err := writeBackup(path, b); err != nil {
		log.Printf("export: %v", err)
		a.notice = locales.ExportFailed(err.Error())
		a.invalidate()
		return
	}
	a.notice = locales.Exported(len(b.Snippets), filepath.Base(path))
	a.invalidate()
}

// importBackup asks for a backup and merges it into what the app holds.
func (a *app) importBackup() {
	path, err := a.askOpen(locales.ImportTitle())
	if err != nil {
		a.notice = locales.ImportFailed(err.Error())
		a.invalidate()
		return
	}
	if path == "" {
		return
	}
	b, err := readBackup(path)
	if err != nil {
		log.Printf("import %s: %v", path, err)
		a.notice = locales.ImportFailed(err.Error())
		a.invalidate()
		return
	}
	added := mergeBackup(&a.store, b, time.Now())
	a.save()
	a.refresh()
	a.resizePanel()
	a.syncMenuBar()
	a.notice = locales.Imported(added)
	a.invalidate()
}

// The dialogs, as functions the tests replace: a test has no window to hang one
// from, and no one to answer it.
func (a *app) askSave(title, name string) (string, error) {
	if a.saveAs != nil {
		return a.saveAs(title, name)
	}
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:       title,
		DefaultPath: name,
		Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
}

func (a *app) askOpen(title string) (string, error) {
	if a.openAs != nil {
		return a.openAs(title)
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:   title,
		Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// The settings rows for a backup.
func (a *app) backupControls(c *ui.Context, item func(label, detail string, control func())) {
	item(locales.RowExport(), locales.DetailExport(), func() {
		if ui.Button(c, locales.ExportButton()).MinWidth(96).Shrink(0).Clicked() {
			a.later(a.exportBackup)
		}
	})
	item(locales.RowImport(), locales.DetailImport(), func() {
		if ui.Button(c, locales.ImportButton()).MinWidth(96).Shrink(0).Clicked() {
			a.later(a.importBackup)
		}
	})
}
