//go:build !darwin

package main

import "errors"

// appAt has no application bundles to read on this platform, where the app
// a copy was made in is not known either.
func appAt(string) (Source, error) {
	return Source{}, errors.New("no application bundles on this platform")
}
