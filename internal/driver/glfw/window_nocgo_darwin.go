//go:build darwin && !cgo

package glfw

import (
	"runtime"

	"fyne.io/fyne/v2/driver"
	intdarwin "fyne.io/fyne/v2/internal/darwin"
	"fyne.io/fyne/v2/internal/goos"
)

// assert we are implementing driver.NativeWindow
var _ driver.NativeWindow = (*window)(nil)

func (w *window) RunNative(f func(any)) {
	context := driver.MacWindowContext{}
	if v := w.view(); v != nil {
		context.NSWindow = uintptr(v.GetCocoaWindow())
	}

	f(context)
}

func (w *window) doSetFullScreen(full bool) {
	if runtime.GOOS != goos.Darwin {
		return
	}
	if v := w.view(); v != nil {
		intdarwin.WindowToggleFullScreen(v.GetCocoaWindow(), full)
	}
}

func (w *window) doSetFullScreen2(full bool) {
	if runtime.GOOS != goos.Darwin {
		return
	}
	if v := w.view(); v != nil {
		intdarwin.WindowToggleFullScreen(v.GetCocoaWindow(), full)
	}
}
