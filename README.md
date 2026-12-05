# ClipDeck

[![Release](https://img.shields.io/github/v/release/szluyu99/clipdeck?label=release)](https://github.com/szluyu99/clipdeck/releases)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Clipboard history and snippets for macOS, drawn by [MyGo](https://github.com/egoist/mygo)'s native UI.
Press a shortcut, search what you copied, press Enter. One Go binary, no cgo, no Electron.

**[中文文档](README.zh-CN.md)**

## What it does

- **Clipboard history** — text and pictures are recorded as you copy them, up to a limit you set
  (100 by default). An item can be pinned, and pinned items are never trimmed nor cleared.
- **Snippets** — lines you keep to use again. Press ⌘E (or the pen at the end of a row) and the
  panel becomes an editor: title and text together, ⌘S to save, Esc to put it away. Drag to
  reorder, or move with ⌘[ and ⌘].
- **Search** — across titles and text; ⌘F puts the caret back in the field.
- **Text or pictures alone** — when a list holds both, a row of kinds sits above it: All, Text,
  Pictures. A history of a hundred lines with a few screenshots among them is hard to look through
  for the picture you want.
- **Preview on hover** — only when a row does not show all of it: several lines, a line cut short,
  a picture. The card opens beside the row and can be scrolled; the delay is a setting.
- **Where it opens** — top, middle or bottom of the screen, at the pointer, or where you last
  dragged it. Drag any blank part of the panel to move it; drag its edge to resize it.
- **The panel says what Enter does** — "⏎ Copy · ⌘⏎ Copy and paste" in its footer, which follows
  the setting; ⌘⏎ always does the other of the two.
- **Paste into the app you came from** (optional) — Enter pastes as well as copies, saving a ⌘V.
  Needs the Accessibility permission; the panel says why if the paste did not land.
- **A sound for a copy**, so a panel that closes behind it is heard as well as seen.
- **Menu bar icon** — opens the panel, the settings, and the way out. The way in when another app
  holds your shortcut.
- **Two languages** — Chinese and English, following the system or chosen in the settings.
- **Updates itself** — a check a day in the background, signed updates from this repository's
  releases, and "Check for Updates…" in the app menu to ask now.
- **Backups** — export the snippets and the settings to one JSON file, import them on another Mac
  or after a mistake. The history is never in a backup: it is what you copied, not what you built.
- **One at a time** — launching it again hands the launch to the copy already running and shows its
  panel, rather than running a second one beside it.

## Install

On macOS, with [Homebrew](https://brew.sh):

```bash
brew tap szluyu99/clipdeck https://github.com/szluyu99/clipdeck
brew trust --cask szluyu99/clipdeck/clipdeck
brew install --cask clipdeck
```

Homebrew 7 loads a cask from a tap outside its own only once it is trusted, which is the second
line. Installed so, the app opens without the first-launch prompt below, and updates itself as a
downloaded one does.

Or download from [Releases](https://github.com/szluyu99/clipdeck/releases):

| Platform | File |
|---|---|
| macOS (Intel and Apple silicon) | `clipdeck-<version>.dmg` |
| Windows | `clipdeck-setup-<version>-<arch>.exe`, or `ClipDeck-portable-<arch>.exe` |
| Linux | `.deb`, `.rpm`, `.tar.gz` |

The app is signed with a certificate of its own, not an Apple Developer ID. On first open macOS asks you to right-click → Open, or run
`xattr -cr /Applications/ClipDeck.app`. Windows shows a SmartScreen prompt: "More info" → "Run
anyway". **Windows and Linux builds are cross-compiled and have not been tried on real machines**;
macOS is the platform this was written for.

Setting it up: launch it once, then press your shortcut (⌘⇧Space unless you changed it). The app
stays in the menu bar and records what you copy from then on.

## Shortcuts

Every shortcut below the first can be changed or reached with the pointer; only the first is the
way in.

| What | Keys |
|---|---|
| Show or put away the panel | ⌘⇧Space (a setting) |
| Copy, or copy and paste | ⏎ (whichever the settings choose) |
| The other of those two | ⌘⏎ |
| Edit a snippet in the panel | ⌘E or ⌘R |
| Put the panel away | Esc or ⌘W |
| Move the choice | ↑ / ↓ |
| Choose row N; press again to copy it | ⌘1 – ⌘9 |
| Switch between history and snippets | Tab |
| Back to the search field | ⌘F |
| Keep a copy as a snippet | ⌘S |
| Write a new snippet | ⌘N |
| Open a copy that is a link | ⌘O |
| Pin or unpin (history) | ⌘P |
| Delete | ⌘D |
| Move a snippet up or down | ⌘[ / ⌘] |
| Settings | ⌘, |

## Where your data lives

Everything stays on this machine:
`~/Library/Application Support/ClipDeck/snippets.json`, with pictures in `images/` beside it. The
settings open that folder for you.

Each picture keeps a 128-pixel copy beside it (`<name>.png.small`) which is what the rows draw, so a
row never decodes a screenshot to show a thumbnail. The store is written beside its name and moved
onto it, so a crash mid-copy cannot leave half a file that reads as no history at all.

## How it is built

Go 1.27 or later.

```bash
go test ./...          # unit tests, headless: the panel is built by ui.NewTester
go run .                # run it from source
```

The MyGo CLI is pinned in `go.mod` as a Go tool, so there is nothing to install:

```bash
go tool mygo build                       # this platform, into dist/
go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64
go test -bench . -run xxx                # a frame of a full panel, a search, a recorded copy
go tool mygo generate .                  # after changing a catalog
```

### Trying a change beside the app you use

`scripts/dev-app.sh` builds the source as another app, **ClipDeck Dev**, into `dist/ClipDeck Dev.app`:
another name, another identifier (`dev.luzhenyu.clipdeck.dev`), another store
(`~/Library/Application Support/ClipDeck Dev`), the shortcut ⌘⇧B, an amber icon and an orange menu bar
icon. It runs beside the installed ClipDeck rather than in its place, so a change can be tried
without quitting the app you keep your copies in.

`go tool mygo dev -sign "ClipDeck Dev Signing"` (with `CLIPDECK_DEV=1`) is the same app by another
road: the dev server builds it into `.mygo/dev/` and rebuilds and relaunches it as the source changes.
It takes [resources/icon-dev.png](resources/icon-dev.png) as its icon — the convention of the CLI, the
icon's name with `-dev` — which `scripts/devicon.go -png` writes.

Both are signed with the `ClipDeck Dev Signing` certificate that `macos.signingIdentity` in
[mygo.json](mygo.json) names, not ad hoc: an ad hoc signature names the file, so every build is
another app to macOS and the Accessibility permission the paste needs would be asked for again after
each one. With a certificate the requirement is the identifier and the certificate, which a rebuild
does not change — grant it once.

### Layout of the code

| File | What it holds |
|---|---|
| [main.go](main.go) | the entry point, the app's fields, startup |
| [panel.go](panel.go) | the panel's window, where it opens, its size, show and hide |
| [view.go](view.go) | what the panel draws: tabs, rows, the footer |
| [rows.go](rows.go) | the list: filtering, refreshing, the one line a row shows, ages |
| [card.go](card.go) | the preview card |
| [copy.go](copy.go) | copying, pasting, the sound |
| [store.go](store.go) | reading and writing the store, clearing, the shortcut |
| [settings.go](settings.go) | the settings window |
| [editor.go](editor.go) | the snippet editor, in the panel |
| [images.go](images.go) | pictures, their small copies, pruning |
| [hotkey.go](hotkey.go) | shortcuts: reading them, writing them out |
| [menubar.go](menubar.go) | the menu bar icon |
| [language.go](language.go) | the language picker |
| [labels.go](labels.go) | the panel's words, said once per language |
| [kinds.go](kinds.go) | the kind of a copied text — a colour, a link, JSON, a path — and their buttons' work |
| [linktitle.go](linktitle.go) | fetching a link's page title, beside the main thread, never on the local network |
| [files.go](files.go) | copies of files: their rows, icons, and opening, showing and previewing them |
| [picturefile.go](picturefile.go) | a picture copied as a PNG file |
| [merge.go](merge.go) | copying several rows as one |
| [Casks/clipdeck.rb](Casks/clipdeck.rb) | the Homebrew cask, moved on to each release by the release workflow |
| [queue.go](queue.go) | pasting the rows chosen one by one, a ⌘V each |
| [pause.go](pause.go) | the menu bar's pause of recording, the copy it leaves out, and clearing the latest copies |
| [spacing.go](spacing.go) | a space between Chinese and the Latin words and numbers in a text copied |
| [rowactions.go](rowactions.go) | the chosen row's buttons, as they are drawn |
| [rowbuttons.go](rowbuttons.go) | which buttons each kind of row has, their order and their hiding |
| [buttonsettings.go](buttonsettings.go) | the settings' page of the row buttons |
| [settingspages.go](settingspages.go) | the settings' sidebar, pages and search |
| [stats.go](stats.go) | counting the copies, and the statistics page |
| [welcome.go](welcome.go) | what the first launch says |
| [quit.go](quit.go) | what quitting lets go and keeps |
| `sound_*.go`, `paste_*.go`, `files_*.go` | per platform: the system's alert, typing into another app, putting files on the clipboard |

### Languages

The interface's words live in [locales/](locales/): one ARB-style JSON per language,
[zh-Hans.json](locales/zh-Hans.json) (the source) and [en.json](locales/en.json). Change a wording
in those files, then `go tool mygo generate .` writes `locales/catalog_gen.go`, whose accessors are
committed so that `go build` and `go test` need no tool.

A message with no arguments is cached by the catalog; one with arguments is formatted each time, so
the panel says the fixed words once per language rather than once per row (see
[labels.go](labels.go)).

## Releasing

Bump `version` in [mygo.json](mygo.json), commit, then push a tag of the same name:

```bash
git tag v0.5.1 && git push origin v0.5.1
```

[`.github/workflows/release.yml`](.github/workflows/release.yml) runs the tests, then builds all
three platforms at once and uploads the packages to that tag's release. Run by hand, it builds
the version in [mygo.json](mygo.json) without publishing, and the packages are in the run's
artifacts — to check a change to the build itself, signing included.

The Mac app is signed with the certificate in the `MACOS_SIGNING_CERT` secret — the base64 of a
`.p12` of a self-signed code signing certificate — and its password in
`MACOS_SIGNING_CERT_PASSWORD`. A certificate rather than an ad hoc signature is what keeps the
Accessibility permission a user grants from one release to the next: an ad hoc signature is the
file's hash, so the system takes every release for another app. Without the secret the build is
ad hoc, and each upgrade asks for the permission again. Being self-signed, it does not stand
in for a Developer ID: a first download still needs Finder's Open With. To renew it, make another
certificate with Key Usage "Code Signing" and Extended Key Usage "Code Signing" critical, export it
as a `.p12`, and set both secrets.

## Licence

MIT. [MyGo](https://github.com/egoist/mygo) is MIT too.
