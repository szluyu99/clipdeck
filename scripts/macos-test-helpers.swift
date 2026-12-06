// The bits of the macOS session a shell test cannot do itself: the input
// source, so that keystrokes are the Latin ones a test means — typing with an
// input method composing instead is another thing entirely — and the pointer,
// which resting on a row of the panel chooses it, and so chooses what a key
// goes on to copy.
//
//	ui input                    # prints the current input source
//	ui input com.apple.keylayout.ABC   # selects one
//	ui pointer                  # prints where the pointer is, "x y"
//	ui pointer 10 20            # moves it there, as no hand would: the app hears no move
//	ui hover 10 20              # moves it there as a mouse does
//	ui caret                    # prints the caret of the app in front, "x y h"
import AppKit
import ApplicationServices
import Carbon
import CoreGraphics
import Foundation

let args = CommandLine.arguments
let command = args.count > 1 ? args[1] : ""

func currentInput() -> String {
    let source = TISCopyCurrentKeyboardInputSource().takeRetainedValue()
    guard let ptr = TISGetInputSourceProperty(source, kTISPropertyInputSourceID) else { return "" }
    return Unmanaged<CFString>.fromOpaque(ptr).takeUnretainedValue() as String
}

switch command {
case "input":
    if args.count < 3 {
        print(currentInput())
        exit(0)
    }
    let filter = [kTISPropertyInputSourceID as String: args[2]] as CFDictionary
    guard let list = TISCreateInputSourceList(filter, false)?.takeRetainedValue() as? [TISInputSource],
          let source = list.first else {
        FileHandle.standardError.write("no input source \(args[2])\n".data(using: .utf8)!)
        exit(1)
    }
    exit(TISSelectInputSource(source) == noErr ? 0 : 1)

case "pointer":
    if args.count < 4 {
        let p = CGEvent(source: nil)?.location ?? .zero
        print("\(Int(p.x)) \(Int(p.y))")
        exit(0)
    }
    guard let x = Double(args[2]), let y = Double(args[3]) else {
        FileHandle.standardError.write("pointer takes x y\n".data(using: .utf8)!)
        exit(1)
    }
    CGWarpMouseCursorPosition(CGPoint(x: x, y: y))
    exit(0)

case "hover":
    // A move the window server reports to the app under the pointer, as a
    // hand on the mouse makes: warping the pointer moves it without one.
    guard args.count >= 4, let x = Double(args[2]), let y = Double(args[3]) else {
        FileHandle.standardError.write("hover takes x y\n".data(using: .utf8)!)
        exit(1)
    }
    let from = CGEvent(source: nil)?.location ?? CGPoint(x: x, y: y)
    for i in 1...8 {
        let t = Double(i) / 8
        let p = CGPoint(x: from.x + (x - from.x) * t, y: from.y + (y - from.y) * t)
        CGEvent(mouseEventSource: nil, mouseType: .mouseMoved, mouseCursorPosition: p, mouseButton: .left)?.post(tap: .cghidEventTap)
        usleep(15000)
    }
    exit(0)

case "caret":
    // The caret's place as ClipDeck asks for it: the app in front's focused
    // text, the bounds of its selection, of nothing at a caret.
    guard let front = NSWorkspace.shared.frontmostApplication else { exit(1) }
    let app = AXUIElementCreateApplication(front.processIdentifier)
    var el: CFTypeRef?
    var sel: CFTypeRef?
    var bounds: CFTypeRef?
    var range = CFRange()
    var rect = CGRect.zero
    guard AXUIElementCopyAttributeValue(app, kAXFocusedUIElementAttribute as CFString, &el) == .success,
          AXUIElementCopyAttributeValue(el as! AXUIElement, kAXSelectedTextRangeAttribute as CFString, &sel) == .success,
          AXValueGetValue(sel as! AXValue, .cfRange, &range),
          AXUIElementCopyParameterizedAttributeValue(el as! AXUIElement, kAXBoundsForRangeParameterizedAttribute as CFString, sel!, &bounds) == .success,
          AXValueGetValue(bounds as! AXValue, .cgRect, &rect), rect.height > 0 else {
        exit(1)
    }
    print("\(Int(rect.origin.x)) \(Int(rect.origin.y)) \(Int(rect.height))")
    exit(0)

default:
    FileHandle.standardError.write("ui input [id] | ui pointer [x y] | ui hover x y | ui caret\n".data(using: .utf8)!)
    exit(2)
}
