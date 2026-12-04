package main

import (
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// A link is told apart by the page it opens more than by its address: a row
// of a link shows the page's title over the address, once it is fetched. It
// is fetched once for each link, beside the main thread, when its row is
// first drawn, and kept with the copy.
//
// Fetching a page is a request the user did not make. A link that carries a
// secret in its query — a one-time sign-in, a reset of a password — is one a
// request could use up, and is never fetched; and the settings turn the
// fetching off.

// titleFetch is how long a page has to answer, and how much of it is read: a
// title is in a page's head.
const (
	titleFetchWait = 5 * time.Second
	titleFetchMax  = 512 << 10
)

// titleWorkers is how many pages are fetched at once: a history scrolled
// through draws many links.
const titleWorkers = 2

// secretParam is a word in a link's query that says the link may carry a
// secret: the request for its title could be the one it was made for.
var secretParam = regexp.MustCompile(`(?i)(token|code|key|sig|auth|ticket|pass|session|otp|nonce|secret|credential|magic|login|reset|verify|invite)`)

// fetchable reports whether the title of link may be fetched.
func fetchable(link string) bool {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	for k := range u.Query() {
		if secretParam.MatchString(k) {
			return false
		}
	}
	return !secretParam.MatchString(u.Fragment)
}

var (
	titleTag   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	ogTitleTag = regexp.MustCompile(`(?is)<meta[^>]+property=["']og:title["'][^>]*content=["']([^"']*)["']`)
)

// pageTitle is the title an HTML page gives itself, its og:title first.
func pageTitle(page string) string {
	for _, re := range []*regexp.Regexp{ogTitleTag, titleTag} {
		if m := re.FindStringSubmatch(page); m != nil {
			if t := oneSpace(html.UnescapeString(m[1])); t != "" {
				return headRunes(t, 200)
			}
		}
	}
	return ""
}

// fetchTitle asks link for its page and reads its title; "" when it has none,
// or did not answer as a page.
func fetchTitle(link string) string {
	client := &http.Client{Timeout: titleFetchWait}
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return ""
	}
	// A browser's words, without a name of this app's: some sites answer a
	// script's request with a page that says to use a browser.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15")
	req.Header.Set("Accept", "text/html")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "html") {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, titleFetchMax))
	return pageTitle(string(b))
}

// titles keeps which links were asked about, and the workers asking.
type titles struct {
	mu    sync.Mutex
	asked map[string]bool
	queue chan string
	start sync.Once
	fetch func(string) string // the tests'; nil fetches the page
}

// wantTitle asks for the title of x's link, once, when the settings let it.
func (a *app) wantTitle(x Snippet) {
	if a.store.NoLinkTitles || x.LinkTitle != "" {
		return
	}
	link := strings.TrimSpace(x.Body)
	if !fetchable(link) {
		return
	}
	t := &a.titles
	t.mu.Lock()
	if t.asked == nil {
		t.asked = map[string]bool{}
	}
	if t.asked[link] {
		t.mu.Unlock()
		return
	}
	t.asked[link] = true
	t.mu.Unlock()
	t.start.Do(func() {
		t.queue = make(chan string, 256)
		for range titleWorkers {
			go a.titleWorker()
		}
	})
	select {
	case t.queue <- link:
	default:
		// A queue this long is a history scrolled through fast: the link is
		// asked about again when it is drawn again.
		t.mu.Lock()
		delete(t.asked, link)
		t.mu.Unlock()
	}
}

func (a *app) titleWorker() {
	for link := range a.titles.queue {
		fetch := a.titles.fetch
		if fetch == nil {
			fetch = fetchTitle
		}
		title := fetch(link)
		if title == "" {
			continue
		}
		a.main(func() { a.giveTitle(link, title) })
	}
}

// giveTitle keeps title as the page's of every copy of link.
func (a *app) giveTitle(link, title string) {
	changed := false
	for _, xs := range []*[]Snippet{&a.store.History, &a.store.Snippets} {
		for i := range *xs {
			x := &(*xs)[i]
			if x.LinkTitle == "" && x.Image == "" && len(x.Files) == 0 && strings.TrimSpace(x.Body) == link {
				x.LinkTitle = title
				changed = true
			}
		}
	}
	if !changed {
		return
	}
	a.save()
	a.refresh()
	a.invalidate()
}
