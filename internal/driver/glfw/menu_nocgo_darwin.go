//go:build darwin && !cgo && !no_native_menus

package glfw

import "fyne.io/fyne/v2"

func setupNativeMenu(_ *window, _ *fyne.MainMenu) {
	// Native menu bar is not implemented in the cgo-free macOS build yet.
}
