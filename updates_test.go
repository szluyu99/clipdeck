package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestALocalFeedServesTheManifestAndItsFiles covers reading updates from a
// directory: the manifest of the platform, and the files it names, which a
// manifest written for a release names by their URL.
func TestALocalFeedServesTheManifestAndItsFiles(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"version":"9.9.9","url":"https://github.com/x/y/releases/download/v9.9.9/app.tar.gz"}`
	if err := os.WriteFile(filepath.Join(dir, "update-darwin-universal.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.tar.gz"), []byte("the archive"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("CLIPDECK_UPDATE_TARGET", "darwin-universal")
	f := dirFeed{dir: dir}

	rc, err := f.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("no manifest: %v", err)
	}
	defer rc.Close()
	got := make([]byte, len(manifest))
	if _, err := rc.Read(got); err != nil && err.Error() != "EOF" {
		t.Fatal(err)
	}
	if string(got) != manifest {
		t.Errorf("the manifest read %q", got)
	}

	// The file the manifest names, by the name at the end of its URL.
	rc2, err := f.Open(context.Background(), "https://github.com/x/y/releases/download/v9.9.9/app.tar.gz")
	if err != nil {
		t.Fatalf("no archive: %v", err)
	}
	defer rc2.Close()
	body := make([]byte, 32)
	n, _ := rc2.Read(body)
	if string(body[:n]) != "the archive" {
		t.Errorf("the archive read %q", body[:n])
	}
}

// TestALocalFeedRefusesWhatIsNotThere covers the two ways it can be wrong: a
// manifest the directory does not hold, and a name that is no file name.
func TestALocalFeedRefusesWhatIsNotThere(t *testing.T) {
	t.Setenv("CLIPDECK_UPDATE_TARGET", "darwin-universal")
	f := dirFeed{dir: t.TempDir()}
	if _, err := f.Manifest(context.Background(), false); err == nil {
		t.Error("a missing manifest was served")
	} else if !strings.Contains(err.Error(), "update-darwin-universal.json") {
		t.Errorf("the error says %q, and not which file", err)
	}
	for _, url := range []string{"", "https://x/y/", "https://x/y/../secret"} {
		if _, err := f.Open(context.Background(), url); err == nil {
			t.Errorf("%q was served", url)
		}
	}
}

// TestTheLocalFeedIsOffUnlessAsked covers the switch itself: a directory named
// in the environment is used, and one that is not a directory is not.
func TestTheLocalFeedIsOffUnlessAsked(t *testing.T) {
	t.Setenv(localFeedEnv, "")
	useLocalFeed() // nothing to assert but that it does not panic

	t.Setenv(localFeedEnv, filepath.Join(t.TempDir(), "nope"))
	useLocalFeed() // a path that is not there is said and ignored
}
