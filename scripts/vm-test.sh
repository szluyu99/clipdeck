#!/bin/bash
# Runs mac-test.sh in a macOS virtual machine rather than on this Mac: the VM
# has a screen, a keyboard, a pointer and a clipboard of its own, so the keys
# the test sends and the copies it makes never reach the person using this
# one. It uses Tart (https://github.com/cirruslabs/tart) and a Cirrus Labs
# macOS image, which has Tart's guest agent for running commands in it.
#
#	scripts/vm-test.sh             # build here, test in the VM, stop it
#	scripts/vm-test.sh --keep-vm   # leave the VM running after
#	scripts/vm-test.sh --gui       # show the VM's screen, to grant permissions
#
# Once, in the VM: System Settings → Privacy & Security → Accessibility allows
# ClipDeck Dev and the guest agent (tart-guest-agent), and the first run's
# question about controlling System Events is answered Allow. Run with --gui
# for that. CLIPDECK_VM names the VM (clipdeck-test).
set -uo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
vm=${CLIPDECK_VM:-clipdeck-test}
keep_vm=0
gui=0
for a in "$@"; do
	case "$a" in
	--keep-vm) keep_vm=1 ;;
	--gui) gui=1 keep_vm=1 ;;
	-h | --help)
		sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*)
		echo "unknown option: $a" >&2
		exit 2
		;;
	esac
done

if ! command -v tart >/dev/null; then
	echo "tart is not installed" >&2
	exit 1
fi
if ! tart list --quiet 2>/dev/null | grep -qx "$vm"; then
	echo "no VM named $vm: tart clone ghcr.io/cirruslabs/macos-tahoe-base:latest $vm" >&2
	exit 1
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/clipdeck-vm-test.XXXXXX")
trap 'rm -rf "$work"' EXIT

echo "building ClipDeck Dev and the test helper…"
if ! "$root/scripts/dev-app.sh" >"$work/build.log" 2>&1; then
	cat "$work/build.log" >&2
	exit 1
fi
mkdir -p "$work/pack/scripts" "$work/pack/dist"
if ! swiftc -O -o "$work/pack/ui" "$root/scripts/macos-test-helpers.swift" 2>"$work/swiftc.log"; then
	cat "$work/swiftc.log" >&2
	exit 1
fi
cp "$root"/scripts/*.sh "$root"/scripts/*.swift "$work/pack/scripts/"
cp -R "$root/dist/ClipDeck Dev.app" "$work/pack/dist/"

started=0
if ! tart list --format json | python3 -c 'import json,sys; sys.exit(0 if any(v["Name"]==sys.argv[1] and v["State"]=="running" for v in json.load(sys.stdin)) else 1)' "$vm"; then
	echo "starting ${vm}…"
	# --no-clipboard: the guest agent shares the clipboard with the Mac by
	# default, so a copy made on the Mac lands in the middle of a check, and
	# the checks' own copies land on the Mac's clipboard.
	if [ "$gui" = 1 ]; then
		tart run --no-clipboard "$vm" >"$work/vm.log" 2>&1 &
	else
		tart run --no-graphics --no-clipboard "$vm" >"$work/vm.log" 2>&1 &
	fi
	started=1
fi
stop_vm() {
	if [ "$started" = 1 ] && [ "$keep_vm" = 0 ]; then
		tart stop "$vm" >/dev/null 2>&1
	fi
	rm -rf "$work"
}
trap stop_vm EXIT

# The guest agent answers once the VM has logged in.
for ((i = 0; i < 120; i++)); do
	tart exec "$vm" true >/dev/null 2>&1 && break
	sleep 2
done
if ! tart exec "$vm" true >/dev/null 2>&1; then
	echo "$vm did not come up" >&2
	cat "$work/vm.log" >&2
	exit 1
fi

echo "copying into ${vm}…"
tart exec "$vm" rm -rf /Users/admin/clipdeck-test
tart exec "$vm" mkdir -p /Users/admin/clipdeck-test
(cd "$work/pack" && tar -czf - .) | tart exec -i "$vm" tar -xzf - -C /Users/admin/clipdeck-test

if [ "$gui" = 1 ]; then
	echo "the VM's screen is open: grant the permissions, then run without --gui"
	exit 0
fi
echo "testing in ${vm}…"
# A UTF-8 locale for the guest's shell: pbcopy in a C locale stores the text
# it is given as MacRoman, which an app reading the clipboard sees, though
# pbpaste reads it back as it was given.
tart exec "$vm" env LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8 CLIPDECK_UI_HELPER=/Users/admin/clipdeck-test/ui \
	bash /Users/admin/clipdeck-test/scripts/mac-test.sh --no-build
