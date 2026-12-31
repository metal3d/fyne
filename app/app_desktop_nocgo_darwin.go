//go:build darwin && !cgo && !ci && !ios && !wasm && !test_web_driver && !mobile

package app

import (
	"net/url"
	"os"
	"os/exec"

	"fyne.io/fyne/v2"
)

func (*fyneApp) OpenURL(u *url.URL) error {
	cmd := exec.Command("open", u.String())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// SetSystemTrayIcon sets a custom image for the system tray icon.
func (a *fyneApp) SetSystemTrayIcon(icon fyne.Resource) {
	if desk, ok := a.Driver().(systrayDriver); ok {
		desk.SetSystemTrayIcon(icon)
	}
}

// SetSystemTrayMenu creates a system tray item and attaches the specified menu.
func (a *fyneApp) SetSystemTrayMenu(menu *fyne.Menu) {
	if desk, ok := a.Driver().(systrayDriver); ok {
		desk.SetSystemTrayMenu(menu)
	}
}

// SetSystemTrayWindow assigns a window to be shown when the system tray menu is tapped.
func (a *fyneApp) SetSystemTrayWindow(w fyne.Window) {
	if desk, ok := a.Driver().(systrayDriver); ok {
		desk.SetSystemTrayWindow(w)
	}
}

// HideSystemTray hides the system tray icon. The tray keeps its menu and
// running state; call ShowSystemTray to show the icon again.
func (a *fyneApp) HideSystemTray() {
	if desk, ok := a.Driver().(systrayDriver); ok {
		desk.HideSystemTray()
	}
}

// ShowSystemTray shows the system tray icon after HideSystemTray.
func (a *fyneApp) ShowSystemTray() {
	if desk, ok := a.Driver().(systrayDriver); ok {
		desk.ShowSystemTray()
	}
}

func themeChanged() {
	fyne.CurrentApp().Settings().(*settings).setupTheme()
}

func watchTheme(_ *settings) {
	// Live theme-change notifications are not wired up in the cgo-free build.
}

func (*fyneApp) registerRepositories() {
	// no-op
}
