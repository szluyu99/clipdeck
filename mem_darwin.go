package main

import (
	"encoding/binary"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	rusageOnce    sync.Once
	procPidRusage func(pid, flavor int32, buf unsafe.Pointer) int32
)

// memoryUsage is the app's physical footprint, as Activity Monitor shows
// it: ri_phys_footprint of rusage_info_v2, after a 16-byte UUID and seven
// counters.
func memoryUsage() (uint64, bool) {
	rusageOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			purego.RegisterLibFunc(&procPidRusage, lib, "proc_pid_rusage")
		}
	})
	if procPidRusage == nil {
		return 0, false
	}
	var info [512]byte
	if procPidRusage(int32(os.Getpid()), 2, unsafe.Pointer(&info[0])) != 0 {
		return 0, false
	}
	return binary.LittleEndian.Uint64(info[72:]), true
}
