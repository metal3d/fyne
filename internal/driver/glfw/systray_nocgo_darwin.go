//go:build !wasm && !test_web_driver && darwin && !cgo

package glfw

import "fyne.io/fyne/v2"

// System tray support is not implemented in the cgo-free macOS build yet.
func (d *gLDriver) SetSystemTrayMenu(m *fyne.Menu) {
	d.systrayMenu = m
}

func (*gLDriver) SetSystemTrayIcon(fyne.Resource) {
}

func (*gLDriver) SetSystemTrayWindow(fyne.Window) {
}

func (d *gLDriver) SystemTrayMenu() *fyne.Menu {
	return d.systrayMenu
}
