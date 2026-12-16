//go:build ((linux && !android) || freebsd || openbsd) && !cgo

package app

// KeyboardType represents the type of a keyboard. The key event helpers and
// the desktop X11 simulation live in cgo files; without cgo only the API types
// and no-op desktop stubs are needed for the package to build.
type KeyboardType int32

const (
	DefaultKeyboard KeyboardType = iota
	SingleLineKeyboard
	NumberKeyboard
)

func driverShowVirtualKeyboard(KeyboardType)                             {}
func driverHideVirtualKeyboard()                                         {}
func driverShowFileOpenPicker(func(string, func()), *FileFilter)         {}
func driverShowFileSavePicker(func(string, func()), *FileFilter, string) {}

// The desktop X11 simulation needs cgo. Keep the API present for cgo-free
// builds of the mobile driver package.
func GoBack()        {}
func Main(func(App)) {}
