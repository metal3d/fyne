//go:build wasm || test_web_driver

package glfw

// updateScrollInertia is a no-op on the web driver.
func (w *window) updateScrollInertia() {}
