//go:build darwin && !cgo

package glfw

import (
	"time"

	intdarwin "fyne.io/fyne/v2/internal/darwin"
)

func setDisableScreenBlank(disable bool) {
	// Screen blanking is not disabled in the cgo-free build yet.
}

func (*gLDriver) DoubleTapDelay() time.Duration {
	return time.Duration(intdarwin.DoubleClickInterval() * float64(time.Second))
}
