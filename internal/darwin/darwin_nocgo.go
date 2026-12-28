//go:build darwin && !cgo

// Package darwin holds small purego/Objective-C helpers used by the
// cgo-free macOS build of Fyne.
package darwin

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	loadOnce sync.Once

	reopenHandler func()

	selSharedApplication    = objc.RegisterName("sharedApplication")
	selDelegate             = objc.RegisterName("delegate")
	selHandleReopen         = objc.RegisterName("applicationShouldHandleReopen:hasVisibleWindows:")
	selUTF8String           = objc.RegisterName("UTF8String")
	selStandardUserDefaults = objc.RegisterName("standardUserDefaults")
	selStringForKey         = objc.RegisterName("stringForKey:")
	selBoolForKey           = objc.RegisterName("boolForKey:")
	selMainBundle           = objc.RegisterName("mainBundle")
	selBundleIdentifier     = objc.RegisterName("bundleIdentifier")
	selStringWithUTF8       = objc.RegisterName("stringWithUTF8String:")
	selPreferredStyle       = objc.RegisterName("preferredScrollerStyle")
	selDoubleClickInterval  = objc.RegisterName("doubleClickInterval")
	selStyleMask            = objc.RegisterName("styleMask")
	selToggleFullScreen     = objc.RegisterName("toggleFullScreen:")
	selOpenURL              = objc.RegisterName("openURL:")
)

func loadFrameworks() {
	loadOnce.Do(func() {
		for _, path := range []string{
			"/System/Library/Frameworks/Foundation.framework/Foundation",
			"/System/Library/Frameworks/AppKit.framework/AppKit",
		} {
			_, _ = purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW)
		}
	})
}

func class(name string) objc.ID {
	loadFrameworks()
	return objc.ID(objc.GetClass(name))
}

// NSString creates an autoreleased Objective-C NSString from a Go string.
func NSString(s string) objc.ID {
	return class("NSString").Send(selStringWithUTF8, s)
}

// GoString returns the contents of an Objective-C NSString.
func GoString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	return objc.Send[string](id, selUTF8String)
}

// IsBundled reports whether the executable runs from an .app bundle.
func IsBundled() bool {
	bundle := class("NSBundle").Send(selMainBundle)
	if bundle == 0 {
		return false
	}
	id := bundle.Send(selBundleIdentifier)
	return id != 0 && GoString(id) != ""
}

// UserDefaultsString returns a string value from NSUserDefaults.
func UserDefaultsString(key string) string {
	defaults := class("NSUserDefaults").Send(selStandardUserDefaults)
	if defaults == 0 {
		return ""
	}
	return GoString(defaults.Send(selStringForKey, NSString(key)))
}

// UserDefaultsBool returns a boolean value from NSUserDefaults.
func UserDefaultsBool(key string) bool {
	defaults := class("NSUserDefaults").Send(selStandardUserDefaults)
	if defaults == 0 {
		return false
	}
	return objc.Send[uintptr](defaults, selBoolForKey, NSString(key))&0xff != 0
}

// ScrollerPreferredStyle returns NSScroller's preferred scroller style
// (0 = legacy, 1 = overlay).
func ScrollerPreferredStyle() int64 {
	return int64(objc.Send[uintptr](class("NSScroller"), selPreferredStyle))
}

// DoubleClickInterval returns NSEvent's double click interval in seconds.
func DoubleClickInterval() float64 {
	return objc.Send[float64](class("NSEvent"), selDoubleClickInterval)
}

// SetApplicationReopenHandler installs a handler for the macOS reopen event,
// sent when the user clicks the Dock icon while the application is running.
func SetApplicationReopenHandler(handler func()) {
	app := class("NSApplication").Send(selSharedApplication)
	delegate := app.Send(selDelegate)
	if delegate == 0 {
		return
	}

	reopenHandler = handler
	types := "c28@0:8@16c24"
	if runtime.GOARCH == "arm64" {
		types = "B28@0:8@16B24"
	}
	delegate.Class().AddMethod(selHandleReopen, objc.NewIMP(func(objc.ID, objc.SEL, objc.ID, bool) bool {
		if reopenHandler != nil {
			reopenHandler()
		}
		return true
	}), types)
}

// WindowToggleFullScreen toggles the NSWindow's fullscreen state.
func WindowToggleFullScreen(win unsafe.Pointer, full bool) {
	if win == nil {
		return
	}
	id := objc.ID(uintptr(win))
	const nsWindowStyleMaskFullScreen = 1 << 14
	style := objc.Send[uintptr](id, selStyleMask)
	if style&nsWindowStyleMaskFullScreen != 0 == full {
		return
	}
	id.Send(selToggleFullScreen, objc.ID(0))
}
