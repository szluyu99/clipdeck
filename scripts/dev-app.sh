#!/bin/sh
# Builds ClipDeck from the source as an app of its own — ClipDeck Dev, with an
# icon of another colour — so that a build made to try a change runs beside
# the app the user installed, keeps its own copies and is not mistaken for it.
#
# What makes the two different app is set here rather than in mygo.json, which
# describes the app the releases publish: this builds that app whole, as
# `mygo build` makes it, and then patches the copy it keeps in ./dist.
#
#	scripts/dev-app.sh          # arm64, into dist/ClipDeck Dev.app
#	scripts/dev-app.sh --run    # …and open it
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

go tool mygo build -platform darwin/arm64 -o "$out" -skip-dmg

app="$root/dist/ClipDeck Dev.app"
plist="$app/Contents/Info.plist"
rm -rf "$app"
mkdir -p "$root/dist"
cp -R "$out/darwin-arm64/ClipDeck.app" "$app"

# The name, the display name and the identifier: the name is the key of the
# single instance lock and the directory the store is kept in, the identifier
# what the system files the app's permissions under, both of which the
# installed app already has.
set_plist() {
	/usr/libexec/PlistBuddy -c "Delete :$1" "$plist" >/dev/null 2>&1 || true
	/usr/libexec/PlistBuddy -c "Add :$1 string $2" "$plist"
}
set_plist CFBundleName "ClipDeck Dev"
set_plist CFBundleDisplayName "ClipDeck Dev"
set_plist CFBundleIdentifier "dev.luzhenyu.clipdeck.dev"
set_plist CFBundleExecutable "ClipDeck Dev"
mv "$app/Contents/MacOS/ClipDeck" "$app/Contents/MacOS/ClipDeck Dev"

# What the app reads at launch, in place of an environment a Finder launch does
# not give it, to know it is a build of the source: see isDevBuild in main.go.
: > "$app/Contents/Resources/clipdeck-dev"

# The icon, in its other colours, rendered at every size the Finder asks for.
iconset="$out/devicon.iconset"
go run ./scripts/devicon.go -in resources/icon.png -out "$iconset"
iconutil -c icns "$iconset" -o "$app/Contents/Resources/AppIcon.icns"

# Signing replaces the whole bundle, so it is signed once it is complete, with
# the certificate mygo.json names: an app signed that way keeps its identity
# across builds, so the Accessibility permission a build is granted holds for
# the next one, where an ad hoc signature names the file and every build is
# another app to the system.
signing=$(sed -n 's/.*"signingIdentity": *"\([^"]*\)".*/\1/p' "$root/mygo.json" | head -1)
signing=${signing:--}
codesign --force --sign "$signing" "$app" >/dev/null 2>&1
xattr -cr "$app"

echo "$app"
if [ "${1:-}" = "--run" ]; then
	open "$app"
fi
