package main

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo"
)

// linkOf is the web address a copy is, when its whole text is one: a link
// copied from a browser's address bar or a chat. A sentence that holds a link
// is not one — which of its words to open is a guess, and opening the wrong
// page is worse than opening none.
func linkOf(x Snippet) string {
	if !x.isText() {
		return ""
	}
	s := strings.TrimSpace(x.Body)
	if s == "" || len(s) > 8192 || strings.ContainsAny(s, " \t\r\n") {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return s
}

// openLink opens the chosen copy in the browser, when it is a link, and puts
// the panel away: the page is where the user is going.
func (a *app) openLink() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	if a.chosenFiles() {
		a.openFiles() // ⌘O opens what the row is, files as a link
		return
	}
	if a.rows[a.selected].Image != "" {
		a.openPicture()
		return
	}
	link := linkOf(a.rows[a.selected])
	if link == "" {
		return
	}
	open := a.openURL
	if open == nil {
		open = mygo.Shell.OpenExternal
	}
	// A link the system could not open leaves the panel up, where the copy
	// still is.
	if open(link) != nil {
		return
	}
	if !a.pinned {
		a.hide()
	}
}
