//go:build darwin && !cgo

package glfw

import (
	"fyne.io/fyne/v2"
	intdarwin "fyne.io/fyne/v2/internal/darwin"
)

func (d *gLDriver) setupReopen() {
	intdarwin.SetApplicationReopenHandler(func() {
		fyne.Do(d.showFromReopen)
	})
}

func (d *gLDriver) showFromReopen() {
	for _, fw := range d.windows {
		w, ok := fw.(*window)
		if !ok || w.isClosing() {
			continue
		}
		if !w.visible {
			w.Show()
			w.RequestFocus()
		}
		return
	}
}
