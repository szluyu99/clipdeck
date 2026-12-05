package main

import (
	"errors"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// A link is told apart by the page it opens more than by its address: a row
// of a link shows the page's title over the address, once it is fetched. It
// is fetched once for each link, beside the main thread, when its row is
// first drawn, and kept with the copy.
//
// Fetching a page is a request the user did not make. A link that carries a
// secret — a one-time sign-in, a reset of a password, in its query or its
// path — is one a request could use up, and is never fetched; nor is a page
// on this machine or the local network, where a GET can be a router's reboot
// or an intranet's approval; and a redirect is held to the same rules as the
// link. The settings turn the fetching off.

// titleFetch is how long a page has to answer, and how much of it is read: a
// title is in a page's head.
const (
	titleFetchWait = 5 * time.Second
	titleFetchMax  = 512 << 10
)

// titleWorkers is how many pages are fetched at once: a history scrolled
// through draws many links.
const titleWorkers = 2

// titleRedirects is how many redirects a page may take to answer.
const titleRedirects = 3

// secretParam is a word in a link's query that says the link may carry a
// secret: the request for its title could be the one it was made for.
var secretParam = regexp.MustCompile(`(?i)(token|code|key|sig|auth|ticket|pass|session|otp|nonce|secret|credential|magic|login|reset|verify|invite)`)

// fetchable reports whether the title of link may be fetched, by what it
// says: a host that names this machine or the local network is never asked,
// and one whose name hides such an address is refused as it is dialled.
func fetchable(link string) bool {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	if localHost(u.Hostname()) {
		return false
	}
	for k := range u.Query() {
		if secretParam.MatchString(k) {
			return false
		}
	}
	return !secretParam.MatchString(u.EscapedPath()) && !secretParam.MatchString(u.Fragment)
}

// localHost reports whether host names this machine or the local network, by
// its name or its address.
func localHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") || !strings.Contains(h, ".") && net.ParseIP(h) == nil {
		return true // a name of one word is the local network's
	}
	if ip := net.ParseIP(h); ip != nil {
		return privateIP(ip)
	}
	return false
}

// privateIP reports whether ip is this machine's, the local network's, or
// otherwise not the internet's.
func privateIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.Equal(net.IPv4bcast) || ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1]&0xc0 == 64 // shared address space, 100.64/10
}

// titleClient is the client the titles are fetched with: one that dials no
// address privateIP refuses, whatever the name resolved to, and follows a
// redirect only to a link fetchable would fetch.
var titleClient = &http.Client{
	Timeout: titleFetchWait,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout: titleFetchWait,
			Control: func(_, address string, _ syscall.RawConn) error {
				host, _, err := net.SplitHostPort(address)
				if err != nil {
					return err
				}
				if ip := net.ParseIP(host); ip == nil || privateIP(ip) {
					return errors.New("a page on the local network is not asked for its title")
				}
				return nil
			},
		}).DialContext,
		TLSHandshakeTimeout:   titleFetchWait,
		ResponseHeaderTimeout: titleFetchWait,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= titleRedirects || !fetchable(req.URL.String()) {
			return http.ErrUseLastResponse
		}
		return nil
	},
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
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return ""
	}
	// A browser's words, without a name of this app's: some sites answer a
	// script's request with a page that says to use a browser.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15")
	req.Header.Set("Accept", "text/html")
	resp, err := titleClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "html") {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, titleFetchMax))
	return pageTitle(pageText(b, resp.Header.Get("Content-Type")))
}

// charsetTag finds the charset a page names in its head: <meta charset> or
// the http-equiv Content-Type's.
var charsetTag = regexp.MustCompile(`(?i)<meta[^>]+charset=["']?\s*([a-z0-9_-]+)`)

// pageText is the page b as text. Many Chinese sites still write GBK, which
// read as UTF-8 is a title of question marks; it is read as what it is. A page
// in another encoding that is not UTF-8 has no title rather than a garbled
// one.
func pageText(b []byte, contentType string) string {
	charset := ""
	if _, params, err := mime.ParseMediaType(contentType); err == nil {
		charset = params["charset"]
	}
	if charset == "" {
		if m := charsetTag.FindSubmatch(b[:min(len(b), 4096)]); m != nil {
			charset = string(m[1])
		}
	}
	switch strings.ToLower(charset) {
	case "gbk", "gb2312", "gb18030", "x-gbk", "cp936", "euc-cn":
		if out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(b); err == nil {
			return string(out)
		}
		return ""
	}
	if !utf8.Valid(b) {
		// Cut mid-letter by the limit on what is read, the page's end may
		// be half a letter: what comes before is still read.
		valid := strings.ToValidUTF8(string(b), "\uFFFD")
		if strings.Count(valid, "\uFFFD") > 1 {
			return ""
		}
		return valid
	}
	return string(b)
}

// titles keeps which links were asked about, and the workers asking.
type titles struct {
	mu    sync.Mutex
	asked map[string]bool
	queue chan string
	start sync.Once
	fetch func(string) string // the tests'; nil fetches the page
	// off is the settings' switch as the workers read it: a link queued before
	// it was turned off is not asked for after.
	off atomic.Bool
}

// wantTitle asks for the title of x's link, once, when the settings let it.
func (a *app) wantTitle(x Snippet) {
	if a.store.NoLinkTitles || x.LinkTitle != "" {
		return
	}
	link := strings.TrimSpace(x.Body)
	t := &a.titles
	t.off.Store(false)
	// Asked once: a link whose page did not answer, or may not be asked, is
	// drawn every frame, and parsing it again each time is what is saved.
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
	if !fetchable(link) {
		return
	}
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
		if a.titles.off.Load() {
			continue
		}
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
	if a.store.NoLinkTitles {
		return
	}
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
