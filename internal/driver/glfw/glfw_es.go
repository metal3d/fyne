//go:build (gles || arm || arm64) && !darwin && !wasm && !test_web_driver

package glfw

import "metal3d.org/purego/glfw"

func initWindowHints() {
	glfw.WindowHint(glfw.ClientAPI, glfw.OpenGLESAPI)
	glfw.WindowHint(glfw.ContextVersionMajor, 2)
	glfw.WindowHint(glfw.ContextVersionMinor, 0)
}
