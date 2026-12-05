# Changing ClipDeck

Thanks for looking. This is a small app with one rule that matters: it should feel like something
macOS shipped, and stay small enough to read in an afternoon.

## Before you start

```bash
go test ./...        # must pass
go vet ./...
go tool mygo build   # must build
```

Go 1.27 or later. Nothing else to install: the MyGo CLI is a Go tool pinned in `go.mod`.

## What is welcome

- Bugs, especially ones you can reproduce on a real Mac. Say what you did, what happened, and what
  you expected.
- Translations. There are two catalogs in `locales/`; a third is a new file and a row in the
  settings, and nothing else.
- Small things that make the app better to use: a shortcut that does not exist yet, a place where
  the panel does not say enough.

## What to check first

- [Discuss](https://github.com/szluyu99/clipdeck/discussions) or an issue, before a large change.
  This is a product with opinions about its interface; a big pull request that goes another way is
  a waste of your time.

## The shape of the code

`main.go` holds the entry point and the app's fields; everything else is a file named after what it
does (`panel.go`, `rows.go`, `settings.go`, …) — see the table in the [README](README.md#layout-of-the-code).
Keep it that way rather than growing `main.go`, and keep a new file's name boring.

Some habits this code has, which a pull request should follow:

- **Words come from the catalogs.** No user-visible string is written in the Go source; it goes in
  `locales/zh-Hans.json` (the source) and `locales/en.json`, then `go tool mygo generate .`. The
  generated `catalog_gen.go` is committed.
- **Tests are headless.** A view is built by `ui.NewTester` and driven by keys, clicks and frames,
  with no window and no sleeping. A test that can time out while the code is right has a race to
  fix, not a timeout to raise — see `TestTheChoiceAnimatesItsColour` and the hover tests.
- **The hot path is a frame.** Whatever can be worked out when the list changes (a folded line, an
  age, a number, a message) is worked out there rather than on every frame, and the benchmarks in
  `bench_test.go` are how that is checked. Run them with `go test -bench . -run xxx`.
- **Platform differences are files.** `sound_darwin.go`/`sound_other.go`,
  `paste_darwin.go`/`paste_other.go`: a build tag, the same small interface, and the `_other` one
  saying plainly that it cannot.
- **Comments say why.** The code says what it does by itself; a comment earns its place by
  explaining the reason something surprising is the way it is.

## A change's checklist

- [ ] `go test ./...` and `go vet ./...` pass, and the cross-compiles build
      (`GOOS=linux go build .`, `GOOS=windows go build .`).
- [ ] New words are in both catalogs, and `go tool mygo generate .` was run.
- [ ] A new behaviour has a test, or the pull request says why testing it needs a real machine.
- [ ] `gofmt -l .` is empty.
- [ ] If it touches a frame, the benchmarks did not get worse (say so in the pull request).

## Releases and the update key

Builds sign their update manifests with `MYGO_UPDATER_PRIVATE_KEY`, which lives in the repository's
secrets and nowhere else; the Mac app is signed with the certificate in `MACOS_SIGNING_CERT` (see
the README's Releasing). Without it a build still makes installers, but nothing can update into
it, so a release made without it reaches only people who download by hand.

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/Library/Application\ Support/mygo/update-keys/mygo-update.key)" \
  go tool mygo build
```

The public key is in [`mygo.json`](mygo.json). Installed apps accept only updates signed with the
matching secret: losing it strands them, and anyone who has it can ship code to them. The release
notes an update shows are the version's section of [CHANGELOG.md](CHANGELOG.md), which is why a
version needs its `## x.y.z` section before it is tagged.

### Trying an update without publishing one

The whole update path — the check, the window, the notes, the download, the signature, the
relaunch — runs against a directory instead of the releases when `CLIPDECK_UPDATE_FEED` names one:

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/Library/Application\ Support/mygo/update-keys/mygo-update.key)" \
  go tool mygo build -skip-dmg -o /tmp/feed          # a build with signed update files
CLIPDECK_UPDATE_FEED=/tmp/feed/darwin-arm64 \
  ./dist/darwin-arm64/ClipDeck.app/Contents/MacOS/ClipDeck
```

Raise `version` in the manifest the build wrote (`/tmp/feed/darwin-arm64/update-darwin-arm64.json`)
and "Check for Updates…" offers that version, with its notes, as it would offer a release. Change
the notes in `CHANGELOG.md` to see different ones.

The manifest is named for the platform the app was built for, which the app works out for itself: a
universal macOS app asks for `darwin-universal`, a build of one architecture for its own. Set
`CLIPDECK_UPDATE_TARGET` to say otherwise.

## Licence

By contributing you agree your work is under the [MIT licence](LICENSE).
