//go:build !darwin && !linux && !windows

package main

import "runtime"

// memoryUsage is what the Go runtime took from the system, where the
// system's own count is not read.
func memoryUsage() (uint64, bool) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys, true
}
