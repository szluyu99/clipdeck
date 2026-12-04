//go:build darwin

package main

import "github.com/egoist/mygo"

// shellFileIcon reads the icon of an application bundle, as Finder draws it.
func shellFileIcon(path string, size int) ([]byte, error) {
	return mygo.Shell.FileIcon(path, size)
}

func shellTypeIcon(ext string, size int) ([]byte, error) {
	return mygo.Shell.TypeIcon(ext, size)
}
