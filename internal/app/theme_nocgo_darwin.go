//go:build darwin && !cgo && !ios && !wasm && !test_web_driver && !mobile

package app

import (
	"fyne.io/fyne/v2"
	intdarwin "fyne.io/fyne/v2/internal/darwin"
	"fyne.io/fyne/v2/internal/theme"
)

// DefaultVariant returns the systems default fyne.ThemeVariant.
func DefaultVariant() fyne.ThemeVariant {
	if intdarwin.UserDefaultsString("AppleInterfaceStyle") == "Dark" {
		return theme.VariantDark
	}
	return theme.VariantLight
}
