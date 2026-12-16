//go:build ((x11 && wayland) || (!x11 && !wayland)) && linux && !wasm && !test_web_driver

package glfw

import "os"

// forcePlatform reports which GLFW platform should be forced before glfw.Init()
// is called, or platformAuto to leave the choice to GLFW's own detection.
//
// A FYNE_PLATFORM value of "x11" or "wayland" overrides both the auto-detection and our CSD
// workaround; any other value is ignored.
func forcePlatform() string {
	switch os.Getenv("FYNE_PLATFORM") {
	case platformX11:
		return platformX11
	case platformWayland:
		return platformWayland
	}

	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return platformAuto // not a Wayland session, leave the choice to GLFW
	}
	if os.Getenv("DISPLAY") == "" {
		return platformAuto // no XWayland available to fall back to, stay on Wayland
	}

	// Zero means the detected compositor forces client-side decorations (libdecor).
	if waylandHasSSD() == 0 {
		return platformX11
	}
	return platformAuto
}
