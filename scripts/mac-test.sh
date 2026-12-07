#!/bin/bash
# Drives ClipDeck Dev on this Mac through the things only a real machine can
# tell: keys the input method and the window server take part in, the clipboard
# the system owns, the menu bar item that is only there when macOS has room for
# it, and pasting into another app.
#
# Every test runs against a store of its own, in a temporary home, so the app
# the user installed and the dev store they use are not touched — but the
# copies the tests make do pass through the system clipboard, where the
# installed app records them too.
#
#	scripts/mac-test.sh             # build ClipDeck Dev, then test
#	scripts/mac-test.sh --no-build  # test the build already in dist/
#	scripts/mac-test.sh --keep      # leave the temporary home for reading
#
# Needs the Accessibility permission for the app (to type ⌘V into another app)
# and for the terminal (to send keys). The input source is switched to ABC and
# the pointer moved out of the way for the run, and both put back afterwards.
set -uo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

build=1
keep=0
for a in "$@"; do
	case "$a" in
	--no-build) build=0 ;;
	--keep) keep=1 ;;
	-h | --help)
		sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*)
		echo "unknown option: $a" >&2
		exit 2
		;;
	esac
done

app="$root/dist/ClipDeck Dev.app"
exe="$app/Contents/MacOS/ClipDeck Dev"

# Checked before the build: the build replaces the bundle, which a running
# app of it is reading from.
if pgrep -f "ClipDeck Dev.app/Contents/MacOS/ClipDeck Dev" >/dev/null; then
	echo "ClipDeck Dev is already running; quit it and run again." >&2
	exit 1
fi

if [ "$build" = 1 ] || [ ! -x "$exe" ]; then
	echo "building ClipDeck Dev…"
	if ! "$root/scripts/dev-app.sh" >/dev/null; then
		echo "build failed" >&2
		exit 1
	fi
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/clipdeck-mac-test.XXXXXX")
home="$work/home"
store="$home/Library/Application Support/ClipDeck Dev/snippets.json"
mkdir -p "$(dirname "$store")" "$work/feed"
# A store that is read, not made: no welcome, no example snippets, and the
# panel at the top where the screenshots of a failure are easy to read.
# TextEdit, where the queue pastes, is an app not to record: what is copied in
# it stays out of the history.
printf '{"snippets":[],"history":[],"position_mode":"top","ignored_apps":[{"source":"com.apple.TextEdit","source_name":"TextEdit"}]}' >"$store"

app_pid=""
orig_input=""
orig_pointer=""
input_switched=0
pointer_moved=0
revealed=0
te_doc_opened=0

cleanup() {
	# Neither the menu bar nor the input source is the test's to keep.
	if [ "$revealed" = 1 ]; then
		click_hidden_items >/dev/null 2>&1
	fi
	if [ "$input_switched" = 1 ] && [ -n "$orig_input" ] && [ -x "$work/ui" ]; then
		"$work/ui" input "$orig_input" >/dev/null 2>&1
	fi
	if [ "$pointer_moved" = 1 ] && [ -n "$orig_pointer" ] && [ -x "$work/ui" ]; then
		"$work/ui" pointer $orig_pointer >/dev/null 2>&1
	fi
	# The scratch TextEdit documents — the one made, and the one TextEdit
	# opens by itself — deleted unsaved; a document that was open before the
	# run is left alone.
	if [ "$te_doc_opened" = 1 ]; then
		osascript -e 'tell application "TextEdit" to activate' >/dev/null 2>&1
		sleep 0.5
		local name i
		for ((i = 0; i < 5; i++)); do
			frontmost_is com.apple.TextEdit || break
			name=$(osascript -e 'tell application "System Events" to tell process "TextEdit" to get name of window 1' 2>/dev/null)
			case "$name" in
			未命名* | Untitled*) ;;
			*) break ;;
			esac
			grep -qxF "$name" "$work/te-before" 2>/dev/null && break
			# ⌘W asks whether to keep the new document; ⌘⌫ is its Delete.
			key 13 "command down"
			sleep 0.6
			key 51 "command down"
			sleep 0.4
		done
	fi
	if [ "$te_doc_opened" = 1 ] && [ "${textedit_was_running:-1}" = 0 ]; then
		osascript -e 'tell application "TextEdit" to quit' >/dev/null 2>&1
	fi
	if [ -n "$app_pid" ]; then
		kill "$app_pid" 2>/dev/null
		for ((i = 0; i < 20; i++)); do
			kill -0 "$app_pid" 2>/dev/null || break
			sleep 0.1
		done
		kill -9 "$app_pid" 2>/dev/null
		wait "$app_pid" 2>/dev/null
	fi
	if [ "$keep" = 1 ]; then
		echo "kept: $work"
	else
		rm -rf "$work"
	fi
}
trap cleanup EXIT

# ---- saying what happened ------------------------------------------------

passed=0
failed=0
ok() {
	passed=$((passed + 1))
	printf 'ok   %s\n' "$*"
}
bad() {
	failed=$((failed + 1))
	printf 'FAIL %s\n' "$*"
}

# ---- the clipboard and the store ----------------------------------------

copy() { printf '%s' "$1" | pbcopy; }

# Files copied as the Finder copies them: shown selected in a Finder window,
# and ⌘C. The Finder writes an item per file.
copy_files_finder() {
	local list="" p
	for p in "$@"; do
		list="$list, POSIX file \"$p\""
	done
	osascript -e "with timeout of 20 seconds
tell application \"Finder\"
	activate
	reveal {${list#, }}
end tell
end timeout" >/dev/null 2>&1 || return 1
	wait_until 5 frontmost_is com.apple.finder || return 1
	sleep 0.5
	key 8 "command down" # ⌘C
}

# Files copied as an app that writes only the legacy list does: the helper
# declares NSFilenamesPboardType with every path, and macOS makes fewer items
# than files from it. ClipDeck reads the list itself for these.
copy_files_list() {
	[ -x "$work/ui" ] || return 1
	"$work/ui" files "$@"
}
copy_png() {
	osascript -l JavaScript - "$1" >/dev/null <<'JXA'
ObjC.import("AppKit")
function run(argv) {
	var pb = $.NSPasteboard.generalPasteboard
	pb.clearContents
	return pb.setDataForType($.NSData.dataWithContentsOfFile(argv[0]), "public.png")
}
JXA
}
# copy_rich puts text on the clipboard with its HTML, as a browser does.
copy_rich() {
	osascript -l JavaScript - "$1" "$2" >/dev/null <<'JXA'
ObjC.import("AppKit")
function run(argv) {
	var pb = $.NSPasteboard.generalPasteboard
	pb.clearContents
	pb.setStringForType(argv[1], "public.html")
	return pb.setStringForType(argv[0], "public.utf8-plain-text")
}
JXA
}
# clip_html prints the HTML on the clipboard, if there is any.
clip_html() {
	osascript -l JavaScript -e 'ObjC.import("AppKit"); var s = $.NSPasteboard.generalPasteboard.stringForType("public.html"); s.isNil() ? "" : ObjC.unwrap(s)'
}
# clip_files prints the paths of the files on the clipboard, one a line.
clip_files() {
	osascript -l JavaScript <<'JXA'
ObjC.import("AppKit")
var got = $.NSPasteboard.generalPasteboard.readObjectsForClassesOptions($.NSArray.arrayWithObject($.NSURL), $())
var out = []
if (!got.isNil()) for (var i = 0; i < got.count; i++) out.push(ObjC.unwrap(got.objectAtIndex(i).path))
out.join("\n")
JXA
}
# clip_has_png reports whether the clipboard holds a picture.
clip_has_png() {
	[ "$(osascript -l JavaScript -e 'ObjC.import("AppKit"); var d = $.NSPasteboard.generalPasteboard.dataForType("public.png"); d.isNil() ? "no" : String(d.length)')" != no ]
}

# q asks the store: has BODY, count, countbody BODY, bodies.
q() {
	python3 - "$store" "$@" <<'PY'
import json
import sys

path, cmd = sys.argv[1], sys.argv[2]


def read_log(p):
    # The store's log, buntdb's: RESP commands, SET key value and DEL key,
    # the last of a key winning.
    keys = {}
    data = open(p, "rb").read()
    i = 0
    try:
        while i < len(data):
            assert data[i:i + 1] == b"*"
            j = data.index(b"\r\n", i)
            n = int(data[i + 1:j])
            i = j + 2
            args = []
            for _ in range(n):
                j = data.index(b"\r\n", i)
                size = int(data[i + 1:j])
                args.append(data[j + 2:j + 2 + size].decode())
                i = j + 2 + size + 2
            if args[0].lower() == "set":
                keys[args[1]] = args[2]
            elif args[0].lower() == "del":
                keys.pop(args[1], None)
    except (ValueError, AssertionError, IndexError):
        pass  # a command cut short, as the app reads it
    store = json.loads(keys.get("s", "{}"))
    rows = [json.loads(v) for k, v in keys.items() if k.startswith("h:")]
    rows.sort(key=lambda x: x.get("Updated", ""), reverse=True)
    store["history"] = rows
    return store


try:
    store = read_log(path[:-len(".json")] + ".db")
except Exception:
    store = {}
bodies = [x.get("Body", "") for x in (store.get("history") or [])]

if cmd == "has":
    sys.exit(0 if sys.argv[3] in bodies else 1)
elif cmd == "count":
    print(len(bodies))
elif cmd == "countbody":
    print(bodies.count(sys.argv[3]))
elif cmd == "bodies":
    print(json.dumps(bodies, ensure_ascii=False))
elif cmd == "hasfile":
    sys.exit(0 if any(sys.argv[3] in (x.get("files") or []) for x in (store.get("history") or [])) else 1)
elif cmd == "hasfiles":
    # One row holding these files, all of them and no others.
    want = sorted(sys.argv[3:])
    sys.exit(0 if any(sorted(x.get("files") or []) == want for x in (store.get("history") or [])) else 1)
elif cmd == "images":
    print(sum(1 for x in (store.get("history") or []) if x.get("image")))
elif cmd == "rich":
    sys.exit(0 if any(x.get("Body") == sys.argv[3] and x.get("html") for x in (store.get("history") or [])) else 1)
elif cmd == "imagetext":
    sys.exit(0 if any(sys.argv[3].lower() in (x.get("image_text") or "").lower() for x in (store.get("history") or [])) else 1)
else:
    sys.exit(2)
PY
}

# wait_until seconds cmd…: cmd until it holds, or false.
wait_until() {
	local seconds=$1 i
	shift
	for ((i = 0; i < seconds * 5; i++)); do
		"$@" && return 0
		sleep 0.2
	done
	return 1
}

test_cleared() { [ "$(q count)" = 0 ]; }
test_restored() { [ "$(q bodies)" = "$before" ]; }

# ---- keys, windows and the menu bar ------------------------------------

key() { # key code [modifiers, as System Events names them]
	local code=$1 using=""
	if [ $# -gt 1 ]; then using=" using {$2}"; fi
	osascript -e "tell application \"System Events\" to key code $code$using" >/dev/null 2>&1
}

frontmost_is() {
	[ "$(osascript -e 'tell application "System Events" to get bundle identifier of first process whose frontmost is true' 2>/dev/null)" = "$1" ]
}

wins() {
	osascript -e 'tell application "System Events" to tell process "ClipDeck Dev" to get count of windows' 2>/dev/null || echo 0
}

panel_up() { [ "$(wins)" -ge 1 ]; }

activate_app() {
	osascript -e 'tell application id "dev.luzhenyu.clipdeck.dev" to activate' >/dev/null 2>&1
	sleep 0.3
}

# open_panel calls the panel up — the keys that go to it next are the app's,
# which needs it in front, not only on screen.
open_panel() {
	activate_app
	if ! panel_up; then
		key 11 "command down, shift down"
	fi
	wait_until 5 panel_up || return 1
	# Activation is asynchronous: a key sent before it arrives goes to the app
	# that was in front, and the panel never sees it.
	wait_until 5 frontmost_is dev.luzhenyu.clipdeck.dev
}

# select_first puts the choice on the first row, whatever the pointer rested
# on: an arrow at the top stays at the top, and the keyboard taking over
# stops the hover from choosing a row again.
select_first() {
	osascript -e 'tell application "System Events"
		repeat 15 times
			key code 126
		end repeat
	end tell' >/dev/null 2>&1
	sleep 0.2
}

# The menu bar item is hidden when the bar is full, and macOS puts the hidden
# ones behind a button of MenuBarAgent until it is clicked.
menu_bars() {
	osascript -e 'tell application "System Events" to tell process "ClipDeck Dev" to get count of menu bars' 2>/dev/null || echo 0
}

status_item_up() { [ "$(menu_bars)" -ge 2 ]; }

click_hidden_items() {
	osascript -e 'tell application "System Events" to tell process "MenuBarAgent"
		set es to UI elements of menu bar 1
		repeat with e in es
			if (role of e as text) is "AXButton" then
				perform action "AXPress" of e
				exit repeat
			end if
		end repeat
	end tell'
}

ensure_status_item() {
	if status_item_up; then return 0; fi
	click_hidden_items >/dev/null 2>&1
	revealed=1
	wait_until 5 status_item_up
}

# The menu's own actions, by the names of their items in either language.
cat >"$work/menu.applescript" <<'APPLESCRIPT'
on run argv
	set act to item 1 of argv
	tell application "System Events" to tell process "ClipDeck Dev"
		if (count of menu bars) < 2 then return "no menu bar item"
		click menu bar item 1 of menu bar 2
		delay 0.6
		set m to menu 1 of menu bar item 1 of menu bar 2
		if act is "pause15" then
			set hit to my findItem(m, {"暂停记录", "Pause Recording"})
			if hit = missing value then return "no pause item"
			click hit
			delay 0.5
			set good to my clickNamed(menu 1 of hit, {"15 分钟", "For 15"})
			if good is false then return "no 15 minute item"
		else if act is "resume" then
			set good to my clickNamed(m, {"恢复记录", "Resume Recording"})
			if good is false then return "no resume item"
		else if act is "clearToday" then
			set hit to my findItem(m, {"清除最近的记录", "Clear Recent Copies"})
			if hit = missing value then return "no clear item"
			click hit
			delay 0.5
			set good to my clickNamed(menu 1 of hit, {"今天", "Today"})
			if good is false then return "no today item"
		else if act is "undo" then
			set good to my clickNamed(m, {"撤销清除", "Undo Clear"})
			if good is false then return "no undo item"
		else
			return "unknown action"
		end if
	end tell
	return "ok"
end run

on findItem(theMenu, candidates)
	tell application "System Events" to set es to menu items of theMenu
	repeat with e in es
		set n to ""
		try
			set n to name of e as text
		end try
		repeat with cand in candidates
			if n starts with (cand as text) then return e
		end repeat
	end repeat
	return missing value
end findItem

on clickNamed(theMenu, candidates)
	set hit to my findItem(theMenu, candidates)
	if hit = missing value then return false
	tell application "System Events" to click hit
	return true
end clickNamed
APPLESCRIPT

menu_now() { osascript "$work/menu.applescript" "$1" 2>&1; }

# The item's tooltip says when recording is paused; a click on the menu is
# answered a moment after the AppleScript returns, so the tooltip is what says
# the pause is in effect before a copy is made.
tooltip() {
	osascript -e 'tell application "System Events" to tell process "ClipDeck Dev" to get value of attribute "AXHelp" of menu bar item 1 of menu bar 2' 2>/dev/null
}
paused_tip() {
	case "$(tooltip)" in
	*已暂停记录* | *"recording paused"*) return 0 ;;
	esac
	return 1
}
recording_tip() {
	case "$(tooltip)" in
	*已暂停记录* | *"recording paused"*) return 1 ;;
	esac
	return 0
}

# ---- a Latin input source, pointer out of the way ----------------------

# The pointer resting on a row chooses it (the hover card does), which would
# change what the next key copies: it is put in a corner for the run, and put
# back after. The input source likewise.
# A helper built elsewhere is used as it is: a Mac with no Swift — a test
# machine, the VM vm-test.sh runs — has none to build it with.
if [ -x "${CLIPDECK_UI_HELPER:-}" ]; then
	cp "$CLIPDECK_UI_HELPER" "$work/ui"
fi
if [ -x "$work/ui" ] || { command -v swiftc >/dev/null 2>&1 &&
	swiftc -O -o "$work/ui" "$root/scripts/macos-test-helpers.swift" 2>"$work/swiftc.log"; }; then
	orig_input=$("$work/ui" input)
	if [ "$orig_input" != "com.apple.keylayout.ABC" ] &&
		"$work/ui" input com.apple.keylayout.ABC >/dev/null 2>&1; then
		input_switched=1
	fi
	orig_pointer=$("$work/ui" pointer)
	if [ -n "$orig_pointer" ] && "$work/ui" pointer 10 10 >/dev/null 2>&1; then
		pointer_moved=1
	fi
fi

# ---- the app, on a store of its own ------------------------------------

# An empty update feed: a development build is older than every release, and
# the update window it would offer takes the keys from the panel.
HOME="$home" CLIPDECK_UPDATE_FEED="$work/feed" "$exe" >"$work/app.log" 2>&1 &
app_pid=$!

sleep 1
if ! kill -0 "$app_pid" 2>/dev/null; then
	echo "ClipDeck Dev exited at launch:" >&2
	cat "$work/app.log" >&2
	exit 1
fi

# The copies the tests make are heard as made in the app in front: the Finder,
# not TextEdit, which is an app not to record.
front_finder() {
	osascript -e 'tell application "Finder" to activate' >/dev/null 2>&1
	wait_until 5 frontmost_is com.apple.finder
}
front_finder

# ---- 1. a copy is recorded --------------------------------------------

# The app watches the clipboard once it is up: a copy made in the moment it
# starts is a change it may not have seen, so the first copies are a warm-up.
warm_up() {
	local i probe
	for ((i = 0; i < 10; i++)); do
		probe="启动就绪-$i-$RANDOM"
		copy "$probe"
		if wait_until 2 q has "$probe"; then return 0; fi
		sleep 0.3
	done
	return 1
}
if ! warm_up; then
	bad "the app never started recording copies"
fi

text1="测试记录-$RANDOM"
copy "$text1"
if ! wait_until 5 q has "$text1"; then
	# One change may be missed on a busy machine; the next one should not be.
	copy "$text1"
fi
if wait_until 5 q has "$text1"; then
	ok "a copied text is recorded"
else
	bad "a copied text is not recorded"
fi

# ---- 1b. files from the Finder, and a picture --------------------------

# Where the files are, with no link in the path: the Finder's copy names a
# file by its reference, which is read back as the real path.
mkdir -p "$work/files"
files_dir=$(cd "$work/files" && pwd -P)
f1="$files_dir/报告 一.txt"
f2="$files_dir/notes.md"
f3="$files_dir/third.csv"
printf 'one' >"$f1"
printf 'two' >"$f2"
printf 'three' >"$f3"
# An app that writes only the legacy list comes first: its row is the third
# from the top once the Finder's files and the picture are copied after it.
if copy_files_list "$f1" "$f2" "$f3"; then
	if wait_until 5 q hasfiles "$f1" "$f2" "$f3"; then
		ok "files an app writes only as a list are recorded whole"
	else
		bad "the list of three files was not recorded whole: $(q bodies)"
	fi
else
	bad "the helper could not write a list of files"
fi
if copy_files_finder "$f1" "$f2" && wait_until 5 q hasfiles "$f1" "$f2"; then
	ok "files copied in the Finder are recorded as files"
else
	bad "copied files were not recorded: $(q bodies)"
fi
# A picture of a few pixels, made here: a PNG of 4×4 red.
python3 - "$work/red.png" <<'PY'
import struct, sys, zlib
w = h = 4
raw = b"".join(b"\x00" + b"\xff\x00\x00" * w for _ in range(h))
def chunk(t, d):
    return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d) & 0xffffffff)
png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b"")
open(sys.argv[1], "wb").write(png)
PY
images_before=$(q images)
copy_png "$work/red.png"
images_now() { [ "$(q images)" -gt "$images_before" ]; }
if wait_until 5 images_now; then
	ok "a copied picture is recorded"
else
	bad "a copied picture was not recorded"
fi
# Copied back from the panel: the picture is the first row, the files the second.
if open_panel; then
	select_first
	key 36
	sleep 0.7
	if clip_has_png; then
		ok "⏎ on a picture puts the picture on the clipboard"
	else
		bad "⏎ on a picture left no picture on the clipboard"
	fi
	open_panel
	select_first
	key 125
	sleep 0.2
	key 36
	sleep 0.7
	got=$(clip_files)
	# In the order the Finder chose them, which is its own.
	if [ "$(printf '%s\n' "$got" | sort)" = "$(printf '%s\n%s\n' "$f1" "$f2" | sort)" ]; then
		ok "⏎ on files puts the files back on the clipboard"
	else
		bad "⏎ on files put [$got] on the clipboard"
	fi
else
	bad "the panel did not open for the files and the picture"
fi

# ---- 1c. ⌘2 chooses the second row, and again copies it ----------------

# A row the panel copied is the newest again: the files are first now, the
# picture second.

if open_panel; then
	select_first
	key 19 "command down" # ⌘2
	sleep 0.3
	key 19 "command down"
	sleep 0.7
	if clip_has_png && [ -z "$(clip_files)" ]; then
		ok "⌘2 twice copies the second row"
	else
		bad "⌘2 twice copied [$(clip_files)] [$(pbpaste)], wanted the picture"
	fi
else
	bad "the panel did not open for ⌘2"
fi

# ---- 1d. a search typed in the field --------------------------------

front_finder
copy "搜索目标-alpha"
wait_until 5 q has "搜索目标-alpha"
copy "其他内容-beta"
wait_until 5 q has "其他内容-beta"
if open_panel; then
	osascript -e 'tell application "System Events" to keystroke "alpha"' >/dev/null 2>&1
	sleep 0.6
	key 36
	sleep 0.7
	got=$(pbpaste)
	if [ "$got" = "搜索目标-alpha" ]; then
		ok "a search typed in the panel finds the copy, and ⏎ copies it"
	else
		bad "after searching [alpha] ⏎ copied [$got]"
	fi
else
	bad "the panel did not open for the search"
fi

# ---- 1e. the settings open over the panel, and Escape gives the keys back -

settings_up() {
	osascript -e 'tell application "System Events" to tell process "ClipDeck Dev" to get name of every window' 2>/dev/null |
		grep -Eq '设置|Settings'
}
if open_panel; then
	key 43 "command down" # ⌘,
	if wait_until 5 settings_up; then
		ok "⌘, opens the settings"
		key 53
		sleep 0.6
		if settings_up; then
			bad "Escape did not close the settings"
		else
			ok "Escape closes the settings"
		fi
	else
		bad "⌘, did not open the settings"
	fi
	# The Escape that closed the settings is not the panel's: it opens, and
	# its keys are its own.
	if open_panel; then
		select_first
		key 36
		sleep 0.7
		# The copy the search found was copied last, and is the newest.
		if [ "$(pbpaste)" = "搜索目标-alpha" ]; then
			ok "the panel takes its keys again after the settings"
		else
			bad "after the settings ⏎ copied [$(pbpaste)], wanted [搜索目标-alpha]"
		fi
	else
		bad "the panel did not open after the settings"
	fi
fi

# ---- 1f. formatting kept, and ⇧⏎ plain ---------------------------------

# The panel away, so that each check below opens it on a fresh list.
put_away() {
	activate_app
	if panel_up; then
		key 13 "command down"
		sleep 0.4
	fi
}
put_away
front_finder
copy_rich "带格式-粗体" "<b>带格式-粗体</b>"
if wait_until 5 q rich "带格式-粗体"; then
	ok "a text copied with HTML is recorded with it"
else
	bad "the HTML of a copy was not kept: $(q bodies)"
fi
if open_panel; then
	select_first
	key 36
	sleep 0.7
	if [ "$(pbpaste)" = "带格式-粗体" ] && clip_html | grep -q "<b>"; then
		ok "⏎ copies a formatted text back with its HTML"
	else
		bad "⏎ copied [$(pbpaste)] with HTML [$(clip_html)]"
	fi
	if open_panel; then
		select_first
		# Shift held as a hand holds it, its own event before the Return: the
		# panel reads it as held while ⏎ goes to the search field.
		osascript -e 'tell application "System Events"
			key down shift
			delay 0.15
			key code 36
			delay 0.1
			key up shift
		end tell' >/dev/null 2>&1
		sleep 0.7
		if [ "$(pbpaste)" = "带格式-粗体" ] && [ -z "$(clip_html)" ]; then
			ok "⇧⏎ copies it plain"
		else
			bad "⇧⏎ copied [$(pbpaste)] with HTML [$(clip_html)]"
		fi
	fi
else
	bad "the panel did not open for the formatting"
fi

# ---- 1g. a history text changed before it is copied --------------------

put_away
front_finder
copy "改后-原文"
wait_until 5 q has "改后-原文"
if open_panel; then
	select_first
	key 14 "command down" # ⌘E
	sleep 0.7
	key 125 "command down" # to the end of the text
	osascript -e 'tell application "System Events" to keystroke "-x"' >/dev/null 2>&1
	sleep 0.3
	key 36 "command down"
	sleep 0.7
	got=$(pbpaste)
	if [ "$got" = "改后-原文-x" ]; then
		ok "⌘E changes a copy, ⌘⏎ copies what it became"
	else
		bad "⌘E then ⌘⏎ copied [$got], wanted [改后-原文-x]"
	fi
	if q has "改后-原文"; then
		ok "the row changed before copying stays as it was"
	else
		bad "the row changed before copying is gone: $(q bodies)"
	fi
else
	bad "the panel did not open to change a copy"
fi

# ---- 1g2. Copy As by the keys, a link without its tracking --------------

put_away
front_finder
copy "https://example.com/a?utm_source=vm&id=3"
wait_until 5 q has "utm_source=vm"
if open_panel; then
	select_first
	key 40 "command down" # ⌘K
	sleep 0.6
	key 125 # the first form: the link without its tracking
	sleep 0.2
	key 36
	sleep 0.7
	got=$(pbpaste)
	if [ "$got" = "https://example.com/a?id=3" ]; then
		ok "⌘K opens Copy As, and it copies a link without its tracking"
	else
		bad "⌘K, ↓, ⏎ copied [$got], wanted [https://example.com/a?id=3]"
	fi
else
	bad "the panel did not open for Copy As"
fi

# ---- 1g3. a copy read whole ---------------------------------------------

put_away
front_finder
long=$(printf 'read-one\nread-two\nread-three\nread-four end-mark')
copy "$long"
wait_until 5 q has "end-mark"
if open_panel; then
	select_first
	key 37 "command down" # ⌘L
	sleep 0.6
	# The search field has the keys: a search, and Enter to its next match,
	# leave the reader up for ⌘⏎.
	osascript -e 'tell application "System Events" to keystroke "read-t"' >/dev/null 2>&1
	sleep 0.3
	key 36
	sleep 0.3
	key 36 "command down" # ⌘⏎ copies it
	sleep 0.7
	got=$(pbpaste)
	if [ "$got" = "$long" ]; then
		ok "⌘L reads a copy whole, searches it, and ⌘⏎ copies it"
	else
		bad "⌘L then ⌘⏎ copied [$got]"
	fi
else
	bad "the panel did not open to read a copy"
fi

# ---- 1h. a picture found by the text in it ----------------------------

put_away
if [ -x "$work/ui" ] && "$work/ui" textpng "$work/words.png" "ClipDeck kiwi7731 识别"; then
	front_finder
	copy_png "$work/words.png"
	# Vision takes a moment the first time it is asked on a machine.
	if wait_until 40 q imagetext kiwi7731; then
		ok "the text in a picture copied is read"
		if open_panel; then
			osascript -e 'tell application "System Events" to keystroke "kiwi7731"' >/dev/null 2>&1
			sleep 0.6
			key 36
			sleep 0.7
			if clip_has_png; then
				ok "a search finds the picture by its text, and ⏎ copies it"
			else
				bad "after searching [kiwi7731] ⏎ copied [$(pbpaste)]"
			fi
		else
			bad "the panel did not open to search a picture"
		fi
	else
		bad "the text in the picture was not read"
	fi
fi

# ---- 2. ⌥⏎ copies a text spaced ---------------------------------------

cn='用Go写的3个工具'
spaced='用 Go 写的 3 个工具'
copy "$cn"
wait_until 5 q has "$cn"
if open_panel; then
	select_first
	key 36 "option down"
	sleep 0.7
	got=$(pbpaste)
	if [ "$got" = "$spaced" ]; then
		ok "⌥⏎ copies [$cn] as [$spaced]"
	else
		bad "⌥⏎ copied [$got], wanted [$spaced]"
	fi
	if [ "$(q countbody "$spaced")" = 0 ]; then
		ok "the spaced copy is not recorded as a new one"
	else
		bad "the spaced copy was recorded as a new one"
	fi
else
	bad "the panel did not open"
fi

# ---- 2b. the panel opens on the newest copy under a still pointer ------

# Where the panel's second row will be, from where the panel is: the pointer
# rests there before the panel opens, and ⏎ still copies the first row.
panel_box() {
	osascript -e 'tell application "System Events" to tell process "ClipDeck Dev"
		set {x, y} to position of window 1
		set {w, h} to size of window 1
		return (x as text) & " " & (y as text) & " " & (w as text) & " " & (h as text)
	end tell' 2>/dev/null
}
if [ -x "$work/ui" ] && open_panel; then
	read -r px py pw _ <<<"$(panel_box)"
	key 13 "command down"
	sleep 0.4
	front_finder
	copy "较早的一条-$RANDOM"
	sleep 0.6
	newest="最新的一条-$RANDOM"
	copy "$newest"
	wait_until 5 q has "$newest"
	"$work/ui" pointer $((px + pw / 2)) $((py + 114)) >/dev/null
	sleep 0.3
	if open_panel; then
		sleep 0.6 # past the hover delay
		key 36
		sleep 0.6
		got=$(pbpaste)
		if [ "$got" = "$newest" ]; then
			ok "the panel opens on the newest copy under a still pointer"
		else
			bad "under a still pointer ⏎ copied [$got], wanted [$newest]"
		fi
	else
		bad "the panel did not open for the pointer check"
	fi
	"$work/ui" pointer 10 10 >/dev/null
fi

# ---- 3. ⇧↓ and ⌥⏎ paste two rows one by one ---------------------------

# Put the panel away while the rows it will paste are copied.
activate_app
if panel_up; then
	key 13 "command down"
	sleep 0.4
fi
# A new row is the first, and ⇧↓ takes the one under it: 之二, then 之一.
front_finder
copy 队列一
wait_until 5 q has 队列一
sleep 0.3
copy 队列二
wait_until 5 q has 队列二
# A frame after the copy is heard: the rows ⇧↓ goes on are the ones it made.
sleep 0.6
if open_panel; then
	select_first
	sleep 0.2
	key 125 "shift down"
	sleep 0.4
	key 36 "option down"
	sleep 0.9
	if ! panel_up; then
		ok "starting a queue puts the panel away"
	else
		bad "the panel stayed up when a queue started"
	fi
else
	bad "the panel did not open for the queue"
fi

textedit_was_running=0
pgrep -x TextEdit >/dev/null && textedit_was_running=1
osascript -e 'tell application "System Events" to tell process "TextEdit" to get name of every window' 2>/dev/null |
	tr ',' '\n' | sed 's/^ *//' >"$work/te-before"
open -a TextEdit
sleep 1
osascript -e 'tell application "TextEdit" to activate' >/dev/null 2>&1
if wait_until 5 frontmost_is com.apple.TextEdit; then
	key 45 "command down" # ⌘N, a document of its own
	sleep 0.8
	te_doc_opened=1
	key 9 "command down" # the queue's first ⌘V
	sleep 1
	key 9 "command down" # and its second
	sleep 1
	key 0 "command down" # ⌘A
	sleep 0.3
	key 8 "command down" # ⌘C
	sleep 0.5
	got=$(pbpaste)
	if [ "$got" = "队列二队列一" ]; then
		ok "⌘V pastes the rows one by one, in the order they were chosen"
	else
		bad "the queue pasted [$got], wanted [队列二队列一] — does ClipDeck Dev have the Accessibility permission?"
	fi
	# The ⌘C just typed was made in TextEdit, an app not recorded.
	sleep 1.5
	if q has "队列二队列一"; then
		bad "a copy made in an app not to record was recorded"
	else
		ok "a copy made in an app not to record is left out"
	fi
else
	bad "TextEdit did not come to the front; the queue was not tried"
fi

# ---- 4. pausing from the menu bar stops recording ---------------------

front_finder

if ensure_status_item; then
	out=$(menu_now pause15)
	if [ "$out" = ok ] && wait_until 5 paused_tip; then
		ok "the menu pauses recording"
	else
		bad "the menu did not pause recording: $out"
	fi
	marker="暂停标记-$RANDOM"
	copy "$marker"
	sleep 2
	if q has "$marker"; then
		bad "a copy made while paused was recorded"
	else
		ok "a copy made while paused is not recorded"
	fi
	out=$(menu_now resume)
	if [ "$out" = ok ] && wait_until 5 recording_tip; then
		ok "the menu resumes recording"
	else
		bad "the menu did not resume recording: $out"
	fi
	marker2="恢复标记-$RANDOM"
	copy "$marker2"
	if wait_until 5 q has "$marker2"; then
		ok "recording resumes after the pause"
	else
		bad "a copy after resuming was not recorded"
	fi
else
	bad "the menu bar item is not reachable (is the menu bar full?)"
fi

# ---- 5. clearing recent copies, and putting them back -----------------

if ensure_status_item; then
	before=$(q bodies)
	out=$(menu_now clearToday)
	if [ "$out" = ok ]; then
		if wait_until 5 test_cleared; then
			ok "the menu clears today's copies"
		else
			bad "today's copies are still there after clearing: $(q bodies)"
		fi
	else
		bad "the menu did not clear today's copies: $out"
	fi
	out=$(menu_now undo)
	if [ "$out" = ok ]; then
		if wait_until 5 test_restored; then
			ok "undo puts the cleared copies back"
		else
			bad "undo did not put the copies back: $(q bodies)"
		fi
	else
		bad "the menu did not offer undo: $out"
	fi
else
	bad "the menu bar item is not reachable for clearing"
fi

# ---- 6. the panel opens under the text caret ---------------------------

# The place is read as the app starts: it starts again, with the caret's.
if [ -x "$work/ui" ] && [ "$te_doc_opened" = 1 ]; then
	kill "$app_pid" 2>/dev/null
	wait "$app_pid" 2>/dev/null
	# A SET of the settings appended to the store's log, as the app writes one.
	python3 - "${store%.json}.db" <<'PY'
import json, sys
p = sys.argv[1]
data = open(p, "rb").read()
at = data.rfind(b"\r\n$1\r\ns\r\n")
size_end = data.index(b"\r\n", at + 9)
size = int(data[at + 10:size_end])
s = json.loads(data[size_end + 2:size_end + 2 + size])
s["position_mode"] = "caret"
v = json.dumps(s, ensure_ascii=False).encode()
with open(p, "ab") as f:
    f.write(b"*3\r\n$3\r\nset\r\n$1\r\ns\r\n$%d\r\n%s\r\n" % (len(v), v))
PY
	HOME="$home" CLIPDECK_UPDATE_FEED="$work/feed" "$exe" >>"$work/app.log" 2>&1 &
	app_pid=$!
	sleep 1.5
	osascript -e 'tell application "TextEdit" to activate' >/dev/null 2>&1
	if wait_until 5 frontmost_is com.apple.TextEdit; then
		key 36 # a new line, the caret on it
		sleep 0.3
		caret=$("$work/ui" caret)
		key 11 "command down, shift down"
		if [ -n "$caret" ] && wait_until 5 panel_up; then
			sleep 0.4
			read -r cx cy ch <<<"$caret"
			read -r px py _ _ <<<"$(panel_box)"
			# Under the line, its left edge at the caret — or a little to its
			# right, kept off a Dock on the left; or above it, near the bottom
			# of the screen.
			if [ $((px - cx)) -ge -2 ] && [ $((px - cx)) -le 40 ] &&
				{ [ $((py - cy - ch)) -ge 0 ] && [ $((py - cy - ch)) -le 8 ] || [ "$py" -lt "$cy" ]; }; then
				ok "the panel opens under the text caret"
			else
				bad "the panel opened at $px,$py; the caret is at $cx,$cy, $ch high"
			fi
			key 53 # Escape
			sleep 0.4
		else
			bad "no caret in TextEdit [$caret], or the panel did not open"
		fi
	else
		bad "TextEdit did not come to the front for the caret"
	fi
fi

# ---- what the run came to ---------------------------------------------

echo
if [ "$failed" = 0 ]; then
	echo "$passed passed"
	exit 0
fi
echo "$passed passed, $failed failed"
if [ "$keep" = 0 ] && [ -s "$work/app.log" ]; then
	echo
	echo "app log:"
	sed 's/^/  /' "$work/app.log"
fi
exit 1
