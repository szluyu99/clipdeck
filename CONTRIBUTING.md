# Contributing

ClipDeck aims to feel like part of macOS and to stay small enough to read in an afternoon.
For a large change, open a [discussion](https://github.com/szluyu99/clipdeck/discussions) or an
issue first.

Welcome: bugs reproducible on a real Mac (steps, result, expectation); translations (a new catalog
in `locales/`, then `go tool mygo generate .`; the language list follows the catalogs); and small
usability improvements.

## Conventions

- **One file per concern.** `main.go` holds startup and app state; other code goes in a file named
  after what it does. See [Code layout](README.md#code-layout).
- **No strings in Go source.** User-visible text goes in `locales/zh-Hans.json` (source) and
  `locales/en.json`, followed by `go tool mygo generate .`; the generated `catalog_gen.go` is
  committed.
- **Headless tests.** Views are built with `ui.NewTester` and driven by keys, clicks and frames, with
  no window and no sleeps. A test that can time out with correct code has a race to fix.
- **Keep frames cheap.** Anything computable when the list changes is computed there, not per frame.
  `bench_test.go` and `bench_big_test.go` measure it.
- **Platform code in separate files.** `*_darwin.go` and `*_other.go` share an interface behind a
  build tag; the `_other` variant states plainly what it cannot do.
- **Comments explain why**, not what.

## Checklist

- [ ] `go test ./...`, `go vet ./...` and `gofmt -l .` are clean.
- [ ] `GOOS=linux go build .` and `GOOS=windows go build .` succeed.
- [ ] New text is in both catalogs, and `go tool mygo generate .` was run.
- [ ] New behaviour has a test, or the pull request explains why it needs a real machine.
- [ ] Changes to drawing include benchmark results before and after.

### Real-machine checks

`scripts/mac-test.sh` drives ClipDeck Dev through what a headless test cannot reach: the
system clipboard, keys sent through the window server, the menu bar item, and pasting into
another app — files and pictures copied and copied back, formatting kept and dropped, a copy
changed before it is copied, a picture found by its text, ⌘1–9, a search typed in the field,
the settings over the panel, ⌥⏎ spacing, the panel opening on the newest copy, a queue of ⌘V,
an app not recorded, pausing, clearing recent copies with undo, and the panel opening at the text caret. It runs on a store of its own in a temporary home, so the installed app and the dev store are
left alone, but the test copies do pass through the system clipboard. It needs the
Accessibility permission for the terminal and for ClipDeck Dev; it moves the pointer and
switches the input source to ABC, and puts both back. `--no-build` tests the build already in
`dist/`; `--keep` keeps the temporary home.

On a Mac in use, `scripts/vm-test.sh` runs the same checks in a macOS virtual machine
([Tart](https://github.com/cirruslabs/tart), a Cirrus Labs image), which has its own keyboard, pointer
and clipboard: the person at the Mac keeps working. The build is made here and copied in. Once, in the
VM, Accessibility must allow ClipDeck Dev and tart-guest-agent, and System Events must be allowed;
`scripts/vm-test.sh --gui` opens the VM's screen for that.

## Updates and signing

Update manifests are signed with `MYGO_UPDATER_PRIVATE_KEY`, kept only in the repository secrets;
the public key is in [mygo.json](mygo.json). Installed apps accept only updates signed with it, so
losing it strands them and leaking it lets anyone ship code to them. A build without it still
produces installers, but nothing can update into them. The macOS signing certificate is described in
[Releasing](README.md#releasing).

The update notes are the version's section of [CHANGELOG.md](CHANGELOG.md); a version needs its
`## x.y.z` section before it is tagged.

### Testing an update locally

With `CLIPDECK_UPDATE_FEED` set to a directory, the whole update path (check, window, notes,
download, signature, relaunch) uses it instead of the releases:

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/Library/Application\ Support/mygo/update-keys/mygo-update.key)" \
  go tool mygo build -skip-dmg -o /tmp/feed
CLIPDECK_UPDATE_FEED=/tmp/feed/darwin-arm64 \
  ./dist/darwin-arm64/ClipDeck.app/Contents/MacOS/ClipDeck
```

Raise `version` in `/tmp/feed/darwin-arm64/update-darwin-arm64.json` and "Check for Updates…"
offers it. The app picks the manifest for the platform it was built for (`darwin-universal` for a
universal build); `CLIPDECK_UPDATE_TARGET` overrides it.

## Licence

Contributions are under the [MIT licence](LICENSE).
