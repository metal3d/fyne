//go:build !wasm && !test_web_driver

package glfw

import (
	"os"
	"os/signal"
	"syscall"

	"metal3d.org/purego/glfw"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/async"
)

func (d *gLDriver) CreateWindow(title string) (win fyne.Window) {
	async.EnsureMain(func() {
		win = d.newWindow(title, true)
	})
	return win
}

func (*gLDriver) HasSecondaryDisplay() bool {
	monitors := glfw.GetMonitors()
	if len(monitors) == 1 {
		return false
	}

	primaryTop, primaryLeft := monitors[0].GetPos()
	for _, m := range monitors[1:] {
		top, left := m.GetPos()
		if top != primaryTop || left != primaryLeft {
			return true
		}
	}

	return false // all the monitors had same origin, thus mirroring
}

func (d *gLDriver) CurrentKeyModifiers() fyne.KeyModifier {
	return d.currentKeyModifiers
}

// this function should be invoked from a goroutine
func (d *gLDriver) catchTerm() {
	terminateSignal := make(chan os.Signal, 1)
	signal.Notify(terminateSignal, syscall.SIGINT, syscall.SIGTERM)

	<-terminateSignal
	fyne.Do(d.Quit)
}
