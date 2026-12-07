//go:build !darwin

package main

import "github.com/egoist/mygo"

// writeFiles puts the files at paths on the clipboard, as mygo writes them.
func writeFiles(paths []string) error { return mygo.Clipboard.WriteFiles(paths...) }

// clipboardFileList would be every file on the clipboard; elsewhere mygo's
// ReadFiles is all there is of one.
func clipboardFileList() []string { return nil }
