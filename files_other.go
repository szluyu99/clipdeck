//go:build !darwin

package main

import "github.com/egoist/mygo"

// writeFiles puts the files at paths on the clipboard, as mygo writes them.
func writeFiles(paths []string) error { return mygo.Clipboard.WriteFiles(paths...) }
