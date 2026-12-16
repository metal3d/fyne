//go:build !wasm && (linux || freebsd || openbsd || netbsd) && ((!x11 && !wayland) || wayland)

package glfw

import (
	"fyne.io/fyne/v2/internal/build"
)

type frameTracker struct {
	state  uintptr
	window *window
}

func newPresentGate(w *window) presentGate {
	if !build.IsWayland {
		return noGate{}
	}
	state := newWaylandFrameState()
	if state == 0 {
		return noGate{}
	}
	return &frameTracker{state: state, window: w}
}

func (t *frameTracker) ready() bool { return waylandFrameReady(t.state) }

func (t *frameTracker) requestFrame() {
	if t.state == 0 || t.window == nil || t.window.viewport == nil {
		return
	}
	waylandFrameRequest(t.window.viewport.GetWaylandWindow(), t.state)
}

func (t *frameTracker) markReady() {
	waylandFrameMarkReady(t.state)
}

func (t *frameTracker) free() {
	waylandFrameFree(t.state)
	t.state = 0
}
