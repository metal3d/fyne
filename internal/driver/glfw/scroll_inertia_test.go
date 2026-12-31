//go:build !wasm && !test_web_driver

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/fyne/v2"

	"metal3d.org/purego/glfw"
)

func TestScrollInertia_TouchpadVelocityStartsInertia(t *testing.T) {
	var state scrollInertiaState
	pos := fyne.NewPos(20, 30)

	state.record(fyne.NewDelta(0, 25), glfw.ScrollSourceTouchpad, pos, 1000)
	state.record(fyne.NewDelta(0, 25), glfw.ScrollSourceTouchpad, pos, 1016)
	state.beginInertia(scrollStopVertical, time.Unix(1000, 0))

	require.True(t, state.active)
	assert.InDelta(t, 25/0.016, float64(state.inertia.DY), 1)
	assert.Equal(t, float32(0), state.inertia.DX)
	assert.Equal(t, pos, state.pos)
}

func TestScrollInertia_WheelDoesNotStartInertia(t *testing.T) {
	var state scrollInertiaState
	pos := fyne.NewPos(20, 30)

	state.record(fyne.NewDelta(0, 25), glfw.ScrollSourceWheel, pos, 1000)
	state.record(fyne.NewDelta(0, 25), glfw.ScrollSourceWheel, pos, 1016)
	state.beginInertia(scrollStopVertical, time.Unix(1000, 0))

	assert.False(t, state.active)
}

func TestScrollInertia_OnlyStoppedAxisContinues(t *testing.T) {
	var state scrollInertiaState
	pos := fyne.NewPos(20, 30)

	state.record(fyne.NewDelta(10, 25), glfw.ScrollSourceTouchpad, pos, 1000)
	state.record(fyne.NewDelta(10, 25), glfw.ScrollSourceTouchpad, pos, 1016)
	state.beginInertia(scrollStopHorizontal, time.Unix(1000, 0))

	require.True(t, state.active)
	assert.InDelta(t, 10/0.016, float64(state.inertia.DX), 1)
	assert.Equal(t, float32(0), state.inertia.DY)
}

func TestScrollInertia_SmallVelocityIsIgnored(t *testing.T) {
	var state scrollInertiaState
	pos := fyne.NewPos(20, 30)

	state.record(fyne.NewDelta(0, 1), glfw.ScrollSourceTouchpad, pos, 1000)
	state.record(fyne.NewDelta(0, 1), glfw.ScrollSourceTouchpad, pos, 1016)
	state.beginInertia(scrollStopVertical, time.Unix(1000, 0))

	assert.False(t, state.active)
}

func TestScrollInertia_StopResetsState(t *testing.T) {
	var state scrollInertiaState
	pos := fyne.NewPos(20, 30)
	state.record(fyne.NewDelta(10, 25), glfw.ScrollSourceTouchpad, pos, 1000)
	state.record(fyne.NewDelta(10, 25), glfw.ScrollSourceTouchpad, pos, 1016)
	state.beginInertia(scrollStopVertical, time.Unix(1000, 0))
	require.True(t, state.active)

	state.stop()

	assert.False(t, state.active)
	assert.True(t, state.inertia.IsZero())
	assert.True(t, state.velocity.IsZero())
	assert.Equal(t, glfw.ScrollSourceUnknown, state.lastSource)
}
