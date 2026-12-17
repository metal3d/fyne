//go:build !darwin && !wasm && !test_web_driver

package glfw

import "metal3d.org/purego/glfw"

type monitor = glfw.Monitor

func (*window) getSecondaryMonitor() *monitor {
	primary := glfw.GetPrimaryMonitor()
	for _, m := range glfw.GetMonitors() {
		if m.GetName() != primary.GetName() {
			return m
		}
	}

	return primary
}
