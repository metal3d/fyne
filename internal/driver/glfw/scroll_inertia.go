//go:build !wasm && !test_web_driver

package glfw

import (
	"math"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver"
	"fyne.io/fyne/v2/internal/driver/common"
	"fyne.io/fyne/v2/internal/goos"

	"metal3d.org/purego/glfw"
)

const (
	scrollInertiaDecay       = 0.97
	scrollInertiaEndVelocity = 125 // 2 pixels per 16ms frame, as on mobile
	scrollInertiaInterval    = 16 * time.Millisecond
	scrollInertiaMaxStep     = 50 * time.Millisecond
)

type scrollInertiaState struct {
	pos       fyne.Position
	inertia   fyne.Delta
	inertiaAt time.Time
	active    bool

	velocity   fyne.Delta
	lastTimeX  uint32
	lastTimeY  uint32
	hasTimeX   bool
	hasTimeY   bool
	lastSource glfw.ScrollSource
}

func (s *scrollInertiaState) cancel() {
	s.inertia = fyne.Delta{}
	s.inertiaAt = time.Time{}
	s.active = false
}

func (s *scrollInertiaState) stop() {
	s.cancel()
	s.pos = fyne.Position{}
	s.velocity = fyne.Delta{}
	s.lastTimeX, s.lastTimeY = 0, 0
	s.hasTimeX, s.hasTimeY = false, false
	s.lastSource = glfw.ScrollSourceUnknown
}

func (s *scrollInertiaState) record(delta fyne.Delta, source glfw.ScrollSource, pos fyne.Position, at uint32) {
	s.cancel()
	s.lastSource = source
	if source != glfw.ScrollSourceTouchpad {
		s.velocity = fyne.Delta{}
		s.lastTimeX, s.lastTimeY = 0, 0
		s.hasTimeX, s.hasTimeY = false, false
		return
	}
	s.pos = pos
	updateScrollVelocity(&s.velocity.DX, &s.lastTimeX, &s.hasTimeX, delta.DX, at)
	updateScrollVelocity(&s.velocity.DY, &s.lastTimeY, &s.hasTimeY, delta.DY, at)
}

func updateScrollVelocity(velocity *float32, lastTime *uint32, hasTime *bool, delta float32, at uint32) {
	if delta == 0 {
		return
	}
	if *hasTime {
		dt := at - *lastTime
		switch {
		case dt > 0 && dt <= 150:
			instant := delta / (float32(dt) / 1000)
			if *velocity == 0 {
				*velocity = instant
			} else {
				*velocity = 0.65*instant + 0.35**velocity
			}
		case dt > 150:
			*velocity = 0
		}
	}
	*lastTime = at
	*hasTime = true
}

func (s *scrollInertiaState) beginInertia(mask scrollStopMask, at time.Time) {
	if s.lastSource != glfw.ScrollSourceTouchpad || mask == 0 {
		return
	}
	delta := fyne.Delta{}
	if mask&scrollStopHorizontal != 0 {
		delta.DX = s.velocity.DX
		s.velocity.DX = 0
		s.hasTimeX = false
	}
	if mask&scrollStopVertical != 0 {
		delta.DY = s.velocity.DY
		s.velocity.DY = 0
		s.hasTimeY = false
	}
	if s.active {
		if mask&scrollStopHorizontal == 0 {
			delta.DX = s.inertia.DX
		}
		if mask&scrollStopVertical == 0 {
			delta.DY = s.inertia.DY
		}
	}
	if math.Abs(float64(delta.DX)) < scrollInertiaEndVelocity {
		delta.DX = 0
	}
	if math.Abs(float64(delta.DY)) < scrollInertiaEndVelocity {
		delta.DY = 0
	}
	if delta.IsZero() {
		return
	}
	s.inertia = delta
	s.inertiaAt = at
	s.active = true
}

func scrollDeltaFor(xoff, yoff float64) fyne.Delta {
	if math.Abs(xoff) >= common.ScrollAccelerateCutoff {
		xoff *= common.ScrollAccelerateRate
	}
	if math.Abs(yoff) >= common.ScrollAccelerateCutoff {
		yoff *= common.ScrollAccelerateRate
	}
	return fyne.NewDelta(float32(xoff)*common.ScrollSpeed, float32(yoff)*common.ScrollSpeed)
}

func (w *window) sendScrollDelta(pos fyne.Position, delta fyne.Delta) {
	driver.SendScroll(pos, delta, func(test func(fyne.CanvasObject) bool) (fyne.CanvasObject, fyne.Position) {
		co, objPos, _ := w.findObjectAtPositionMatching(w.canvas, pos, test)
		return co, objPos
	})
}

func (w *window) processDesktopScroll(xoff, yoff float64) {
	w.scroll.stop()
	w.scroll.pos = w.mousePos
	w.sendScrollDelta(w.mousePos, scrollDeltaFor(xoff, yoff))
}

func (w *window) handleWaylandScroll(viewport *glfw.Window, xoff, yoff float64, source glfw.ScrollSource, at uint32) {
	if runtime.GOOS != goos.Darwin && xoff == 0 &&
		(viewport.GetKey(glfw.KeyLeftShift) == glfw.Press ||
			viewport.GetKey(glfw.KeyRightShift) == glfw.Press) {
		xoff, yoff = yoff, xoff
	}
	delta := scrollDeltaFor(xoff, yoff)
	w.scroll.record(delta, source, w.mousePos, at)
	w.sendScrollDelta(w.mousePos, delta)
}

func (w *window) handleWaylandScrollStop(_ *glfw.Window, horizontal, vertical bool) {
	var mask scrollStopMask
	if horizontal {
		mask |= scrollStopHorizontal
	}
	if vertical {
		mask |= scrollStopVertical
	}
	w.scroll.beginInertia(mask, time.Now())
}

func (w *window) updateScrollInertia() {
	if !w.scroll.active {
		return
	}
	now := time.Now()
	dt := now.Sub(w.scroll.inertiaAt).Seconds()
	if dt <= 0 {
		return
	}
	if maxStep := scrollInertiaMaxStep.Seconds(); dt > maxStep {
		dt = maxStep
	}
	w.scroll.inertiaAt = now

	if math.Abs(float64(w.scroll.inertia.DX)) < scrollInertiaEndVelocity &&
		math.Abs(float64(w.scroll.inertia.DY)) < scrollInertiaEndVelocity {
		w.scroll.cancel()
		return
	}

	delta := fyne.NewDelta(w.scroll.inertia.DX*float32(dt), w.scroll.inertia.DY*float32(dt))
	decay := float32(math.Pow(scrollInertiaDecay, dt/scrollInertiaInterval.Seconds()))
	w.scroll.inertia.DX *= decay
	w.scroll.inertia.DY *= decay
	w.sendScrollDelta(w.scroll.pos, delta)
}
