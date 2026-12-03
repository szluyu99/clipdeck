package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/szluyu99/clipdeck/locales"
)

// updaterMenuItem is "Check for Updates…", in the language the app shows. The
// plugin labels its own item in a language of its own choosing, which is this
// app's only where the two happen to agree, so the app says it instead.
func updaterMenuItem() *mygo.MenuItem {
	item := updater.MenuItem()
	item.Label = locales.CheckForUpdates()
	return item
}

// checkForUpdates asks for a newer release now, as the menu's item does. A
// test sets checkUpdates; the app asks the updater.
func (a *app) checkForUpdates() {
	if a.checkUpdates != nil {
		a.checkUpdates()
		return
	}
	updater.CheckForUpdates()
}

// localFeedEnv names a directory to read updates from in place of the releases
// this build was made to check.
//
// It is how the update a user sees is tried without publishing one: `go tool
// mygo build` into a directory, a `version` in mygo.json newer than the app's,
// and the directory named here. The whole way — the check, the window, the
// notes, the download, the signature, the relaunch — runs against files on
// this disk, so a change to it can be tried before a release rather than after.
const localFeedEnv = "CLIPDECK_UPDATE_FEED"

// useLocalFeed points the updater at a directory on this disk when the
// environment names one. It is meant for development and is off unless asked
// for by name.
func useLocalFeed() {
	dir := strings.TrimSpace(os.Getenv(localFeedEnv))
	if dir == "" {
		return
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		log.Printf("%s: %v", localFeedEnv, err)
		return
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		log.Printf("%s: %q is not a directory", localFeedEnv, abs)
		return
	}
	mygo.Updater.SetSource(dirFeed{dir: abs})
	log.Printf("updates are read from %s", abs)
}

// dirFeed serves updates from a directory of files the build wrote.
type dirFeed struct{ dir string }

// Manifest reads the manifest of the platform the app was built for, named as
// `mygo build` names it.
func (f dirFeed) Manifest(_ context.Context, _ bool) (io.ReadCloser, error) {
	name := "update-" + updateTarget() + ".json"
	file := filepath.Join(f.dir, name)
	r, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return r, nil
}

// Open serves the file a manifest names, by the name at the end of its URL: a
// manifest written for a release names a URL on GitHub, and the same files sit
// in the directory.
func (f dirFeed) Open(_ context.Context, url string) (io.ReadCloser, error) {
	name := url[strings.LastIndex(url, "/")+1:]
	if name == "" || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("not a file name: %q", url)
	}
	r, err := os.Open(filepath.Join(f.dir, name))
	if err != nil {
		return nil, err
	}
	return r, nil
}

// updateTarget is the platform the updater asks about, named as the build named
// it: darwin-universal, linux-amd64, windows-arm64. A build of one architecture
// asks for that architecture's manifest; the release builds a universal app for
// macOS, whose manifest is named for it, so the name is given here rather than
// guessed from the machine the app happens to run on.
func updateTarget() string {
	if t := os.Getenv("CLIPDECK_UPDATE_TARGET"); t != "" {
		return t
	}
	if runtime.GOOS != "darwin" {
		return runtime.GOOS + "-" + runtime.GOARCH
	}
	// macOS ships one app for both chips, and its manifest is named for that
	// rather than for the chip the app is running on. A build of one
	// architecture — every development build — is named for its own.
	if universalExecutable() {
		return "darwin-universal"
	}
	return "darwin-" + runtime.GOARCH
}

// universalExecutable reports whether this program is the universal binary
// macOS ships: a file of both architectures, which begins with the fat header
// rather than one architecture's.
func universalExecutable() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	f, err := os.Open(exe)
	if err != nil {
		return false
	}
	defer f.Close()
	var head [4]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		return false
	}
	// MH_MAGIC_64, a thin binary, and its byte-swapped form; the fat ones are
	// FAT_MAGIC and FAT_MAGIC_64.
	magic := uint32(head[0])<<24 | uint32(head[1])<<16 | uint32(head[2])<<8 | uint32(head[3])
	switch magic {
	case 0xcafebabe, 0xbebafeca, 0xcafebabf, 0xbfbafeca:
		return true
	}
	return false
}
