package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The pages of the settings, in the order the sidebar lists them.
const (
	pageStats   = "stats"
	pageGeneral = "general"
	pageHistory = "history"
	pageCopy    = "copy"
	pageButtons = "buttons"
	pagePanel   = "panel"
	pageBackup  = "backup"
	pageAbout   = "about"
)

var settingsPages = []string{pageStats, pageGeneral, pageHistory, pageCopy, pageButtons, pagePanel, pageBackup, pageAbout}

// settingsPageTitle is what the sidebar and the page call a page.
func settingsPageTitle(page string) string {
	switch page {
	case pageStats:
		return locales.SectionStats()
	case pageHistory:
		return locales.SectionHistory()
	case pageCopy:
		return locales.SectionCopy()
	case pageButtons:
		return locales.SectionRowActions()
	case pagePanel:
		return locales.SectionPanel()
	case pageBackup:
		return locales.SectionBackup()
	case pageAbout:
		return locales.SectionAbout()
	}
	return locales.SectionGeneral()
}

// pageIcon is the icon of a page in the sidebar.
func pageIcon(page string) *ui.SVG {
	switch page {
	case pageStats:
		return statsIcon
	case pageHistory:
		return clockIcon
	case pageCopy:
		return pathIcon
	case pageButtons:
		return buttonsIcon
	case pagePanel:
		return panelIcon
	case pageBackup:
		return archiveIcon
	case pageAbout:
		return infoIcon
	}
	return gearIcon
}

// settingsPage is the page the settings show: the one last chosen, which the
// store keeps, so that they open where they were left.
func (a *app) settingsPage() string {
	if slices.Contains(settingsPages, a.store.SettingsPage) {
		return a.store.SettingsPage
	}
	return pageStats
}

// showSettingsPage turns the settings to page, the search let go.
func (a *app) showSettingsPage(page string) {
	if !slices.Contains(settingsPages, page) {
		return
	}
	a.settingsQuery = ""
	if a.store.SettingsPage != page {
		a.store.SettingsPage = page
		a.save()
	}
	a.settingsChanged()
}

// openSettingsAt opens the settings on page: where the thing to change is.
func (a *app) openSettingsAt(page string) {
	a.showSettingsPage(page)
	a.openSettings()
}

// settingsSidebar is the settings' search, and their pages.
func (a *app) settingsSidebar(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Width(200).Shrink(0).Padding(14, 10).Gap(10).Children(func() {
		if ui.SearchField(c, &a.settingsQuery).Label(locales.SettingsSearch()).Changed() {
			c.Invalidate()
		}
		selected := a.settingsPage()
		if a.settingsQuery != "" {
			selected = "" // the results are every page's
		}
		if ui.Sidebar(c, &selected, func() {
			for _, p := range settingsPages {
				ui.SidebarItem(c, p, pageIcon(p), settingsPageTitle(p))
			}
		}).Grow(1).Changed() && selected != "" {
			page := selected
			a.later(func() { a.showSettingsPage(page) })
		}
	})
}

// rowActionWords are what a search finds the row buttons' page by: the name
// of every button and kind.
func rowActionWords() string {
	var w []string
	for _, g := range actionGroups {
		w = append(w, groupName(g))
		for _, k := range groupActions[g] {
			w = append(w, rowActionName(k))
		}
	}
	return strings.Join(w, " ")
}

var (
	statsIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20V10"/><path d="M10 20V4"/><path d="M16 20v-7"/><path d="M22 20H2"/></svg>`))
	clockIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>`))
	buttonsIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="8" width="18" height="8" rx="3"/><path d="M8 12h.01"/><path d="M12 12h.01"/><path d="M16 12h.01"/></svg>`))
	panelIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/></svg>`))
	archiveIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="5" rx="1"/><path d="M5 9v10a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9"/><path d="M10 13h4"/></svg>`))
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 11v6"/><path d="M12 7.5h.01"/></svg>`))
)
