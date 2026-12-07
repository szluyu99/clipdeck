package main

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

func (a *app) view(c *ui.Context) {
	a.tickFlash(c.Now())
	a.ctx.Store(c)
	defer a.showToasts(c)
	a.applyTheme(c)
	a.refreshRows()
	// The row chosen when the last frame was built, whose colour is on its way
	// out: the keys below move the choice for this one, which the end of the
	// frame keeps for the next.
	// Read once a frame: the numbers show while ⌘ is held.
	a.modifiers = c.Modifiers()
	t := c.Theme()
	said := a.said(c)
	// The keys are asked at the window's level: the search field takes the
	// arrows and Escape for itself, and would leave them unhandled. They are
	// only this window's while the settings or the editor are not in front of
	// it: a visible window hears a key that is not meant for it.
	editing := a.editing.ID != ""
	reading := a.reading.ID != ""
	keys := a.panelKeys() && !editing && !reading
	if keys && !editing {
		a.zoomKeys(c)
	}
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyW) {
		a.hide()
	}
	// Escape takes back what narrows the list before it puts the panel away:
	// the search field clears its query itself, and the app the history is
	// narrowed to goes next.
	if keys && !editing && c.Shortcut(0, ui.KeyEscape) {
		if a.merging() || len(a.merge) > 0 {
			a.clearMerge()
		} else if a.timed() {
			a.setWhen(whenAll)
		} else if a.filtering() {
			a.clearFrom()
		} else {
			a.hide()
		}
	}
	// ⌘1…⌘9 choose the row of that number.
	for n, k := range digitKeys {
		if keys && !editing && c.Shortcut(ui.Cmd, k) && n < len(a.rows) {
			if a.selected == n {
				// ⌘ and the number of the chosen row copy it, as Enter does.
				a.later(a.copy)
				continue
			}
			a.selected = n
			a.ensureVisible = true
			a.kbdMoved = true
			a.frozen = true // the list scrolls under a still pointer, which did not choose
			a.hideCard()
		}
	}
	// On a row of files, ⌘R shows them in the Finder, ⌘L looks at them in
	// Quick Look, and ⌥⌘C copies where they are, as the Finder's Copy as
	// Pathname: ⌘⇧C is the search field's, which takes it for ⌘C.
	if keys && !editing && a.merging() && c.Shortcut(ui.Alt, ui.KeyEnter) {
		// ⌥⏎ on a merge pastes its rows one by one, a ⌘V each.
		a.later(a.startQueue)
	} else if keys && !editing && a.selected >= 0 && a.selected < len(a.rows) && a.rows[a.selected].Image != "" {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyL):
			a.later(a.previewPicture)
		case c.Shortcut(ui.Alt, ui.KeyEnter):
			a.later(a.copyPictureAsFile)
		}
	} else if keys && !editing && a.selected >= 0 && a.selected < len(a.rows) && !a.merging() &&
		a.spaceable(a.rows[a.selected]) && c.Shortcut(ui.Alt, ui.KeyEnter) {
		// ⌥⏎ on a text copies it the other way from the settings' spacing.
		a.later(a.copyOther)
	}
	if keys && !editing && a.chosenFiles() {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyR):
			a.later(a.revealFiles)
		case c.Shortcut(ui.Cmd, ui.KeyL):
			// ⌘L, for a look: the Finder's ⌘Y is the search field's Redo,
			// which it keeps, and its Space is a letter of the search.
			a.later(a.previewFiles)
		case c.Shortcut(ui.Cmd|ui.Alt, ui.KeyC):
			a.later(a.copyPaths)
		}
	} else if keys && c.Shortcut(ui.Cmd, ui.KeyR) && a.selected >= 0 && a.selected < len(a.rows) && a.tab == tabSnippets {
		x := a.rows[a.selected]
		a.later(func() { a.openEditor(x) })
	}
	// ⌘L reads a text copy whole, where the row shows only its start: a log,
	// a document, a JSON, before it is pasted.
	if keys && !editing && a.selected >= 0 && a.selected < len(a.rows) && a.rows[a.selected].isText() && c.Shortcut(ui.Cmd, ui.KeyL) {
		a.later(a.openReader)
	}
	// ⌘N writes a new snippet, in the panel's editor.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyN) {
		a.later(a.newSnippet)
	}
	// ⌘E edits the chosen snippet's title and text, in the panel itself.
	if keys && a.tab == tabSnippets && c.Shortcut(ui.Cmd, ui.KeyE) && a.selected >= 0 && a.selected < len(a.rows) {
		x := a.rows[a.selected]
		a.later(func() { a.openEditor(x) })
	}
	// In the history, ⌘E changes the chosen text before it is copied.
	if keys && a.tab == tabHistory && !a.merging() && c.Shortcut(ui.Cmd, ui.KeyE) {
		a.later(a.openEditCopy)
	}
	if keys && c.Shortcut(ui.Cmd, ui.KeyF) {
		a.wantFocus = true
	}
	// ⌘K opens the chosen row's Copy As menu, which the arrows then go
	// through: the menu holds more than a click reaches quickly.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyK) && a.copyAsMenuRow() {
		a.later(func() { *a.copyMenu = true })
	}
	// ⌘↩ does the other of what Enter does: the copy is the app's default
	// action, pasting the one the settings may ask for.
	// A key held down asks again every frame: ⌘↩ is one copy.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyEnter) && time.Since(a.copiedAt) > 250*time.Millisecond {
		if a.merging() {
			a.copyMerge(!a.store.PasteAfterCopy)
		} else {
			a.copyWith(!a.store.PasteAfterCopy)
		}
	}
	if keys && !editing && c.Shortcut(0, ui.KeyDown) {
		a.move(1)
	}
	// ⇧↑ and ⇧↓ choose rows to copy as one.
	if keys && !editing && c.Shortcut(ui.Shift, ui.KeyDown) {
		a.extendMerge(1)
	}
	if keys && !editing && c.Shortcut(ui.Shift, ui.KeyUp) {
		a.extendMerge(-1)
	}
	if keys && !editing && c.Shortcut(0, ui.KeyUp) {
		a.move(-1)
	}
	if keys && !editing && (c.Shortcut(0, ui.KeyTab) || c.Shortcut(ui.Shift, ui.KeyTab)) {
		a.switchTab(1 - a.tab)
	}
	if keys && c.Shortcut(ui.Cmd, ui.KeyS) {
		a.keepSelected()
	}
	// ⌘D deletes the chosen row: the search field keeps every Backspace for
	// itself, ⌘⌫ included, so a letter it lets through does it.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyD) {
		a.removeSelected()
	}
	// ⌘O opens the chosen copy in the browser, when it is a link.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyO) {
		a.later(a.openLink)
	}
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyP) && a.selected >= 0 && a.selected < len(a.rows) {
		a.togglePin(a.rows[a.selected].ID)
	}
	// ⌘[ and ⌘] move the chosen snippet: the search field keeps the arrows
	// with a modifier, as ⌥↑, for its caret.
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyBracketLeft) {
		a.moveSnippet(-1)
	}
	if keys && !editing && c.Shortcut(ui.Cmd, ui.KeyBracketRight) {
		a.moveSnippet(1)
	}
	a.flush()
	if a.reading.ID != "" {
		// The panel becomes the reader, its rows waiting behind it.
		a.readerKeys(c)
		if a.reading.ID != "" {
			ui.Column(c).Fill().Padding(14).Gap(8).Children(func() { a.readerView(c) })
		}
		return
	}
	if a.editing.ID != "" {
		// The panel becomes the editor, its rows waiting behind it.
		a.editorKeys(c)
		if a.editing.ID != "" {
			ui.Column(c).Fill().Padding(14).Gap(8).Children(func() { a.editorView(c) })
		}
		return
	}
	var f ui.Element
	// The panel comes in rather than appearing: a window that pops into being
	// whole reads as a flash, and the panel is called up many times a day.
	// Its first frame is clear and a fiftieth smaller, and 120 ms of curve
	// brings it in: short enough that the search field is typed into before
	// it lands, which is what it is for. Keyed by the time it opened, so that
	// the element is a new one each time it is called up and comes in again,
	// while a resize of the same open panel moves nothing.
	//
	// Colors is set alone, and that is what keeps a resize still: with
	// nothing set a Transition animates the element's place and size too,
	// and the panel would trail the window it is dragged by.
	enter := ui.ElementTransition{
		Duration: 120 * time.Millisecond,
		Ease:     ui.EaseOut,
		Colors:   true,
		Enter:    &ui.Motion{Opacity: 0, Scale: 0.98},
	}
	// The whole panel moves it, wherever nothing else takes the press:
	// its margins, the header and the bottom bar, between their controls.
	// A double click there does nothing, the panel having one size.
	panel := ui.Column(c).Key(a.opens).Fill().Padding(14).Gap(8).DragWindow().Transition(enter)
	panel.WindowDoubleClicked()
	panel.Children(func() {
		ui.Row(c).Gap(10).Children(func() {
			// The panel has no title bar: its title moves it. The name is small
			// and quiet, and the settings may take it away: the menu bar already
			// says which app this is, and the room is worth more to the search
			// field beside it.
			if !a.store.HideTitle {
				ui.Text(c, "ClipDeck").FontSize(13).Bold().TextColor(t.TextMuted).SingleLine().Shrink(0)
			}
			// These are click targets, not a focusable segmented control: arrow
			// keys must remain list navigation keys.
			ui.Text(c, a.header[tabHistory]).SingleLine().Shrink(0).
				TextColor(func() ui.Color {
					if a.tab == tabHistory {
						return t.Accent
					}
					return t.TextMuted
				}()).
				OnClick(func() { a.switchTab(tabHistory) })
			ui.Text(c, a.header[tabSnippets]).SingleLine().Shrink(0).
				TextColor(func() ui.Color {
					if a.tab == tabSnippets {
						return t.Accent
					}
					return t.TextMuted
				}()).
				OnClick(func() { a.switchTab(tabSnippets) })
			ui.Spacer(c).Grow(1).Height(28)
			searchW := float32(240)
			if a.store.HideTitle {
				searchW = 300 // the room the name gave up
			}
			f = ui.SearchField(c, &a.query).Width(searchW).Label(said.search)
			if f.Changed() {
				a.refresh()
				a.resizePanel()
				c.Invalidate()
			}
			pinLabel, pinTint := said.pin, t.TextMuted
			if a.pinned {
				pinLabel, pinTint = said.unpin, t.Accent
			}
			a.rowAction(c, pinIcon, pinLabel, t.Accent, pinTint, a.togglePinned)
		})
		// The search field takes the keys as the panel opens, and again when
		// ⌘F asks for it.
		if a.wantFocus || !a.opened {
			f.Focus()
			a.wantFocus = false
			a.opened = true
		}
		// ⇧⏎ copies a formatted text the other way from the settings: the
		// field takes it as it takes ⏎, and submits.
		shiftRich := a.modifiers&ui.Shift != 0 && !a.merging() && a.selected >= 0 && a.selected < len(a.rows) && a.rows[a.selected].rich()
		if f.Submitted() {
			if shiftRich {
				a.copyFormatOther()
			} else if a.merging() {
				a.copyMerge(a.store.PasteAfterCopy)
			} else {
				a.copy()
			}
		}
		if a.welcoming() {
			a.welcome(c, t)
		}
		a.pauseBar(c, t)
		a.queueBar(c, t)
		a.filterBar(c, said)
		if a.found != "" && !a.showsFilterBar() {
			// The count of what the search found, beside the field that found
			// it: a search over a few hundred copies answers at once, and the
			// number is what tells the user it answered. With the kinds' bar
			// showing, the count is at its end instead.
			ui.Row(c).Height(filterBarHeight).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.found).FontSize(11).TextColor(t.TextMuted)
			})
		}
		a.hovering = false
		var hovered Snippet
		var hoveredOK bool
		if len(a.rows) == 0 {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Text(c, a.emptyText(said)).TextColor(t.TextMuted)
			})
		}
		a.list.Reorder = nil
		if a.tab == tabSnippets && a.query == "" {
			a.list.Reorder = func(rows []int, to int) { a.later(func() { a.reorder(rows, to) }) }
		}
		// The rows glide to their places as they come, go or move around
		// them: a copy deleted, put back, pinned or taken again shifts the
		// rest, and a jump with no way between leaves the eye to find what
		// changed. A curve rather than a spring, and short: the rows are on
		// their way to work, not settling after a drag.
		a.list.MoveAnimation = &rowGlide
		var hoveredWants bool
		// The chosen row is scrolled to by the list, which knows where every
		// row is: a row scrolled out of view is not built, so it cannot ask to
		// be shown itself — ⌘1 from the fiftieth row chose the first and left
		// the list where it was.
		if a.ensureVisible && a.selected >= 0 && a.selected < len(a.rows) {
			a.list.ScrollIntoView(a.selected)
		}
		// Which way the list came in, read once: the tab having changed is
		// what the slide is for, and the frames after it are the list at rest.
		dir := a.tabDir
		a.tabDir = 0
		c.Key(tabKey(a.tab))
		list := ui.List(c, &a.list, len(a.rows), func(i int) {
			x := a.rows[i]
			a.rowCut = false
			id := x.ID
			// Every row has the same height, whatever it shows, and its end
			// keeps the same width: choosing a row, as the pointer does,
			// never moves the rows or their text.
			chosen := i == a.selected
			// The same room above and below the text of every row, however
			// many lines it draws (rowPadY, on the text's column): without it
			// a row of three lines touched its edges while a row of one
			// floated in the middle of its height.
			row := ui.Row(c).Key(x.ID).MinHeight(rowHeight-4).Padding(0, 12, 0, 8).Gap(8).AlignItems(ui.Center).Radius(6)
			if len(x.Files) > 0 && !a.filesGone[x.ID] {
				// Files are dragged out of the panel as the Finder drags them:
				// into a mail, a chat, a folder, which is how a file is sent.
				// The files alone: a closure over the row would put every row
				// drawn on the heap.
				files := x.Files
				row = row.DragDataFrom(func() transfer.Data { return fileDrag(files) })
			}
			row.Children(func() {
				if chosen {
					// The chosen row's colour, as one element that goes from
					// row to row rather than a colour on each: pressed three
					// times, the keys leave two rows fading in and out with a
					// third lit between them, where the eye wants one mark
					// that arrives.
					chosenHighlight(c, t)
				}
				// The number ⌘ and it choose the row by; a row chosen for a
				// merge, its place in it.
				if at := a.mergeAt(x.ID); at > 0 {
					a.mergeMark(c, at, t)
				} else {
					a.rowNumber(c, i, t)
				}
				// The room above and below is the text's, not the row's: the
				// buttons the chosen row shows are taller than a line, and a
				// row they made taller would move as the choice did.
				ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Padding(rowPadY, 0, rowPadY, 0).Children(func() {
					if x.Image != "" {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							if b := a.thumb(x.Image); b != nil {
								ui.Image(c, b).Size(48, thumbHeight).Fit(ui.Contain).Radius(4).Shrink(0)
							}
							if shape := a.rowShape(i); shape.inPicture {
								markedText(c, shape, ui.Color{}, t.Accent.Alpha(.25)).Grow(1).Shrink(1).MinWidth(0).Truncated()
								return
							}
							title := imageLabel(x)
							if a.tab == tabSnippets && x.Title != "" {
								title = x.Title
							}
							ui.Text(c, title).MaxLines(1)
						})
						return
					}
					if len(x.Files) > 0 {
						a.filesRow(c, x, said, t)
						return
					}
					kind := a.kindOf(x)
					if a.tab == tabHistory {
						switch kind {
						case groupPath:
							fx := x
							fx.Files = a.pathsOf(x)
							a.filesRow(c, fx, said, t)
							return
						case groupLink:
							a.wantTitle(x)
							if x.LinkTitle != "" {
								linkRow(c, x, t)
								return
							}
						}
					}
					shape := a.rowShape(i)
					if a.tab == tabSnippets {
						ui.Text(c, x.Title).Bold().MaxLines(1)
					}
					// The text, and beside its last line the mark of a row
					// that does not show its copy whole. The mark sits on the
					// text's line, not under it: whether the text was cut is
					// known only once it is laid out, a frame on, and a mark
					// on a line of its own then made the row taller and
					// pushed every row under it down as the panel opened.
					ui.Row(c).Gap(6).AlignItems(ui.End).MinWidth(0).Children(func() {
						// A copy has no title of its own: its text is what
						// tells it apart. A copy of several lines shows as
						// many of them as the settings say, so that a snippet
						// of code is not the same row as a line of a sentence,
						// and the row takes the height of what it shows.
						color := ui.Color{}
						if a.tab == tabSnippets {
							color = t.TextMuted
						}
						kindMark(c, x, kind, t)
						a.rowCut = markedText(c, shape, color, t.Accent.Alpha(.25)).Grow(1).Shrink(1).MinWidth(0).Truncated()
						// The mark, once shown, stays as long as the rows are,
						// rather than flickering with each frame: the text it
						// narrows stays cut.
						if a.cutRows[x.ID] {
							a.rowCut = true
						} else if a.rowCut {
							a.cutRows[x.ID] = true
							c.Invalidate()
						}
						if !shape.whole(a.rowCut) {
							more := a.lineCount(shape.total)
							if shape.total <= shape.lines {
								more = locales.CardChars(utf8.RuneCountInString(x.Body))
							}
							// A tag, by the text's last line: there is more of
							// this copy, and the card shows it.
							ui.Row(c).Padding(1, 6, 1, 6).Radius(4).Background(t.Text.Alpha(.06)).Shrink(0).Children(func() {
								ui.Text(c, more).FontSize(10.5).TextColor(t.TextMuted).MaxLines(1)
							})
						}
					})
				})
				var acts []rowAct
				if chosen && x.ID != a.flashID {
					acts = a.rowActs(i, x, said, t)
				}
				ui.Row(c).Gap(2).Width(actsWidth(acts)).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
					// A row that was copied says so where its actions are, in
					// place of them: the press that copied it is the last
					// thing done to it.
					if x.ID == a.flashID {
						a.flashMark(c, x.ID, t)
						return
					}
					if chosen {
						// The chosen row shows what can be done to it, in the
						// place of its details: every button the settings show.
						a.drawRowActs(c, x, acts, said, t)
						return
					}
					if a.tab == tabHistory {
						if x.Pinned {
							ui.Icon(c, pinIcon).Size(13, 13).TextColor(t.Accent).Label(said.pinned)
						}
						// Where the copy came from, as the icon of the app,
						// with its name for a reader: two copies of one line
						// are told apart by which app they came from.
						a.sourceMark(c, x, said, t)
					}
					ui.Text(c, a.rowAge(i)).FontSize(11).TextColor(t.TextMuted)
				})
			})
			{
				double, single := row.DoubleClicked(), row.Clicked()
				switch {
				case single && a.modifiers&ui.Shift != 0:
					// ⇧-click chooses the row for a merge, and copies nothing.
					a.later(func() {
						if j := slices.IndexFunc(a.rows, func(r Snippet) bool { return r.ID == id }); j >= 0 {
							a.toggleMerge(j)
						}
					})
				case a.store.CopyOnDouble && double:
					a.later(func() { a.selectID(id); a.copy() })
				case single:
					a.selected = i
					if !a.store.CopyOnDouble {
						a.later(func() { a.selectID(id); a.copy() })
					}
				}
			}
			// The card covers rows of its own, on their right: the pointer on
			// it is not on the row under it, which must not take the choice.
			if row.Hovered() && !a.onCard() {
				px, py, _ := row.PointerPosition()
				wx, wy := row.LocalToWindow(px, py)
				if a.stillOpened && a.win != nil {
					if mygo.Screen.CursorScreenPoint() != a.openedPointer {
						a.stillOpened = false
					} else {
						// Still where it was on the screen, whatever the
						// window says of it in its first frames.
						a.hoverX, a.hoverY, a.hoverStale = wx, wy, false
					}
				}
				if a.hoverStale {
					// Where the pointer was in the panel last time it was up
					// says nothing of whether it has moved since this one.
					a.hoverX, a.hoverY, a.hoverStale = wx, wy, false
				}
				if a.frozen && (wx != a.hoverX || wy != a.hoverY) {
					a.frozen = false
				}
				a.hoverX, a.hoverY = wx, wy
				if a.frozen {
					// The list changed under a still pointer (a pin, a
					// delete, a move, the keys scrolling it to the row they
					// chose): the row it now rests on was not chosen.
					a.lastHoverID = x.ID
				}
				// Entering a different row is a genuine pointer move. It selects
				// the row again after keyboard navigation and re-enables preview.
				if x.ID != a.lastHoverID {
					a.lastHoverID = x.ID
					a.kbdMoved = false
					a.selected = i
				}
				if !a.kbdMoved {
					hovered, hoveredOK, a.hovering = x, true, true
					// A colour's card is the colour, and JSON's is laid out:
					// both say more than a row that shows the copy whole.
					k := a.kindOf(x)
					hoveredWants = x.Image != "" || k == groupColor || k == groupJSON || !a.rowShape(i).whole(a.rowCut)
					a.rowRect = row.Bounds()
				}
			}
		}).ItemKey(func(i int) any { return a.rows[i].ID }).Fill().
			// A hairline between two rows, in the room the list keeps between
			// them: it takes no height of its own, so the panel's stays.
			Dividers(1, t.Text.Alpha(.08)).
			Transition(tabSlide(dir))
		a.ensureVisible = false
		a.chosenLast = a.selected
		_ = list
		if len(a.pending) > 0 {
			a.flush()
			c.Invalidate()
		}
		// A window does not hear that the pointer left it, so a row can stay
		// hovered while the pointer is elsewhere: the desktop's own position
		// says when it is really on the panel.
		switch {
		case a.hoverDelay() < 0 || !a.pointerInside() || a.kbdMoved:
			a.hideCard()
		case a.cardHovered && a.cardItem.ID != "":
			// The pointer went onto the card: it stays, to be read and
			// scrolled, until the pointer leaves it.
			a.drawCard(c, said)
		case hoveredOK:
			a.hoverCard(c, said, hovered, hoveredWants)
		case a.cardItem.ID != "":
			// Off the rows, the card stays only while the pointer is on it.
			a.drawCard(c, said)
			if !a.cardHovered {
				a.hideCard()
				c.Invalidate() // a frame without it lets it fade out
			}
		default:
			a.hideCard()
		}
		a.mergeBar(c, t)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			a.rowAction(c, gearIcon, said.openSettings, t.Accent, t.TextMuted, a.openSettings)
			ui.Spacer(c).Grow(1)
			// What Enter does is the settings' choice; the other one is a
			// key away, and the hint says both. What the panel did is said by
			// a toast, which goes: a line here stayed until the choice moved.
			hint := said.hintCopy
			if a.store.PasteAfterCopy {
				hint = said.hintPaste
			}
			if a.chosenFiles() {
				hint += said.hintFiles
			} else if a.tab == tabHistory {
				hint += said.hintHistory
			} else {
				hint += said.hintSnippet
			}
			ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
		})
	})
}

// rowAction is a quiet icon button at the end of the chosen row: muted, and
// tinted under the pointer.
func (a *app) rowAction(c *ui.Context, icon *ui.SVG, label string, tint, rest ui.Color, fn func()) {
	actionButton(c, 24, label, tint, rest, fn, func(color ui.Color) {
		ui.Icon(c, icon).Size(14, 14).TextColor(color)
	})
}

// actionButton is a quiet button w wide, drawn by draw in the colour of its
// state: muted, tinted under the pointer.
func actionButton(c *ui.Context, w float32, label string, tint, rest ui.Color, fn func(), draw func(ui.Color)) {
	if actionBox(c, w, label, tint, rest, draw).Clicked() {
		fn()
	}
}

// actionBox is actionButton's box, drawn, for what the press does to be said
// after.
func actionBox(c *ui.Context, w float32, label string, tint, rest ui.Color, draw func(ui.Color)) ui.Element {
	b := ui.Box(c).Size(w, 24).Radius(6).Center().KeepFocus().Label(label).Tooltip(label)
	color := rest
	if b.Hovered() {
		b.Background(tint.Alpha(0.12))
		color = tint
	}
	b.Children(func() { draw(color) })
	return b
}

var upIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5"/><path d="m5 12 7-7 7 7"/></svg>`))

var downIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))

// digitKeys are ⌘1…⌘9's keys, the rows they choose in order.
var digitKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}

// actionsWidth is the end of a row at its narrowest: the room its details
// take, which the chosen row's buttons grow past when they need to.
const actionsWidth = 4*24 + 3*2

var penIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`))

var linkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>`))

var pinIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M9 10.8V4h6v6.8l3 3.2v2H6v-2Z"/></svg>`))

var gearIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z"/></svg>`))

var trashIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/></svg>`))
