package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestABuildOfOneArchitectureAsksForTheUniversalApp covers the feed a build is
// given: the releases of the Mac app are the universal one, so a build of one
// architecture would ask for a manifest that is not published and every check
// would fail with a 404.
func TestABuildOfOneArchitectureAsksForTheUniversalApp(t *testing.T) {
	for _, target := range []string{"darwin-arm64", "darwin-amd64"} {
		f, ok := feedFor(target).(githubFeed)
		if !ok {
			t.Fatalf("a %s build reads %T, not the releases", target, feedFor(target))
		}
		if f.target != universalApp {
			t.Errorf("a %s build asks for %s, and the releases publish %s", target, f.target, universalApp)
		}
		if f.base != githubBase {
			t.Errorf("a %s build reads %q, not the releases", target, f.base)
		}
	}
	// The app the releases ship, and every platform that publishes its own
	// manifest, keep the feed the build was made with.
	for _, target := range []string{universalApp, "linux-amd64", "linux-arm64", "windows-amd64", "windows-arm64"} {
		if src := feedFor(target); src != nil {
			t.Errorf("a %s build was given %T, and its own manifest is published", target, src)
		}
	}
}

// TestTheManifestIsReadFromTheRelease covers the reading itself: one file, by
// the name of the platform, from the directory of the newest release.
func TestTheManifestIsReadFromTheRelease(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/update-darwin-universal.json":
			io.WriteString(w, `{"version":"1.2.3"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	feed := githubFeed{base: srv.URL, target: universalApp}
	body, err := feed.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("reading the manifest: %v", err)
	}
	defer body.Close()
	b, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"version":"1.2.3"}` {
		t.Errorf("the manifest read back as %q", got)
	}
	if len(asked) != 1 || asked[0] != "/update-darwin-universal.json" {
		t.Errorf("the release was asked for %v", asked)
	}
}

// TestAManifestThatIsNotPublishedSaysSo covers the message the user sees: the
// address asked for and the status it gave, not the page that came with it.
func TestAManifestThatIsNotPublishedSaysSo(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	feed := githubFeed{base: srv.URL, target: "darwin-arm64"}
	if _, err := feed.Manifest(context.Background(), false); err == nil {
		t.Fatal("a manifest that is not published was read")
	} else if !strings.Contains(err.Error(), "update-darwin-arm64.json: 404") {
		t.Errorf("the error says %q, not the file and its status", err)
	}
}

// TestTheFileAManifestNamesIsFetched covers the download: the manifest names a
// URL, and that URL is what is read.
func TestTheFileAManifestNamesIsFetched(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clipdeck-1.2.3-darwin-universal.dmg" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, "the app")
	}))
	defer srv.Close()

	feed := githubFeed{base: srv.URL, target: universalApp}
	body, err := feed.Open(context.Background(), srv.URL+"/clipdeck-1.2.3-darwin-universal.dmg")
	if err != nil {
		t.Fatalf("opening the file: %v", err)
	}
	defer body.Close()
	b, _ := io.ReadAll(body)
	if string(b) != "the app" {
		t.Errorf("the file read back as %q", b)
	}
	if _, err := feed.Open(context.Background(), srv.URL+"/gone.dmg"); err == nil {
		t.Error("a file that is not there was opened")
	}
}
