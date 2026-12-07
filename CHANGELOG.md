# What changed

Every release is a tag; the packages are on the
[releases page](https://github.com/szluyu99/clipdeck/releases). This file says what a version means
when it comes up in an update prompt.

## 0.13.0

- **Copy As from the keyboard.** ⌘K opens the chosen row's Copy As menu; the arrows and Enter choose
  from it.
- **Links without tracking.** A link's Copy As menu copies it without its tracking parameters —
  utm_*, spm, fbclid, gclid and the like — keeping the rest of the link as it was.
- **Read a copy whole.** ⌘L on a text shows the whole copy in the panel, where the row shows two
  lines. The field above it searches it: every match is marked, ⏎ and ⇧⏎ go between them with a
  count, ⌘⏎ copies the copy, Escape clears the search, then goes back.
- **Under the hood.** MyGo 0.11.1, the last release before 1.0, with a month of its fixes.

## 0.12.0

- **Text from pictures.** A picture's Copy As menu copies the text read in it, and for a QR code or
  barcode it finds, opens its link or copies what it says; a search finds a picture by its codes too.
- **Filter by time.** The filter bar narrows the history to today, yesterday, the last 7 or the last
  30 days; Escape clears it, and the panel opens on the whole history again next time.
- **Copy As for text.** A text's Copy As menu offers the conversions that apply to it, with the result
  shown under each: timestamp ↔ date, URL and Base64 decoding and encoding, JSON escaping, upper and
  lower case, blank lines removed, lines joined.
- **The history in backups.** Settings → Backup can take the clipboard history and its pictures into a
  backup, to move to another Mac; imported, its copies join by date and those already there are
  skipped.
- **Fixed on macOS 26: no app came with a copy.** The system names the front app's fields differently
  there, so ClipDeck knew no source app: no icons, and apps not to record were never recognised.
- **Fixed: a copy read halfway.** Several things written at once — a list of files, text with its
  formatting — were read between two of them, so a copy of three files was a copy of one. The
  clipboard is read once the change settles.
- **Clearer permission notice.** A paste refused after an update says to turn the Accessibility switch
  off and on, which is what the system needs when it keeps the switch on for an app it no longer trusts.

## 0.11.0

- **Edit before copying.** ⌘E on a history text opens it in the panel; ⌘⏎ copies what you made
  of it (⇧⌘⏎ the other way), and the row stays as it was copied.
- **Pictures in other formats.** A picture's row has a Copy As menu: a Markdown image link, a
  base64 data URL, or a compressed JPEG file, at most 1920 pixels on a side.
- **Open at the text caret.** A new place for the panel in Settings → Panel: under the line you
  are typing on, in the apps that say where their caret is, and by the pointer in the others.
- **Formatting kept.** Text copied from web pages and documents keeps its HTML and RTF, and is
  copied back with them, so a paste into a document keeps its fonts, links and lists. ⇧⏎ copies
  it plain, and a setting makes plain the default.
- **Pictures found by their text.** Each picture is read on the Mac, in Chinese and English, and
  a search finds it by a word in it, showing the line it was found by. The pictures already in
  the history are read in the background after launch.
- **A store that is appended to.** The history was one file rewritten whole on every copy, six
  megabytes for 5000 copies. It is a log now, `snippets.db`, and a copy adds one row to it. The
  `snippets.json` of before is moved in at the first launch and kept as `snippets.json.bak`; an
  older version of ClipDeck does not read the new store.

## 0.10.3

- **Fixed: the panel opened on an old copy.** Copies made while the panel was away moved the
  choice down with the row it was on, so ⏎ copied that one instead of the newest. The panel now
  opens on the newest copy, unless it keeps its search. A pointer resting where the rows appear
  no longer chooses one either, until it moves.
- **Apps not recorded.** Copies made in the apps you name stay on the clipboard and out of the
  history: choose them in Settings → History, from the apps you have copied from or any app, or
  from the filter bar with the history narrowed to one app. Backups carry the list.
- **Fixed: the zoom.** At 115% and 130% the panel and the settings kept their size while what
  they drew grew, so tabs wrapped and rows were cut short. Both windows now grow with the zoom.
- **Fixed: the English panel and settings.** The merge bar's Copy button ran past the panel, the
  row buttons' reset was off the edge of its page, and a file row's hints took two lines.
- **Less memory for old pictures.** Their small copies are made two at a time: scrolling fast
  through a few hundred screenshots peaked at 520 MB before, and at 236 MB now.

## 0.10.2

- **Fixed: the panel's paste while pasting one by one** pasted the queue's next row instead of the
  copy chosen. The panel's ⌘V is now the app's paste, and the queue takes ⌘V back after it.
- **Fixed: pasting spaced rows one by one** added a row to the history for each.
- **Fixed: a queue left alone** could keep ⌘V for up to ten minutes rather than five after its
  last paste, and a change of shortcut in the settings could take ⌘V from a running queue.
- **Fixed: undoing a clearing** could put back a copy made again since, as a second row.
- **Fixed: a copy turned away for its length** used up "Ignore the Next Copy".
- **Fixed: a picture copied while old pictures were being cleaned up** could lose its file.

## 0.10.1

- **Paste one by one.** Choose rows with ⇧, press ⌥⏎ or "One by One", and each ⌘V in any app
  pastes the next, in the order chosen: a form filled in field by field without going back to the
  panel. The menu bar counts them; ⌘V is given back after the last one, when the queue is stopped
  from the menu bar or the panel, or after five minutes without a paste.
- **Install with Homebrew**: `brew tap szluyu99/clipdeck https://github.com/szluyu99/clipdeck`,
  `brew trust --cask szluyu99/clipdeck/clipdeck`, then `brew install --cask clipdeck`. Each
  release moves the cask on to itself.
- **The merge bar fits the panel**: Clear is a cross, so the copy's button shows whole.
- **The list is made faster for a long history**: a copy already on one line is kept as it is,
  not split into words and joined again. With 5000 copies, making the list went from 2.1 to
  1.7 ms and from 8154 allocations to 737.

## 0.10.0

- **Recording pauses from the menu bar**, for 15 minutes, an hour or until resumed — while a
  password is typed or a screen is shared — and the menu says when it resumes. "Ignore the Next
  Copy" leaves one copy out. A pause ends when the app is started again, so a forgotten one does
  not lose a day's copies. The panel says so too, over the rows, with a button that resumes.
- **The menu bar icon says what the app is doing**: a tick for a moment when a copy is recorded,
  and a pause in the clipboard, fainter, while recording is paused.
- **Clear what was just copied**, from the menu bar: the last 15 minutes, the last hour, or today,
  pinned copies kept. It can be undone from the same menu for ten minutes.
- **The switches changed for a while**, the spacing, paste after copy and the sound, are in the
  menu bar's menu too.
- **A text is copied with a space between Chinese and English.** "用Go写的3个工具" is copied as
  "用 Go 写的 3 个工具": ⌥⏎ on a text, or its row's button, copies it spaced, and a setting spaces
  every text copied, ⌥⏎ then copying it as written. Only a space is ever added, where Chinese
  and a word or a number touch; punctuation, quotes and brackets are left alone, and JSON, links
  and paths, which are data, are copied as they are. The spaced copy is the row copied again, not
  a row of its own.
- **The releases are signed with a certificate**, so the Accessibility permission granted holds
  from one release to the next. This upgrade asks for it once more; the ones after it do not.
- **Fixed: a link to a page written in GBK had a garbled title.** The page is read in the
  encoding it names; a page in one that is not read has no title rather than a wrong one.
- **Fixed: ⇧↓ after a plain arrow moved away from the rows chosen** took the row it came to and
  not the one it left.
- **Fixed: two pictures copied as files in one second** had one name, and the second was written
  over the first. The second is numbered.

## 0.9.0

- **Files copied in the Finder are in the history.** A copy of files put no text on the clipboard
  and was dropped. It is a row now, with the files' name and folder; copied again it puts the files
  back, to paste into the Finder, a mail or a chat, and a file moved since is marked as missing.
  ⌘O opens them, ⌘R shows them in the Finder, ⌘L looks at them in Quick Look, ⌥⌘C copies their
  paths, and a row of files can be dragged out of the panel into another app.
- **The chosen row shows every button it has**, the files' ones too, rather than the four that
  fitted. Which of them show is a setting for each kind of row — text, pictures, files, snippets —
  listing only the buttons that kind can have, each turned on or off and dragged into the order
  wanted; a hidden button's keys still work. A picture opens in the picture viewer with ⌘O, is
  looked at with ⌘L, and is copied as a PNG file with ⌥⏎, to paste into the Finder.
- **A copy is shown as what it is.** A colour has a swatch, and buttons that copy it as HEX, RGB
  or HSL; a link shows its page's title over the address; JSON is marked, laid out in its card,
  and copied formatted or compact; the path of a file is a file, opened and shown in the Finder.
  Each is a kind in the filter, which offers only the kinds the list has, and in the row buttons'
  settings. Titles are fetched once, never for a link that may carry a secret nor for a page on
  this Mac or the local network, and can be turned off.
- **Copy several as one.** ⇧-click rows, or ⇧↑ ⇧↓, and they are numbered in the order chosen; a
  bar under the rows says how many, joins them by a line, a blank line, a space or a comma, and
  ⏎ copies them together. A merge outlives a search, so its pieces can be found one by one.
- **The settings are pages**, chosen in a sidebar, rather than one page that grew with every
  setting; they open where they were left, and the search above the sidebar finds a setting by
  its words, from every page.
- **Statistics**, the settings' first page: copies today, this week and this month, a bar a day
  for two weeks, the apps copied from most, and the copies made most often, each kept as a snippet
  with a press. Counting starts with this version.
- **Files show the Finder's icons**, a folder's row opens it in the Finder, and a file that is gone
  has the icon of its kind.
- **The first launch says how the app is used**: the panel opens by itself once, with the keys
  that call it up, what it records, and how a row is pasted.
- **Granting the Accessibility permission asks the system**, which puts ClipDeck in the list,
  rather than only opening the settings.
- **The store's folder is the owner's alone**, as the files in it already were.

## 0.8.1

- **Fixed: ⌘Q and Quit did nothing.** The settings window hid itself instead of closing, and a
  window that will not close stops the app from quitting, even with the settings never opened.
- **Fixed: rows jumped as the panel opened.** A row cut short learned so a frame late, and the line
  that said so pushed the rows under it down. The mark now sits beside the text's last line.
- **What the panel did is said for a moment, then goes.** A copy, a paste the system refused, an
  export or an import showed a line in the footer that stayed until the choice moved. They are
  toasts now, the settings' own in the settings window, and a paste refused for want of the
  Accessibility permission offers the way to it. Deleting a row offers Undo.
- **Rows are easier to tell apart.** A hairline between them, the same room above and below the
  text of every row however many lines it shows, and a small tag ("205 chars", "7 lines") on a row
  that shows only part of its copy.
- **Short copies show whole.** A copy of no more lines than the row shows needs no card, and has
  none; how many lines a row shows (1, 2, 3 or 5) is a setting.
- **Search shows where it matched**, the line that matched and the words marked, and a search's
  count sits at the end of the kinds' bar.
- **Copies of one app**: press the icon at a row's end to see only what was copied there.
- **New keys:** ⌘N writes a new snippet, ⌘O opens a copy that is a link, ⌘+ ⌘- ⌘0 zoom, and the
  snippets can have a shortcut of their own.
- **New settings:** a limit on how long a copy may be, how much of a text the card shows, longer
  histories, and whether the panel opens on the whole history or as it was left.
- **The card stays while the pointer is on its way to it**, or on its row, and goes as soon as the
  pointer leaves both.
- **Backups take the snippets' pictures and every setting.** A copy made again moves to the top,
  and the row the keys chose stays chosen under a still pointer. Tab switches the lists again past
  the panel's buttons, and ⌘1…⌘9 scroll back to the row they choose.

## 0.8.0

- **Says where each copy came from.** Every row shows the icon of the app it was copied in, so the
  same line copied from a terminal and from a browser are told apart at a glance.
- **Keeps indentation.** A copied block of code or a column of a log kept its first line's
  indentation and lost the rest; every line now keeps what it was copied with.
- **Rows of several lines show two of them**, and the panel shows eight rows instead of five, sized
  to what the rows actually draw. Search matches what a row shows, line breaks and all.
- **Skips what password managers mark secret.** A password copied from 1Password, Bitwarden and the
  like is left out of the history.
- **Every row is numbered.** The first nine are the ⌘1…⌘9 shortcuts, and holding ⌘ lights them.
- **New settings:** appearance (system, light or dark), size (85% to 130%), whether the app shows in
  the Dock, whether the panel shows its name, and how many days a copy is kept — beside the count
  that was already there. Pinned copies are kept whatever their age.
- **Fixed: deleting the last picture among the snippets left the page blank.** The pictures filter
  stayed chosen after its bar went, so the list showed nothing with no way back.

## 0.7.1

- **Fixed: the export and import dialogs waited for the panel.** A button in the settings queued
  its work for the end of the frame, as the panel's rows do — but only the panel ever ran that
  queue, so the dialog opened when the panel next drew, which with the panel hidden and the
  settings in front could be much later, or never. Both windows now run what their rows ask for as
  their frame ends.

## 0.7.0

- **Updates itself.** Once a day, in the background, clipdeck asks GitHub whether there is a newer
  release; when there is, it shows what changed and offers to install it, skip it or be reminded
  later. "Check for Updates…" in the app menu asks now. Updates are signed, so the app installs
  only what came from this repository.
- **One ClipDeck at a time.** Launching it again — from the Dock, from a disk image, from the
  Applications folder — hands the launch to the copy already running and shows its panel, instead
  of running a second one: two instances record every copy twice, and each fights the other for the
  global shortcut, so it seems to work one press in two.
- **Backups.** The settings export the snippets and the settings into one JSON file, and import
  them back: on another Mac, or after a mistake. Importing merges rather than replaces — a snippet
  you already have is kept once, and your history is never touched, because the history is what you
  copied rather than what you built.

## 0.6.0

The first version to call itself a product rather than a prototype.

- **An icon**, so it is not the blank page macOS draws for an unsigned binary: a stack of cards on
  a teal-to-indigo square, at every size macOS asks for.
- **Documentation in both languages**: [README.md](README.md) in English,
  [README.zh-CN.md](README.zh-CN.md) in Chinese, and [CONTRIBUTING.md](CONTRIBUTING.md) for anyone
  who wants to change it.
- **`--help`-like metadata**: a description, a licence, a publisher and a homepage in `mygo.json`,
  which go into the bundle and the Linux packages.
- Nothing about how the app works has changed since 0.5.1.

## 0.5.1

- **A frame of the open panel is twelve times cheaper**: 3.9 ms → 0.32 ms, and 1154 allocations →
  49. Each row carried a colour transition, which laid the row out again on every frame for a
  background that changes only when the choice moves; now only the two rows whose colour is
  changing animate. The panel's fixed words are said once per language rather than once per row.

## 0.5.0

- **The code is split by what it does.** `main.go` went from 1574 lines to 133; the parts are in
  files named after them.
- **Chinese and English**, from catalogs in `locales/`, with a language row in the settings.
- A row's text and age are worked out when the list changes rather than on every frame.

## 0.4.3

- The preview card covers the rows at the right of the panel, and pointing at it no longer chose
  the row underneath it. Moving to another row puts the card away at once.

## 0.4.2

- The copy sound rings for a copy taken into the history from another app, not only for one made
  from the panel; a copy the app itself made does not ring twice.

## 0.4.1

- **Fixed: every panel shortcut stopped working.** The check that kept the panel's keys away from a
  window that had just closed asked whether the panel had the focus, which a panel that floats above
  other apps never has.
- The settings window is no longer behind the panel, which floats above every window: the panel
  goes while the settings show, and comes back where it was.
- A snippet is edited in the panel itself (⌘E), not in a window over it, and Escape reaches the
  editor before the fields do.
- The copy's sound is the system's alert rather than AppKit's beep, which is silent when the app is
  not in front — as it is when the panel closes behind a copy.

## 0.4.0

- The settings no longer close the panel.
- Snippets are edited with ⌘E: title and text together.
- Enter can paste into the app the panel was opened over, with ⌘↩ for the other action.
- The panel can be resized and remembers its size.
- A row of snippets shows how old it is, where it used to show a marker from the data file.

## 0.3.1

- The occupancy numbers are gone: a settings group, a timer and a file per platform to read the
  memory of the process, for numbers nobody used. The app requires `mygo` and nothing else.
- Pictures, their small copies and the caches are in `images.go`; a picture's small copy is made
  without `golang.org/x/image` (134 KB off the binary).
- The store is written beside its name and moved onto it.

## 0.3.0

- Settings moved out of the panel into a window of their own.
- **Fixed: Escape while recording a shortcut closed the settings**, and the shortcut could not be
  taken back to the default.
- A menu bar icon, on by default and a switch in the settings.
- Buttons keep their words: a control that ran out of room used to show "清空…".

## 0.2.0

- Pictures in the history, with small copies for the rows.
- The preview card is pinned beside the row, scrolls, and stays when the pointer goes onto it.
- Every row is numbered, and ⌘N on the chosen row copies it.
- A release workflow for all three platforms.

## 0.1.0

The first version: clipboard history, snippets, search, a global shortcut, and a panel that opens
where you want it.
