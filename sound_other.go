//go:build !darwin

package main

import "github.com/egoist/mygo"

// beep plays the alert sound for a copy made.
func beep() { mygo.Shell.Beep() }
