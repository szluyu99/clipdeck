package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// A backup is the snippets and the settings, in one file that another copy of
// the app — or this one, a year later — reads back. The history stays out
// unless the user asks for it: a clipboard history is what was copied, not
// what the user built, and a backup that held it would carry passwords and
// private notes into a file people mail to themselves. Asked for, it comes
// with its pictures, for a move to another Mac.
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
	// Images are the pictures the snippets show, by the name a snippet knows
	// them by: a snippet names its picture's file, and a backup read on
	// another Mac has no such file. encoding/json writes the bytes as base64.
	Images map[string][]byte `json:"images,omitempty"`
	// History is the clipboard history, when the backup was asked to hold it.
	History []Snippet `json:"history,omitempty"`
}

// settings is the store without what a backup does not carry: the history, and
// where the panel happened to be.
type settings struct {
	PositionMode   string              `json:"position_mode,omitempty"`
	KeepOpen       bool                `json:"keep_open_after_copy,omitempty"`
	CopyOnDouble   bool                `json:"copy_on_double_click,omitempty"`
	HoverDelayMs   int                 `json:"hover_delay_ms,omitempty"`
	Hotkey         string              `json:"hotkey,omitempty"`
	MaxHistory     int                 `json:"max_history,omitempty"`
	HideMenuBar    bool                `json:"hide_menu_bar,omitempty"`
	CopySound      bool                `json:"copy_sound,omitempty"`
	PasteAfterCopy bool                `json:"paste_after_copy,omitempty"`
	AutoSpace      bool                `json:"auto_space,omitempty"`
	PlainText      bool                `json:"plain_text,omitempty"`
	IgnoredApps    []Source            `json:"ignored_apps,omitempty"`
	PanelW         int                 `json:"panel_width,omitempty"`
	PanelH         int                 `json:"panel_height,omitempty"`
	KeepDays       int                 `json:"keep_days,omitempty"`
	MaxText        int                 `json:"max_text,omitempty"`
	PreviewChars   int                 `json:"preview_chars,omitempty"`
	KeepSearch     bool                `json:"keep_search,omitempty"`
	HideDock       bool                `json:"hide_dock,omitempty"`
	Theme          string              `json:"theme,omitempty"`
	Zoom           float32             `json:"zoom,omitempty"`
	HideTitle      bool                `json:"hide_title,omitempty"`
	RowLines       int                 `json:"row_lines,omitempty"`
	SnippetsHotkey string              `json:"snippets_hotkey,omitempty"`
	RowButtons     map[string][]string `json:"row_buttons,omitempty"`
	NoLinkTitles   bool                `json:"no_link_titles,omitempty"`
	MergeJoin      int                 `json:"merge_join,omitempty"`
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
		AutoSpace:      s.AutoSpace,
		PlainText:      s.PlainText,
		IgnoredApps:    slices.Clone(s.IgnoredApps),
		PanelW:         s.PanelW,
		PanelH:         s.PanelH,
		KeepDays:       s.KeepDays,
		MaxText:        s.MaxText,
		PreviewChars:   s.PreviewChars,
		KeepSearch:     s.KeepSearch,
		HideDock:       s.HideDock,
		Theme:          s.Theme,
		Zoom:           s.Zoom,
		HideTitle:      s.HideTitle,
		RowLines:       s.RowLines,
		SnippetsHotkey: s.SnippetsHotkey,
		RowButtons:     s.RowButtons,
		NoLinkTitles:   s.NoLinkTitles,
		MergeJoin:      s.MergeJoin,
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
	s.AutoSpace = c.AutoSpace
	s.PlainText = c.PlainText
	s.IgnoredApps = slices.Clone(c.IgnoredApps)
	s.PanelW = c.PanelW
	s.PanelH = c.PanelH
	s.KeepDays = c.KeepDays
	s.MaxText = c.MaxText
	s.PreviewChars = c.PreviewChars
	s.KeepSearch = c.KeepSearch
	s.HideDock = c.HideDock
	s.Theme = c.Theme
	s.Zoom = c.Zoom
	s.HideTitle = c.HideTitle
	s.RowLines = c.RowLines
	s.SnippetsHotkey = c.SnippetsHotkey
	s.RowButtons = c.RowButtons
	s.NoLinkTitles = c.NoLinkTitles
	s.MergeJoin = c.MergeJoin
	return s
}

// makeBackup is the store as a backup: its snippets with their pictures, its
// settings, no history. read reads a picture by name; one it cannot read is
// left out, and its snippet with it, rather than written as an empty row.
func makeBackup(s Store, now time.Time, read func(name string) ([]byte, error)) backup {
	return makeBackupWith(s, now, read, false)
}

// makeBackupWith is makeBackup, with the history and its pictures when
// history says so.
func makeBackupWith(s Store, now time.Time, read func(name string) ([]byte, error), history bool) backup {
	b := backup{
		Format:    backupFormat,
		Version:   backupVersion,
		CreatedAt: now,
		App:       "ClipDeck " + mygo.Version,
		Settings:  s.settings(),
	}
	for _, x := range s.Snippets {
		if x.Image != "" {
			data, err := read(x.Image)
			if err != nil {
				log.Printf("backup: picture %s: %v", x.Image, err)
				continue
			}
			if b.Images == nil {
				b.Images = map[string][]byte{}
			}
			b.Images[x.Image] = data
		}
		b.Snippets = append(b.Snippets, x)
	}
	if history {
		for _, x := range s.History {
			if x.Image != "" && b.Images[x.Image] == nil {
				data, err := read(x.Image)
				if err != nil {
					continue // a picture gone is a row of nothing
				}
				if b.Images == nil {
					b.Images = map[string][]byte{}
				}
				b.Images[x.Image] = data
			}
			b.History = append(b.History, x)
		}
	}
	return b
}

// writeBackup writes b to path, beside its name and moved onto it, so that a
// reader never finds half of one.
func writeBackup(path string, b backup) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	// Only its owner reads a backup, as only its owner reads the store: it is
	// the same snippets, in a file the user may put anywhere.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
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
//
// A picture snippet takes its picture from the backup through keep, which saves
// it and names it; one whose picture is not in the backup is skipped, as an
// empty row would be.
func mergeBackup(s *Store, b backup, now time.Time, keep func(data []byte) (string, bool)) int {
	*s = s.withSettings(b.Settings)
	have := make(map[string]bool, len(s.Snippets))
	for _, x := range s.Snippets {
		have[bodyKey(x)] = true
	}
	added := 0
	for _, x := range b.Snippets {
		if x.Image != "" {
			data, ok := b.Images[x.Image]
			if !ok {
				continue
			}
			name, saved := keep(data)
			if !saved {
				continue
			}
			x.Image = name
		}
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

// mergeHistory puts the history of a backup into the store's, as the copies
// they are, made when they were: the ones it already holds are skipped, and
// the history is trimmed to its limit after, the oldest going. It reports how
// many copies it added.
func mergeHistory(s *Store, b backup, keep func(data []byte) (string, bool)) int {
	have := make(map[string]bool, len(s.History))
	ids := make(map[string]bool, len(s.History))
	for _, x := range s.History {
		have[bodyKey(x)] = true
		ids[x.ID] = true
	}
	added := 0
	for _, x := range b.History {
		if x.Image != "" {
			data, ok := b.Images[x.Image]
			if !ok {
				continue
			}
			name, saved := keep(data)
			if !saved {
				continue
			}
			x.Image = name
		}
		key := bodyKey(x)
		if key == "" || have[key] || x.Updated.IsZero() {
			continue
		}
		have[key] = true
		for x.ID == "" || ids[x.ID] {
			x.ID = "history-" + x.Updated.Format("20060102150405.000000000") + "-" + fmt.Sprint(added)
		}
		ids[x.ID] = true
		s.History = append(s.History, x)
		added++
	}
	if added > 0 {
		sortByTime(s.History)
		trimHistory(s, s.maxHistory())
	}
	return added
}

// bodyKey is what tells two snippets apart when a backup is merged: their text,
// or the picture they hold.
func bodyKey(x Snippet) string {
	if x.Image != "" {
		return "image:" + x.Image
	}
	if len(x.Files) > 0 {
		return "files:" + strings.Join(x.Files, "\n")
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
		a.toastSettings(locales.ExportFailed(err.Error()))
		return
	}
	if path == "" {
		return // the user put the dialog away
	}
	b := makeBackupWith(a.store, time.Now(), func(name string) ([]byte, error) { return os.ReadFile(a.imagePath(name)) }, a.backupHistory)
	if err := writeBackup(path, b); err != nil {
		log.Printf("export: %v", err)
		a.toastSettings(locales.ExportFailed(err.Error()))
		return
	}
	if a.backupHistory {
		a.toastSettings(locales.ExportedHistory(len(b.Snippets), len(b.History), filepath.Base(path)))
		return
	}
	a.toastSettings(locales.Exported(len(b.Snippets), filepath.Base(path)))
}

// importBackup asks for a backup and merges it into what the app holds.
func (a *app) importBackup() {
	path, err := a.askOpen(locales.ImportTitle())
	if err != nil {
		a.toastSettings(locales.ImportFailed(err.Error()))
		return
	}
	if path == "" {
		return
	}
	b, err := readBackup(path)
	if err != nil {
		log.Printf("import %s: %v", path, err)
		a.toastSettings(locales.ImportFailed(err.Error()))
		return
	}
	beforePanel, beforeSnippets := a.store.hotkey(), a.store.SnippetsHotkey
	added := mergeBackup(&a.store, b, time.Now(), func(data []byte) (string, bool) {
		name, _, _, ok := a.saveImage(data)
		return name, ok
	})
	copies := mergeHistory(&a.store, b, func(data []byte) (string, bool) {
		name, _, _, ok := a.saveImage(data)
		return name, ok
	})
	// The backup's keys are the app's now: the system is told, since the
	// settings came in with them and a change made through the settings
	// registers as it saves.
	a.resyncHotkeys(beforePanel, beforeSnippets)
	a.save()
	a.refresh()
	a.resizePanel()
	a.syncMenuBar()
	if len(b.History) > 0 {
		a.pruneImages()
		a.readPictures()
		a.toastSettings(locales.ImportedHistory(added, copies))
		return
	}
	a.toastSettings(locales.Imported(added))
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
	item(locales.RowBackupHistory(), locales.DetailBackupHistory(), func() {
		ui.Switch(c, &a.backupHistory).Label(locales.RowBackupHistory())
	})
	item(locales.RowImport(), locales.DetailImport(), func() {
		if ui.Button(c, locales.ImportButton()).MinWidth(96).Shrink(0).Clicked() {
			a.later(a.importBackup)
		}
	})
}
