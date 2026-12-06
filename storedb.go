package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tidwall/buntdb"
)

// The store is a log of what changed rather than one file written whole: a
// copy is one row appended, not the megabytes of every copy before it marshalled
// and written again. The file is buntdb's, an append-only list of SET and DEL
// commands, which a crash can cut short only at its end — the last command,
// half written, is dropped when it is read — and which is compacted to what
// it holds when it has grown to several times that.
//
// Each history row is a key of its own, "h:" and its ID, as JSON. What is left
// of the store — the snippets, the settings, the statistics — is a few
// kilobytes, and is one key, "s", written when it changes. The rows' order is
// not kept: it is the order of their times, newest first, which every change
// to the history keeps or makes.

const (
	settingsKey = "s"
	rowPrefix   = "h:"
)

// dbPath is where the store at path is kept: path names the JSON file it was
// before, which a store of an older version still is, and is read once to be
// moved into the log.
func dbPath(path string) string { return strings.TrimSuffix(path, filepath.Ext(path)) + ".db" }

// storeDB is the open log of a store, and what is in it, which a write is
// compared with: only what differs is written.
type storeDB struct {
	db       *buntdb.DB
	path     string
	settings []byte             // the "s" key as written
	rows     map[string]Snippet // the history rows as written, by ID
	writes   int                // since the file was last compacted, or opened
	base     int64              // its size then
}

// compactEvery is how many writes go by between looks at the log's size, and
// compactGrowth how many times its size since it was last compacted it may
// grow to before it is compacted again.
const (
	compactEvery  = 200
	compactGrowth = 2
)

// openStoreDB opens the log at path, made if there is none, for its owner
// alone.
func openStoreDB(path string) (*storeDB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := buntdb.Open(path)
	if err != nil {
		return nil, err
	}
	// buntdb makes its files for everyone to read; the folder is closed
	// already, and the file is as well.
	os.Chmod(path, 0600)
	// It is compacted here, where its mode can be put back after: buntdb
	// writes the compacted file anew.
	db.SetConfig(buntdb.Config{SyncPolicy: buntdb.Always, AutoShrinkDisabled: true})
	d := &storeDB{db: db, path: path, rows: map[string]Snippet{}}
	err = db.View(func(tx *buntdb.Tx) error {
		return tx.Ascend("", func(k, v string) bool {
			if k == settingsKey {
				d.settings = []byte(v)
			} else if id, ok := strings.CutPrefix(k, rowPrefix); ok {
				var x Snippet
				if json.Unmarshal([]byte(v), &x) == nil {
					d.rows[id] = x
				}
			}
			return true
		})
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	d.base = fileSize(path)
	return d, nil
}

func fileSize(path string) int64 {
	if st, err := os.Stat(path); err == nil {
		return st.Size()
	}
	return 0
}

// write makes the log hold s: the rows that are new or changed are set, the
// ones gone are deleted, and the rest of the store is set if it changed. It is
// one transaction, written and synced before it returns.
func (d *storeDB) write(s Store) error {
	rest := s
	rest.History = nil
	settings, err := json.Marshal(rest)
	if err != nil {
		return err
	}
	type put struct {
		id string
		x  Snippet
		v  []byte
	}
	var puts []put
	seen := make(map[string]bool, len(s.History))
	for _, x := range s.History {
		if seen[x.ID] {
			continue // a row twice is one row
		}
		seen[x.ID] = true
		if old, ok := d.rows[x.ID]; ok && sameSnippet(old, x) {
			continue
		}
		v, err := json.Marshal(x)
		if err != nil {
			return err
		}
		puts = append(puts, put{x.ID, x, v})
	}
	var gone []string
	for id := range d.rows {
		if !seen[id] {
			gone = append(gone, id)
		}
	}
	newSettings := !bytes.Equal(settings, d.settings)
	if len(puts) == 0 && len(gone) == 0 && !newSettings {
		return nil
	}
	err = d.db.Update(func(tx *buntdb.Tx) error {
		if newSettings {
			if _, _, err := tx.Set(settingsKey, string(settings), nil); err != nil {
				return err
			}
		}
		for _, p := range puts {
			if _, _, err := tx.Set(rowPrefix+p.id, string(p.v), nil); err != nil {
				return err
			}
		}
		for _, id := range gone {
			if _, err := tx.Delete(rowPrefix + id); err != nil && !errors.Is(err, buntdb.ErrNotFound) {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	d.settings = settings
	for _, p := range puts {
		d.rows[p.id] = p.x
	}
	for _, id := range gone {
		delete(d.rows, id)
	}
	d.writes++
	if d.writes >= compactEvery {
		d.compact()
	}
	return nil
}

// compact rewrites the log as what it holds, once it has grown to several
// times its size when it was last compacted: a row copied again a hundred
// times is a hundred commands until then.
func (d *storeDB) compact() {
	d.writes = 0
	size := fileSize(d.path)
	if size < compactGrowth*max(d.base, 1<<20) {
		return
	}
	if err := d.db.Shrink(); err != nil {
		log.Printf("compact: %v", err)
		return
	}
	os.Chmod(d.path, 0600)
	d.base = fileSize(d.path)
}

func (d *storeDB) close() error { return d.db.Close() }

// sameSnippet reports whether a and b would be written alike, without the
// marshalling that would tell: it is asked of every row, at every save.
func sameSnippet(a, b Snippet) bool {
	return a.ID == b.ID && a.Title == b.Title && a.Body == b.Body && a.Updated.Equal(b.Updated) &&
		a.Pinned == b.Pinned && a.Image == b.Image && a.W == b.W && a.H == b.H &&
		slices.Equal(a.Files, b.Files) && a.LinkTitle == b.LinkTitle && a.Count == b.Count && a.Source == b.Source &&
		a.HTML == b.HTML && a.RTF == b.RTF && a.ImageText == b.ImageText && a.ImageScan == b.ImageScan &&
		slices.Equal(a.ImageCodes, b.ImageCodes)
}

// readStoreDB reads the store kept in the log at path without opening it for
// writing: the app's own writer may have it open. A command cut short at its
// end is a write a crash stopped, and what came before it is the store.
func readStoreDB(path string) (Store, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Store{}, err
	}
	mem, err := buntdb.Open(":memory:")
	if err != nil {
		return Store{}, err
	}
	defer mem.Close()
	if err := mem.Load(bytes.NewReader(b)); err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return Store{}, err
	}
	var settings string
	var rows []Snippet
	mem.View(func(tx *buntdb.Tx) error {
		return tx.Ascend("", func(k, v string) bool {
			if k == settingsKey {
				settings = v
			} else if strings.HasPrefix(k, rowPrefix) {
				var x Snippet
				if json.Unmarshal([]byte(v), &x) == nil {
					rows = append(rows, x)
				}
			}
			return true
		})
	})
	var s Store
	if settings != "" {
		if err := json.Unmarshal([]byte(settings), &s); err != nil {
			return Store{}, err
		}
	} else if len(rows) == 0 {
		return Store{}, errors.New("the log holds no store")
	}
	s.History = rows
	sortByTime(s.History)
	return s, nil
}

// sortByTime puts the history in the order it is kept in: the newest first,
// and of two at one time, the later ID, which is made of the time it was.
func sortByTime(xs []Snippet) {
	sort.SliceStable(xs, func(i, j int) bool {
		if !xs[i].Updated.Equal(xs[j].Updated) {
			return xs[i].Updated.After(xs[j].Updated)
		}
		return xs[i].ID > xs[j].ID
	})
}

// writeStoreDB writes s as the whole of the log at path, closed after.
func writeStoreDB(path string, s Store) error {
	d, err := openStoreDB(path)
	if err != nil {
		return err
	}
	err = d.write(s)
	if cerr := d.close(); err == nil {
		err = cerr
	}
	return err
}

// setAside moves an unreadable log out of the way, kept for whoever wants
// what is in it, rather than written over by the next save.
func setAside(path string, why error) {
	to := path + ".broken-" + time.Now().Format("20060102-150405")
	log.Printf("store: %s cannot be read (%v); kept as %s", path, why, to)
	os.Rename(path, to)
}
