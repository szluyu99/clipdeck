//go:build !darwin

package main

import "errors"

// shellFileIcon has no icons to read on a platform without application
// bundles: the rows show the source's name alone.
func shellFileIcon(string, int) ([]byte, error) {
	return nil, errors.New("mygo: no application icons on this platform")
}

func shellTypeIcon(string, int) ([]byte, error) {
	return nil, errors.New("mygo: no file icons on this platform")
}
