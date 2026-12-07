# ClipDeck

[![Release](https://img.shields.io/github/v/release/szluyu99/clipdeck?label=release)](https://github.com/szluyu99/clipdeck/releases)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Clipboard history and snippets for macOS, built with [MyGo](https://github.com/egoist/mygo)'s
native UI. One Go binary, no cgo, no Electron.

**[中文文档](README.zh-CN.md)**

## Features

**History**

- Records text, pictures and files copied in the Finder; 2000 copies by default, with an optional
  age limit. Pinned copies are never trimmed or cleared.
- Recognises colours, links, JSON and file paths: a colour shows a swatch and copies as HEX, RGB
  or HSL; a link shows its page title; JSON copies formatted or compact; a path opens in the Finder.
- Shows the app each copy came from; the filter bar narrows the list by kind, by app, or to today,
  yesterday, the last 7 or the last 30 days.
- Finds pictures by the text in them: each picture is read on the Mac with Vision, in Chinese and
  English, and a search shows the line it was found by. QR codes are read too. The picture's Copy
  As menu copies its text, opens a QR code's link, or copies what a code says.
- Skips copies that password managers mark as concealed, and copies made in apps listed in the
  settings or left out from the filter bar.

**Using a copy**

- ⏎ copies, or copies and pastes into the previous app (a setting); ⌘⏎ does the other.
- Formatting: text copied from a web page or a document keeps its HTML and RTF, and is copied
  back with them; ⇧⏎ copies it plain (or, with plain text set, formatted).
- Copy several rows as one: choose them with ⇧, join them by line, blank line, space or comma.
- Paste them one by one: each ⌘V in any app pastes the next row in the chosen order.
- Space Chinese and English: ⌥⏎ copies `用Go写的3个工具` as `用 Go 写的 3 个工具`, or a setting
  applies it to every text copy. JSON, links and paths are left unchanged.
- Files: ⌘O opens, ⌘R reveals in the Finder, ⌘L previews in Quick Look, ⌥⌘C copies their paths;
  rows can be dragged into other apps.
- Pictures: ⌘O opens, ⌘L previews, ⌥⏎ copies as a PNG file for the Finder; the row's Copy As menu
  copies a Markdown image link, a base64 data URL, or a compressed JPEG file.
- Text forms: a text's Copy As menu (⌘K, then the arrows) offers the conversions that apply to it:
  timestamp ↔ date, URL and Base64 encode and decode, JSON escape and unescape, upper and lower case,
  blank lines removed, lines joined, and for a link, its tracking parameters (utm_*, spm, fbclid…)
  removed.
- Edit and copy: ⌘E on a history text opens it to change before copying (⌘⏎); the row stays as it
  was.
- Read it whole: ⌘L on a text shows the whole copy in the panel, with a search that marks every
  match (⏎ / ⇧⏎ next and previous); ⌘⏎ copies it, Escape goes back.

**Snippets**

- Kept text and files, edited in place (⌘E), reordered by drag or ⌘[ / ⌘].

**Menu bar**

- Pause recording for 15 minutes, an hour or until resumed; ignore the next copy.
- Clear the history of the last 15 minutes, the last hour or today, with undo for ten minutes.
- Quick switches for spacing, paste after copy and the copy sound.
- The icon shows a tick when a copy is recorded and a pause mark while paused.

**Other**

- The panel can open at the text caret of the app in front (a setting), where the app says where its
  caret is, and by the pointer where it does not.
- Settings in pages with search; per-kind choice and order of the row buttons; statistics of
  copies per day, per app, and the most repeated copies.
- Chinese and English interface, following the system or chosen in the settings.
- Signed self-updates from this repository's releases; backup and restore of snippets and settings,
  and of the history with its pictures when asked, to move to another Mac.

## Install

With [Homebrew](https://brew.sh):

```bash
brew tap szluyu99/clipdeck https://github.com/szluyu99/clipdeck
brew trust --cask szluyu99/clipdeck/clipdeck
brew install --cask clipdeck
```

Homebrew 7 loads casks from third-party taps only once they are trusted (the second line).

Or download from [Releases](https://github.com/szluyu99/clipdeck/releases):

| Platform | File |
|---|---|
| macOS (universal) | `clipdeck-<version>.dmg` |
| Windows | `clipdeck-setup-<version>-<arch>.exe`, `ClipDeck-portable-<arch>.exe` |
| Linux | `.deb`, `.rpm`, `.tar.gz` |

The macOS app is signed with a self-signed certificate, not an Apple Developer ID. A downloaded copy
must be allowed once in System Settings → Privacy & Security, or with
`xattr -dr com.apple.quarantine /Applications/ClipDeck.app`; the Homebrew install does not need
this. Windows and Linux builds are cross-compiled and untested on real machines.

After the first launch, press ⌘⇧Space to open the panel. Pasting into other apps needs the
Accessibility permission, which the app requests when first needed.

## Shortcuts

| Action | Keys |
|---|---|
| Open or close the panel | ⌘⇧Space (configurable) |
| Open on the snippets | none by default (configurable) |
| Copy / copy and paste | ⏎ / ⌘⏎ (order set in settings) |
| Copy a formatted text plain (or formatted, with plain text set) | ⇧⏎ |
| Text: copy spaced or as written · picture: copy as PNG file · several rows: paste one by one | ⌥⏎ |
| Choose several rows | ⇧↑ ⇧↓, ⇧-click |
| Choose row N; again to copy | ⌘1 – ⌘9 |
| History / snippets | Tab, ⇧Tab |
| Search | ⌘F |
| Keep as snippet / new snippet / edit snippet | ⌘S / ⌘N / ⌘E (⌘R) |
| Edit a history text, then copy | ⌘E, then ⌘⏎ (⇧⌘⏎ the other way) |
| Copy As menu of the chosen row | ⌘K, then ↑ ↓ ⏎ |
| Read a text whole | ⌘L, then ⌘⏎ to copy |
| Pin / delete | ⌘P / ⌘D |
| Open (link, file, picture) | ⌘O |
| Reveal in Finder / Quick Look / copy paths | ⌘R / ⌘L / ⌥⌘C (files; ⌘L also pictures) |
| Move a snippet | ⌘[ / ⌘] |
| Zoom | ⌘+ / ⌘- / ⌘0 |
| Clear the search, selection or filter, then close the panel | Esc |
| Close the panel | ⌘W |
| Settings | ⌘, |

## Data

Everything stays on the machine, in `~/Library/Application Support/ClipDeck/`: `snippets.db`
holds the history, snippets, settings and statistics; `images/` holds pictures with a 128-pixel
thumbnail beside each. The store is an append-only log ([buntdb](https://github.com/tidwall/buntdb)):
a copy appends one row rather than rewriting the history, a crash can cut off only the last write,
and the log is compacted when it has grown. A `snippets.json` from an older version is moved into
it at the first launch and kept as `snippets.json.bak`.

## Development

Go 1.27 or later. The MyGo CLI is pinned in `go.mod` as a Go tool.

```bash
go test ./...                    # headless tests; views are built by ui.NewTester
go run .                         # run from source
go tool mygo build               # package for this platform, into dist/
go tool mygo generate .          # regenerate locales/catalog_gen.go after editing a catalog
go test -bench . -run xxx        # benchmarks, including a 5000-copy history (bench_big_test.go)
./scripts/mac-test.sh            # real-machine checks: clipboard, keys, menu bar, pasting
```

`scripts/dev-app.sh` builds **ClipDeck Dev** (`dist/ClipDeck Dev.app`), which runs beside the
installed app with its own identifier, store, shortcut (⌘⇧B) and an orange icon. It is signed with
the `ClipDeck Dev Signing` certificate named in [mygo.json](mygo.json), so the Accessibility
permission survives rebuilds. `CLIPDECK_DEV=1 go tool mygo dev` runs the source under the Dev name,
store, shortcut and menu bar icon, and rebuilds on change; the Dev bundle identifier and app icon
(made by `scripts/devicon.go`) come only from `dev-app.sh`.

Interface text lives in [locales/](locales/): [zh-Hans.json](locales/zh-Hans.json) is the source,
[en.json](locales/en.json) the translation. The generated accessors are committed.

### Code layout

| File | Contents |
|---|---|
| [main.go](main.go) | entry point, app state, startup |
| [panel.go](panel.go) | panel window: placement, size, show and hide |
| [view.go](view.go) | panel drawing and keys |
| [rows.go](rows.go) | list building, filtering, row text and ages |
| [filter.go](filter.go), [when.go](when.go) | the filter bar: kinds, source app, span of days |
| [match.go](match.go), [highlight.go](highlight.go) | search matching and highlighting |
| [card.go](card.go) | hover preview |
| [copy.go](copy.go), [richcopy.go](richcopy.go) | copy, paste, sound; formatting kept with a text |
| [takecopy.go](takecopy.go) | recording copies from the clipboard |
| [model.go](model.go) | the store's types, loading and saving, history operations |
| [store.go](store.go), [storewrite.go](storewrite.go), [storedb.go](storedb.go) | hotkey registration, history limit and clearing; saving beside the main thread; the store's log |
| [kinds.go](kinds.go), [link.go](link.go) | colours, links, JSON and paths |
| [linktitle.go](linktitle.go) | fetching link titles (never on the local network) |
| [files.go](files.go), [picturefile.go](picturefile.go), [pictureformats.go](pictureformats.go) | copied files; pictures copied as files, Markdown, data URLs and JPEG |
| [images.go](images.go), [prune.go](prune.go) | pictures, thumbnails, cleanup |
| [ocr.go](ocr.go), [ocr_darwin.go](ocr_darwin.go) | reading the text in pictures, for search |
| [merge.go](merge.go), [queue.go](queue.go) | copying several rows as one; pasting them one by one |
| [spacing.go](spacing.go), [textforms.go](textforms.go) | spacing between Chinese and English; a text's other forms |
| [pause.go](pause.go) | pausing, ignoring a copy, clearing recent copies |
| [ignore.go](ignore.go) | apps whose copies are not recorded |
| [menubar.go](menubar.go) | menu bar icon and menu |
| [caret_darwin.go](caret_darwin.go) | where the text caret of the app in front is |
| [source.go](source.go), [conceal.go](conceal.go), [access.go](access.go) | source app of a copy; concealed copies; Accessibility permission |
| [toast.go](toast.go), [copyflash.go](copyflash.go), [theme.go](theme.go), [numbers.go](numbers.go) | toasts, copied mark, appearance, row numbers |
| [rowbuttons.go](rowbuttons.go), [rowactions.go](rowactions.go) | row buttons: model and drawing |
| [settings.go](settings.go), [settingspages.go](settingspages.go), [buttonsettings.go](buttonsettings.go) | settings window, pages, search, row-button page |
| [stats.go](stats.go) | statistics |
| [editor.go](editor.go) | snippet editor; editing a history text before copying it |
| [backup.go](backup.go) | export and import |
| [updates.go](updates.go) | self-update |
| [hotkey.go](hotkey.go), [labels.go](labels.go), [language.go](language.go), [welcome.go](welcome.go), [quit.go](quit.go) | shortcuts, cached labels, language, first launch, quitting |
| `*_darwin.go`, `*_other.go` | platform code: sound, paste, files, app and file icons |
| [Casks/clipdeck.rb](Casks/clipdeck.rb) | Homebrew cask |

## Releasing

1. Set `version` in [mygo.json](mygo.json) and add a `## x.y.z` section to
   [CHANGELOG.md](CHANGELOG.md); the update prompt shows that section.
2. Commit, then push a tag: `git tag vX.Y.Z && git push origin vX.Y.Z`.

[release.yml](.github/workflows/release.yml) tests, builds all platforms, publishes the release and
updates the Homebrew cask on `main`. Run manually, it builds the version in `mygo.json` as artifacts
without publishing.

Repository secrets:

| Secret | Purpose |
|---|---|
| `MYGO_UPDATER_PRIVATE_KEY` | signs update manifests; installed apps accept only updates signed with it |
| `MACOS_SIGNING_CERT`, `MACOS_SIGNING_CERT_PASSWORD` | base64 `.p12` of the self-signed code-signing certificate, and its password |

A stable certificate keeps the Accessibility permission across updates; without it the build is
signed ad hoc and each update asks again. The workflow signs only with an identity named
`ClipDeck Release Signing`. To renew it, create a certificate of that name with critical Key Usage
and Extended Key Usage "Code Signing", export it as `.p12`, and replace both secrets.

## Licence

MIT. [MyGo](https://github.com/egoist/mygo) is MIT too.
