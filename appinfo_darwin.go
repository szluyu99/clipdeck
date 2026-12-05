//go:build darwin

package main

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// appAt is the application whose bundle is at path, as its Info.plist names
// it: plutil reads the binary plists most bundles have, as JSON.
func appAt(path string) (Source, error) {
	out, err := exec.Command("plutil", "-convert", "json", "-o", "-", filepath.Join(path, "Contents", "Info.plist")).Output()
	if err != nil {
		return Source{}, err
	}
	var info struct {
		ID          string `json:"CFBundleIdentifier"`
		DisplayName string `json:"CFBundleDisplayName"`
		Name        string `json:"CFBundleName"`
	}
	if err := json.Unmarshal(out, &info); err != nil {
		return Source{}, err
	}
	if info.ID == "" {
		return Source{}, errors.New("no bundle identifier")
	}
	name := info.DisplayName
	if name == "" {
		// The Finder's name, which is the bundle's: the one the user knows.
		name = strings.TrimSuffix(filepath.Base(path), ".app")
	}
	return Source{ID: info.ID, Name: name, Path: path}, nil
}
