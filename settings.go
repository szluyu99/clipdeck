package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The choices of the preview delay, in the settings, and what they keep.
var (
	delayLabels = func() []string {
		return []string{locales.DelayOff(), locales.DelayShort(), locales.DelayMedium(), locales.DelayLong()}
	}
	delayValues = []int{-1, 300, 500, 1000}
)

func (a *app) delayChoice() int {
	ms := a.store.HoverDelayMs
	if ms == 0 {
		ms = int(defaultHoverDelay / time.Millisecond)
	}
	return choiceOf(delayValues, ms, 1)
}

// settingsChanged keeps the settings and shows them on the panel.
func (a *app) settingsChanged() {
	a.save()
	a.refresh()
	a.syncMenuBar()
	a.invalidate()
}

// settingsEscape takes Escape and ⌘W: Escape puts a waiting recording away
// and leaves the window open, as it cancels rather than closes; anywhere else
// it closes the settings, as does ⌘W.
func (a *app) settingsEscape(c *ui.Context) {
	if a.recording || a.recordingSnippets {
		// The keys of a recording are its own: none of them closes anything.
		if c.Shortcut(0, ui.KeyEscape) {
			a.cancelRecording()
		}
		return
	}
	a.zoomKeys(c)
	if c.Shortcut(0, ui.KeyEscape) || c.Shortcut(ui.Cmd, ui.KeyW) {
		a.closeSettings()
	}
}

// closeSettings hides the settings window, the recording going with it, and
// brings the panel back where it was, which is where the user goes next.
func (a *app) closeSettings() {
	a.recording, a.recordingSnippets = false, false
	a.confirmClear = false
	a.keysBack = time.Now().Add(keysQuiet)
	if a.settingsHide != nil {
		a.settingsHide()
	} else if a.settingsWin != nil {
		a.settingsWin.Hide()
	}
	if a.panelWasUp {
		a.panelWasUp = false
		a.resumePanel()
	}
}

// resumePanel shows the panel where it was, as the window over it closes,
// with the search field taking the keys again.
func (a *app) resumePanel() {
	if a.win == nil || a.win.IsDestroyed() {
		return
	}
	a.opened = false
	a.win.Show()
	a.win.Focus()
	a.wantFocus = true
}

// settingsView is the settings window: grouped rows, each a label with its
// explanation on the left and its control on the right, as macOS settings.
func (a *app) settingsView(c *ui.Context) {
	a.applyTheme(c)
	t := c.Theme()
	a.settingsEscape(c)
	defer a.showSettingsToasts(c)
	// The settings are pages, one at a time, chosen in the sidebar: one long
	// page of everything grew with every setting, and the one wanted was a
	// scroll away. A search of the sidebar shows the settings its words find,
	// from every page, under the names of their pages.
	page := a.settingsPage()
	query := strings.TrimSpace(a.settingsQuery)
	searching := query != ""
	lowered := strings.ToLower(query)
	hit := func(words ...string) bool {
		for _, w := range words {
			if w != "" && containsFold(w, lowered) {
				return true
			}
		}
		return false
	}
	shown := 0
	group := func(title string, rows func()) {
		ui.Column(c).Gap(6).Children(func() {
			// A page is named at its top; the results of a search are named
			// by the page each came from.
			if searching {
				ui.Text(c, title).FontSize(11).Bold().TextColor(t.TextMuted).Padding(0, 4)
			}
			ui.Column(c).Radius(10).Background(t.Surface).Border(1, t.Border).Children(rows)
		})
	}
	// probing counts the rows a search finds in a section before it is drawn,
	// so that a section with none is not drawn at all; whole, the section's
	// own name was found.
	probing, found, whole := false, 0, false
	first := true
	item := func(label, detail string, control func()) {
		if searching && !whole && !hit(label, detail) {
			return
		}
		if probing {
			found++
			return
		}
		if !first {
			ui.Divider(c).Margin(0, 12)
		}
		first = false
		ui.Row(c).Padding(10, 14).Gap(16).AlignItems(ui.Center).Children(func() {
			// The words take what the control leaves: a control whose text is
			// cut for want of room shows "…" where its label should be.
			ui.Column(c).Gap(2).Basis(0).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, label).FontSize(13)
				if detail != "" {
					ui.Text(c, detail).FontSize(11).TextColor(t.TextMuted).Shrink(1)
				}
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(control)
		})
	}
	section := func(id, title string, rows func()) {
		if searching {
			whole = hit(title)
			probing, found = true, 0
			rows()
			probing = false
			if found == 0 {
				return
			}
		} else if id != page {
			return
		}
		shown++
		group(title, func() { first = true; rows() })
	}
	// custom is a page of its own making, which a search finds by its name and
	// the words it is about.
	custom := func(id, title, words string, draw func()) {
		if searching && !hit(title, words) || !searching && id != page {
			return
		}
		shown++
		group(title, draw)
	}
	content := func() {
		custom(pageStats, locales.SectionStats(), locales.StatsToday()+" "+locales.StatsApps()+" "+locales.StatsTop(), func() { a.statsView(c, t) })
		section(pageGeneral, locales.SectionGeneral(), func() {
			item(locales.RowLanguage(), locales.DetailLanguage(), func() { a.languageControl(c) })
			item(locales.RowHotkey(), a.hotkeyDetail(), func() { a.hotkeyControl(c) })
			item(locales.RowSnippetsHotkey(), a.slotDetail(slotSnippets), func() { a.slotControl(c, slotSnippets) })
			if a.win != nil {
				item(locales.RowLaunch(), locales.DetailLaunch(), func() {
					on := mygo.App.OpenAtLogin()
					if ui.Switch(c, &on).Label(locales.RowLaunch()).Changed() {
						if err := mygo.App.SetOpenAtLogin(on); err != nil {
							a.toastSettings(locales.LoginFailed(err.Error()))
						}
					}
				})
			}
			item(locales.RowMenuBar(), locales.DetailMenuBar(), func() {
				on := a.store.menuBar()
				if ui.Switch(c, &on).Label(locales.RowMenuBar()).Changed() {
					a.store.HideMenuBar = !on
					a.syncMenuBar()
					a.settingsChanged()
				}
			})
			item(locales.RowTheme(), locales.DetailTheme(), func() {
				choice := a.themeChoice()
				if ui.Segmented(c, &choice, themeLabels()...).Label(locales.RowTheme()).Changed() {
					a.setThemeChoice(choice)
				}
			})
			item(locales.RowZoom(), locales.DetailZoom(), func() {
				choice := a.zoomChoice()
				if ui.Segmented(c, &choice, zoomLabels()...).Label(locales.RowZoom()).Changed() {
					a.setZoomChoice(choice)
				}
			})
			item(locales.RowDock(), locales.DetailDock(), func() {
				on := !a.store.HideDock
				if ui.Switch(c, &on).Label(locales.RowDock()).Changed() {
					a.store.HideDock = !on
					a.syncDock()
					a.settingsChanged()
				}
			})
			item(locales.RowPanelTitle(), locales.DetailPanelTitle(), func() {
				on := !a.store.HideTitle
				if ui.Switch(c, &on).Label(locales.RowPanelTitle()).Changed() {
					a.store.HideTitle = !on
					a.settingsChanged()
				}
			})
		})
		section(pageHistory, locales.SectionHistory(), func() {
			item(locales.RowMaxHistory(), locales.DetailMaxHistory(), func() {
				labels := make([]string, len(maxHistoryChoices))
				for k, n := range maxHistoryChoices {
					labels[k] = locales.CountN(n)
					if n < 0 {
						labels[k] = locales.KeepDaysAll() // 不限
					}
				}
				cur := labels[choiceOf(maxHistoryChoices, a.maxHistoryChoiceValue(), 4)]
				if ui.Select(c, &cur, labels).Width(110).Label(locales.RowMaxHistory()).Changed() {
					for k, l := range labels {
						if l == cur {
							a.setMaxHistory(maxHistoryChoices[k])
						}
					}
					a.settingsChanged()
				}
			})
			n := len(a.store.History) - len(pinnedOnly(a.store.History))
			item(locales.RowMaxText(), locales.DetailMaxText(), func() {
				labels := maxTextLabels()
				cur := labels[a.maxTextChoice()]
				if ui.Select(c, &cur, labels).Width(110).Label(locales.RowMaxText()).Changed() {
					for k, l := range labels {
						if l == cur {
							a.store.MaxText = maxTextChoices[k]
						}
					}
					a.settingsChanged()
				}
			})
			item(locales.RowLinkTitles(), locales.DetailLinkTitles(), func() {
				on := !a.store.NoLinkTitles
				if ui.Switch(c, &on).Label(locales.RowLinkTitles()).Changed() {
					a.store.NoLinkTitles = !on
					a.titles.off.Store(!on)
					a.settingsChanged()
				}
			})
			a.ignoredAppsControls(c, item)
			item(locales.RowKeepDays(), locales.DetailKeepDays(), func() {
				choice := a.keepDaysChoice()
				if ui.Segmented(c, &choice, keepDaysLabels()...).Label(locales.RowKeepDays()).Changed() {
					a.setKeepDaysChoice(choice)
				}
			})
			item(locales.RowClearHistory(), locales.DetailClearHistory(n), func() {
				label := locales.ClearNow()
				if a.confirmClear {
					label = locales.ClearConfirm()
				}
				// The words of a button are cut when the row runs out of
				// room, which leaves "清空…" in its place: it keeps its width.
				if ui.Button(c, label).MinWidth(92).Shrink(0).Disabled(n == 0).Clicked() {
					a.clearHistory()
				}
			})
		})
		section(pageCopy, locales.SectionCopy(), func() {
			item(locales.RowEnterAction(), locales.DetailEnterAction(), func() {
				way := 0
				if a.store.PasteAfterCopy {
					way = 1
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					if ui.Segmented(c, &way, locales.OnlyCopy(), locales.CopyAndPaste()).Label(locales.RowEnterAction()).Changed() {
						a.store.PasteAfterCopy = way == 1
						a.settingsChanged()
					}
					if a.store.PasteAfterCopy {
						if err := canPaste(); err != nil {
							ui.Button(c, locales.GrantAccess()).MinWidth(72).Shrink(0).OnClick(a.askForAccess)
						}
					}
				})
			})
			item(locales.RowCopySound(), locales.DetailCopySound(), func() {
				on := a.store.CopySound
				if ui.Switch(c, &on).Label(locales.RowCopySound()).Changed() {
					a.store.CopySound = on
					a.settingsChanged()
					if on {
						a.ring() // the sound is heard as it is turned on
					}
				}
			})
			item(locales.RowAutoSpace(), locales.DetailAutoSpace(), func() {
				on := a.store.AutoSpace
				if ui.Switch(c, &on).Label(locales.RowAutoSpace()).Changed() {
					a.store.AutoSpace = on
					a.settingsChanged()
				}
			})
			item(locales.RowKeepFormat(), locales.DetailKeepFormat(), func() {
				on := !a.store.PlainText
				if ui.Switch(c, &on).Label(locales.RowKeepFormat()).Changed() {
					a.store.PlainText = !on
					a.settingsChanged()
				}
			})
			item(locales.RowCopyMode(), locales.DetailCopyMode(), func() {
				way := 0
				if a.store.CopyOnDouble {
					way = 1
				}
				if ui.Segmented(c, &way, locales.ClickOnce(), locales.ClickTwice()).Label(locales.RowCopyMode()).Changed() {
					a.store.CopyOnDouble = way == 1
					a.settingsChanged()
				}
			})
			item(locales.RowCloseAfter(), locales.DetailCloseAfter(), func() {
				closeAfter := !a.store.KeepOpen
				if ui.Switch(c, &closeAfter).Label(locales.RowCloseAfter()).Changed() {
					a.store.KeepOpen = !closeAfter
					a.settingsChanged()
				}
			})
		})
		custom(pageButtons, locales.SectionRowActions(), rowActionWords(), func() { a.rowActionsSettings(c, t) })
		section(pagePanel, locales.SectionPanel(), func() {
			item(locales.RowPanelPlace(), locales.DetailPanelPlace(), func() {
				labels := positionLabels()
				where := labels[0]
				for k, m := range positionModes {
					if m == a.store.PositionMode {
						where = labels[k]
					}
				}
				if ui.Select(c, &where, labels).Width(130).Label(locales.RowPanelPlace()).Changed() {
					for k, l := range labels {
						if l == where {
							a.store.PositionMode = positionModes[k]
						}
					}
					a.settingsChanged()
				}
			})
			item(locales.RowKeepSearch(), locales.DetailKeepSearch(), func() {
				on := a.store.KeepSearch
				if ui.Switch(c, &on).Label(locales.RowKeepSearch()).Changed() {
					a.store.KeepSearch = on
					a.settingsChanged()
				}
			})
			item(locales.RowRowLines(), locales.DetailRowLines(), func() {
				choice := a.rowLinesChoice()
				labels := make([]string, len(rowLinesChoices))
				for i, n := range rowLinesChoices {
					labels[i] = locales.LineCount(n)
				}
				if ui.Segmented(c, &choice, labels...).Label(locales.RowRowLines()).Changed() {
					a.store.RowLines = rowLinesChoices[choice]
					a.settingsChanged()
					a.resizePanel()
				}
			})
			item(locales.RowPreviewLength(), locales.DetailPreviewLength(), func() {
				choice := a.previewChoice()
				if ui.Segmented(c, &choice, previewLabels()...).Label(locales.RowPreviewLength()).Changed() {
					a.store.PreviewChars = previewChoices[choice]
					a.settingsChanged()
				}
			})
			item(locales.RowPreview(), locales.DetailPreview(), func() {
				choice := a.delayChoice()
				if ui.Segmented(c, &choice, delayLabels()...).Label(locales.RowPreview()).Changed() {
					a.store.HoverDelayMs = delayValues[choice]
					a.settingsChanged()
				}
			})
		})
		section(pageBackup, locales.SectionBackup(), func() {
			a.backupControls(c, item)
		})
		section(pageAbout, locales.SectionAbout(), func() {
			item(locales.RowVersion(), mygo.App.Version(), func() {
				if ui.Button(c, locales.CheckUpdatesButton()).MinWidth(72).Shrink(0).Clicked() {
					a.later(a.checkForUpdates)
				}
			})
		})
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.settingsSidebar(c, t)
		ui.Box(c).Width(1).Shrink(0).Background(t.Border)
		ui.Scroll(c.Key("page-" + page)).Grow(1).Shrink(1).Basis(0).MinWidth(0).FillHeight().Children(func() {
			ui.Column(c).Padding(20, 22).Gap(18).Children(func() {
				if !searching {
					ui.Text(c, settingsPageTitle(page)).FontSize(20).Bold().Padding(0, 4)
				}
				content()
				if searching && shown == 0 {
					ui.Text(c, locales.SettingsNoMatch(query)).TextColor(t.TextMuted).Padding(24, 4)
				}
			})
		})
	})
	// What the rows asked for, now that they are built: a backup's dialogs, and
	// the rest, which would otherwise wait for the panel to draw.
	a.flush()
	if len(a.pending) > 0 {
		c.Invalidate()
	}
}

// openSettings shows the settings window, making it anew if it was closed
// for good.
func (a *app) openSettings() {
	// A backup holds the history only when asked for that one time.
	a.backupHistory = false
	if a.settingsWin == nil || a.settingsWin.IsDestroyed() {
		a.newSettingsWindow()
	}
	if a.settingsWin == nil {
		return
	}
	a.confirmClear = false
	// The panel floats above every other window, the settings included: it
	// goes while the settings show, so that they can be read and moved, and
	// comes back as they close.
	a.panelWasUp = a.win != nil && !a.win.IsDestroyed() && a.win.IsVisible()
	if a.panelWasUp {
		a.hide()
	}
	a.settingsWin.Show()
	a.settingsWin.Focus()
}

// The settings window's size, in the points it draws in: wide enough that
// every row fits its label, its explanation and its control, as a control cut
// short shows "…" where its words should be.
const (
	settingsWidth     = 800
	settingsHeight    = 620
	settingsMinWidth  = 700
	settingsMinHeight = 420
)

// settingsSize is the settings window's size on the screen at the zoom
// chosen, as much of it as the screen has room for.
func (a *app) settingsSize() (int, int) {
	z := a.store.zoom()
	w, h := zoomed(settingsWidth, z), zoomed(settingsHeight, z)
	if a.win != nil {
		wa := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).WorkArea
		w, h = min(w, wa.Width), min(h, wa.Height)
	}
	return w, h
}

// resizeSettings gives the settings window the size of the zoom, unless the
// user has given it one of their own since it was last given one.
func (a *app) resizeSettings() {
	if a.settingsWin == nil || a.settingsWin.IsDestroyed() {
		return
	}
	if w, h := a.settingsWin.Size(); w != a.settingsSized[0] || h != a.settingsSized[1] {
		return
	}
	w, h := a.settingsSize()
	z := a.store.zoom()
	a.settingsWin.SetMinimumSize(zoomed(settingsMinWidth, z), zoomed(settingsMinHeight, z))
	a.settingsWin.SetSize(w, h)
	// As the window reports it, which is what the next look compares.
	a.settingsSized[0], a.settingsSized[1] = a.settingsWin.Size()
}

func (a *app) newSettingsWindow() {
	if a.win == nil {
		return // under go test there are no windows
	}
	sw, sh := a.settingsSize()
	z := a.store.zoom()
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: locales.SettingsTitle(),
		Width: sw, Height: sh, MinWidth: zoomed(settingsMinWidth, z), MinHeight: zoomed(settingsMinHeight, z),
		Hidden: true, Content: ui.View(a.settingsView),
	})
	a.settingsSized[0], a.settingsSized[1] = w.Size()
	// Closing the window hides it, so that the settings open again. Not as
	// the app quits: quitting closes every window, and a window that will not
	// close keeps the app from quitting, which made ⌘Q and the menu's Quit
	// do nothing.
	w.OnClose(func(e *mygo.CloseEvent) {
		if a.settingsMayClose() {
			return
		}
		e.PreventDefault()
		a.closeSettings()
	})
	a.settingsWin = w
}

// openAccessibilitySettings takes the user to where the system's Accessibility
// permission is given, which pasting into another app is not allowed without.
func openAccessibilitySettings() {
	mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility")
}
