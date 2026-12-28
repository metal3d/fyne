//go:build !darwin || cgo

package glfw

func (*gLDriver) setupReopen() {}
