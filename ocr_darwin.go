//go:build darwin

package main

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Text in a picture is read by Vision, the framework Live Text and Spotlight
// read it with: on the machine, in Chinese and English, in about a second for
// a screenshot. It is asked through the Objective-C runtime, as the rest of
// the system is, with no cgo.

var (
	visionOnce sync.Once
	visionErr  error
	poolPush   func() uintptr
	poolPop    func(uintptr)
)

func loadVision() error {
	visionOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/Vision.framework/Vision", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			visionErr = err
			return
		}
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			visionErr = err
			return
		}
		purego.RegisterLibFunc(&poolPush, lib, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&poolPop, lib, "objc_autoreleasePoolPop")
		if objc.GetClass("VNRecognizeTextRequest") == 0 {
			visionErr = errors.New("no VNRecognizeTextRequest")
		}
	})
	return visionErr
}

// recognitionLanguages are the languages a picture is read in, the first
// preferred: a screenshot of this user's is most likely Chinese and English.
var recognitionLanguages = []string{"zh-Hans", "zh-Hant", "en-US"}

// recognizeText reads the text in the picture data, a line of the result for
// each line Vision found, top to bottom, and the codes in it, QR codes and
// the rest, by what they say. One pass of Vision does both.
func recognizeText(data []byte) (pictureText, error) {
	if err := loadVision(); err != nil {
		return pictureText{}, err
	}
	if len(data) == 0 {
		return pictureText{}, errors.New("no picture")
	}
	// The objects made are released with the pool, on the thread that made
	// them.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := poolPush()
	defer poolPop(pool)

	sel := objc.RegisterName
	nsdata := objc.ID(objc.GetClass("NSData")).Send(sel("dataWithBytes:length:"), unsafe.Pointer(&data[0]), uint(len(data)))
	options := objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionary"))
	handler := objc.ID(objc.GetClass("VNImageRequestHandler")).Send(sel("alloc")).Send(sel("initWithData:options:"), nsdata, options)
	if handler == 0 {
		return pictureText{}, errors.New("the picture cannot be read")
	}
	defer handler.Send(sel("release"))
	req := objc.ID(objc.GetClass("VNRecognizeTextRequest")).Send(sel("alloc")).Send(sel("init"))
	if req == 0 {
		return pictureText{}, errors.New("no text request")
	}
	defer req.Send(sel("release"))
	req.Send(sel("setRecognitionLevel:"), 0) // accurate: the fast level reads no Chinese
	req.Send(sel("setUsesLanguageCorrection:"), true)
	langs := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
	for _, l := range recognitionLanguages {
		langs.Send(sel("addObject:"), nsString(l))
	}
	req.Send(sel("setRecognitionLanguages:"), langs)
	reqs := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("arrayWithObject:"), req)
	codes := objc.ID(objc.GetClass("VNDetectBarcodesRequest")).Send(sel("alloc")).Send(sel("init"))
	if codes != 0 {
		defer codes.Send(sel("release"))
		reqs.Send(sel("addObject:"), codes)
	}
	var nserr objc.ID
	if !objc.Send[bool](handler, sel("performRequests:error:"), reqs, unsafe.Pointer(&nserr)) {
		msg := "the text was not read"
		if nserr != 0 {
			msg = goString(nserr.Send(sel("localizedDescription")))
		}
		return pictureText{}, errors.New(msg)
	}
	results := req.Send(sel("results"))
	n := objc.Send[uint](results, sel("count"))
	lines := make([]string, 0, n)
	for i := uint(0); i < n; i++ {
		obs := results.Send(sel("objectAtIndex:"), i)
		best := obs.Send(sel("topCandidates:"), uint(1)).Send(sel("firstObject"))
		if best == 0 {
			continue
		}
		if s := strings.TrimSpace(goString(best.Send(sel("string")))); s != "" {
			lines = append(lines, s)
		}
	}
	out := pictureText{Text: strings.Join(lines, "\n")}
	if codes != 0 {
		found := codes.Send(sel("results"))
		for i := uint(0); i < objc.Send[uint](found, sel("count")); i++ {
			s := strings.TrimSpace(goString(found.Send(sel("objectAtIndex:"), i).Send(sel("payloadStringValue"))))
			if s != "" && !slices.Contains(out.Codes, s) {
				out.Codes = append(out.Codes, s)
			}
		}
	}
	return out, nil
}

// nsString is s as an NSString, autoreleased.
func nsString(s string) objc.ID {
	b := append([]byte(s), 0)
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), unsafe.Pointer(&b[0]))
}

// goString is the NSString s as a Go string.
func goString(s objc.ID) string {
	if s == 0 {
		return ""
	}
	p := objc.Send[*byte](s, objc.RegisterName("UTF8String"))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
