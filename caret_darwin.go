//go:build darwin

package main

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

// Where the caret is, the app in front says through the Accessibility API, if
// it says: AppKit's text views do, and so do most native fields; Electron's
// and many web views keep it to themselves. Only an app with the
// Accessibility permission is told, which pasting needs already.

var (
	caretOnce       sync.Once
	axApplication   func(pid int32) uintptr
	axCopyAttr      func(el, attr uintptr, out *uintptr) int32
	axCopyParamAttr func(el, attr, param uintptr, out *uintptr) int32
	axSetTimeout    func(el uintptr, seconds float32) int32
	axValueGet      func(v uintptr, typ uint32, out unsafe.Pointer) bool
	axValueCreate   func(typ uint32, in unsafe.Pointer) uintptr
	cfString        func(alloc uintptr, s string, encoding uint32) uintptr
	cfRelease       func(cf uintptr)
	caretAttrs      struct{ focused, selected, bounds uintptr }
)

const (
	axValueCGRect  = 3
	axValueCFRange = 4
	utf8Encoding   = 0x08000100
	// caretWait is how long an app is given to say where its caret is: one
	// that has stopped answering would hold the panel up for the six seconds
	// the system waits by default.
	caretWait = 0.2
)

func loadCaret() bool {
	caretOnce.Do(func() {
		services, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		core, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&axCopyAttr, services, "AXUIElementCopyAttributeValue")
		purego.RegisterLibFunc(&axCopyParamAttr, services, "AXUIElementCopyParameterizedAttributeValue")
		purego.RegisterLibFunc(&axSetTimeout, services, "AXUIElementSetMessagingTimeout")
		purego.RegisterLibFunc(&axValueGet, services, "AXValueGetValue")
		purego.RegisterLibFunc(&axValueCreate, services, "AXValueCreate")
		purego.RegisterLibFunc(&cfString, core, "CFStringCreateWithCString")
		purego.RegisterLibFunc(&cfRelease, core, "CFRelease")
		purego.RegisterLibFunc(&axApplication, services, "AXUIElementCreateApplication")
		if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		caretAttrs.focused = cfString(0, "AXFocusedUIElement", utf8Encoding)
		caretAttrs.selected = cfString(0, "AXSelectedTextRange", utf8Encoding)
		caretAttrs.bounds = cfString(0, "AXBoundsForRange", utf8Encoding)
	})
	return axApplication != nil && caretAttrs.bounds != 0
}

type cfRange struct{ loc, len int64 }

type cgRect struct{ x, y, w, h float64 }

// caretRect is the caret of the focused text in the app in front, in the
// screen's points from its top left, as the panel is placed; false when no
// app says where it is.
func caretRect() (mygo.Rectangle, bool) {
	loadPaste()
	if axTrusted == nil || !axTrusted() || !loadCaret() {
		return mygo.Rectangle{}, false
	}
	// The app in front is asked, not the system as a whole, whose focused
	// element is often "cannot complete" for an app that answers itself.
	pid := frontPID()
	if pid <= 0 {
		return mygo.Rectangle{}, false
	}
	front := axApplication(pid)
	if front == 0 {
		return mygo.Rectangle{}, false
	}
	defer cfRelease(front)
	axSetTimeout(front, caretWait)
	var el uintptr
	if axCopyAttr(front, caretAttrs.focused, &el) != 0 || el == 0 {
		return mygo.Rectangle{}, false
	}
	defer cfRelease(el)
	axSetTimeout(el, caretWait)
	var sel uintptr
	if axCopyAttr(el, caretAttrs.selected, &sel) != 0 || sel == 0 {
		return mygo.Rectangle{}, false
	}
	var r cfRange
	ok := axValueGet(sel, axValueCFRange, unsafe.Pointer(&r))
	cfRelease(sel)
	if !ok {
		return mygo.Rectangle{}, false
	}
	// A caret is a range of nothing, which some fields give no bounds for:
	// the character after it, or the one before at the end of the text, is
	// where it is as well.
	for _, try := range []cfRange{r, {r.loc, 1}, {r.loc - 1, 1}} {
		if try.loc < 0 {
			continue
		}
		if b, ok := boundsOf(el, try); ok {
			if try.loc < r.loc {
				b.X += b.Width // after the character before it
			}
			b.Width = 0
			return b, true
		}
	}
	return mygo.Rectangle{}, false
}

// boundsOf is where the range r of the text el is on the screen.
func boundsOf(el uintptr, r cfRange) (mygo.Rectangle, bool) {
	param := axValueCreate(axValueCFRange, unsafe.Pointer(&r))
	if param == 0 {
		return mygo.Rectangle{}, false
	}
	defer cfRelease(param)
	var v uintptr
	if axCopyParamAttr(el, caretAttrs.bounds, param, &v) != 0 || v == 0 {
		return mygo.Rectangle{}, false
	}
	defer cfRelease(v)
	var rect cgRect
	if !axValueGet(v, axValueCGRect, unsafe.Pointer(&rect)) || rect.h <= 0 {
		return mygo.Rectangle{}, false
	}
	return mygo.Rectangle{X: int(rect.x), Y: int(rect.y), Width: int(rect.w), Height: int(rect.h)}, true
}

// frontPID is the process of the application in front, which the panel, not
// yet shown, is not.
func frontPID() int32 {
	ws := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
	if ws == 0 {
		return 0
	}
	app := ws.Send(objc.RegisterName("frontmostApplication"))
	if app == 0 {
		return 0
	}
	return int32(objc.Send[int32](app, objc.RegisterName("processIdentifier")))
}
