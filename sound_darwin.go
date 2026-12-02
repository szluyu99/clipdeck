//go:build darwin

package main

import (
	"sync"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo"
)

var (
	soundOnce sync.Once
	playAlert func(id uint32)
)

func loadSound() {
	soundOnce.Do(func() {
		toolbox, err := purego.Dlopen("/System/Library/Frameworks/AudioToolbox.framework/AudioToolbox", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&playAlert, toolbox, "AudioServicesPlaySystemSound")
	})
}

// beep plays the user's alert sound for a copy made. The app is not the one in
// front at that moment, a panel closing behind the copy: AppKit's own beep
// says nothing there, where the system's alert plays.
func beep() {
	loadSound()
	if playAlert != nil {
		const preferredAlert = 0x1000 // kSystemSoundID_UserPreferredAlert
		playAlert(preferredAlert)
		return
	}
	mygo.Shell.Beep()
}
