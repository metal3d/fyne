//go:build !wasm && !test_web_driver && darwin && !cgo

package glfw

import (
	"runtime"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/async"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
)

const (
	nsVariableStatusItemLength = -1.0
	nsEventMaskLeftMouseDown   = 1 << 1
	nsEventMaskRightMouseDown  = 1 << 3
	nsEventTypeLeftMouseDown   = 1
	nsEventTypeRightMouseDown  = 3
	nsControlStateValueOn      = 1
)

type nsSize struct {
	Width, Height float64
}

var (
	selAlloc                            = objc.RegisterName("alloc")
	selInit                             = objc.RegisterName("init")
	selStringWithUTF8String             = objc.RegisterName("stringWithUTF8String:")
	selSystemStatusBar                  = objc.RegisterName("systemStatusBar")
	selStatusItemWithLength             = objc.RegisterName("statusItemWithLength:")
	selButton                           = objc.RegisterName("button")
	selSetImage                         = objc.RegisterName("setImage:")
	selSetVisible                       = objc.RegisterName("setVisible:")
	selSetAction                        = objc.RegisterName("setAction:")
	selSetSize                          = objc.RegisterName("setSize:")
	selSetTemplate                      = objc.RegisterName("setTemplate:")
	selDataWithBytesLength              = objc.RegisterName("dataWithBytes:length:")
	selInitWithData                     = objc.RegisterName("initWithData:")
	selAddLocalMonitorForEventsMatching = objc.RegisterName("addLocalMonitorForEventsMatchingMask:handler:")
	selWindow                           = objc.RegisterName("window")
	selType                             = objc.RegisterName("type")
	selSetMenu                          = objc.RegisterName("setMenu:")
	selPerformClick                     = objc.RegisterName("performClick:")
	selAddItem                          = objc.RegisterName("addItem:")
	selSeparatorItem                    = objc.RegisterName("separatorItem")
	selInitWithTitle                    = objc.RegisterName("initWithTitle:")
	selInitWithTitleActionKeyEquivalent = objc.RegisterName("initWithTitle:action:keyEquivalent:")
	selSetAutoenablesItems              = objc.RegisterName("setAutoenablesItems:")
	selSetDelegate                      = objc.RegisterName("setDelegate:")
	selSetTag                           = objc.RegisterName("setTag:")
	selTag                              = objc.RegisterName("tag")
	selSetTarget                        = objc.RegisterName("setTarget:")
	selSetEnabled                       = objc.RegisterName("setEnabled:")
	selSetState                         = objc.RegisterName("setState:")
	selSetSubmenu                       = objc.RegisterName("setSubmenu:")
	selMenuAction                       = objc.RegisterName("menuAction:")
	selButtonClicked                    = objc.RegisterName("buttonClicked:")
	selMenuDidClose                     = objc.RegisterName("menuDidClose:")
	selDetachMenu                       = objc.RegisterName("detachMenu")
	selPerformSelectorOnMainThread      = objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:")
	selKeyEquivalent                    = objc.RegisterName("setKeyEquivalent:")
	selKeyEquivalentModifierMask        = objc.RegisterName("setKeyEquivalentModifierMask:")
)

type trayState struct {
	item         objc.ID
	menu         objc.ID
	target       objc.ID
	monitorBlock objc.Block

	iconBytes    []byte
	iconTemplate bool
	iconSet      bool

	onTap   func()
	actions map[int64]func()
	nextTag int64
}

var tray trayState

var (
	trayTargetOnce sync.Once
	trayTargetID   objc.ID
)

func trayClass(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func trayNSString(s string) objc.ID {
	return trayClass("NSString").Send(selStringWithUTF8String, s)
}

func ensureTrayTarget() objc.ID {
	trayTargetOnce.Do(func() {
		cls, err := objc.RegisterClass("FyneTrayTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: selMenuAction, Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
				tag := objc.Send[int64](sender, selTag)
				if action := tray.actions[tag]; action != nil {
					fyne.Do(action)
				}
			}},
			{Cmd: selButtonClicked, Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
				tray.buttonClicked()
			}},
			{Cmd: selMenuDidClose, Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				self.Send(selPerformSelectorOnMainThread, selDetachMenu, objc.ID(0), false)
			}},
			{Cmd: selDetachMenu, Fn: func(_ objc.ID, _ objc.SEL) {
				if tray.item != 0 {
					tray.item.Send(selSetMenu, objc.ID(0))
				}
			}},
		})
		if err != nil {
			fyne.LogError("create tray target", err)
			return
		}
		trayTargetID = objc.ID(cls).Send(selAlloc).Send(selInit)
	})
	return trayTargetID
}

func newTrayImage(data []byte) objc.ID {
	if len(data) == 0 {
		return 0
	}
	nsData := trayClass("NSData").Send(selDataWithBytesLength, &data[0], uintptr(len(data)))
	img := trayClass("NSImage").Send(selAlloc).Send(selInitWithData, nsData)
	runtime.KeepAlive(data)
	if img == 0 {
		return 0
	}
	img.Send(selSetSize, nsSize{Width: 16, Height: 16})
	return img
}

func (t *trayState) setIconResource(resource fyne.Resource) {
	if resource == nil {
		return
	}
	t.iconBytes = resource.Content()
	_, t.iconTemplate = resource.(*theme.ThemedResource)
	t.iconSet = true
	t.applyIcon()
}

func (t *trayState) applyIcon() {
	if t.item == 0 || !t.iconSet {
		return
	}
	img := newTrayImage(t.iconBytes)
	if img == 0 {
		return
	}
	img.Send(selSetTemplate, t.iconTemplate)
	t.item.Send(selButton).Send(selSetImage, img)
}

func (t *trayState) buttonClicked() {
	if t.onTap != nil {
		fyne.Do(t.onTap)
	} else {
		t.showMenu()
	}
}

func (t *trayState) showMenu() {
	if t.item == 0 || t.menu == 0 {
		return
	}
	t.item.Send(selSetMenu, t.menu)
	t.item.Send(selButton).Send(selPerformClick, objc.ID(0))
}

func (t *trayState) installMonitor() {
	if t.item == 0 || t.monitorBlock != 0 {
		return
	}
	t.monitorBlock = objc.NewBlock(func(_ objc.Block, event objc.ID) objc.ID {
		if t.item == 0 || event == 0 {
			return event
		}
		win := event.Send(selWindow)
		if win == 0 || win != t.item.Send(selButton).Send(selWindow) {
			return event
		}
		switch objc.Send[uintptr](event, selType) {
		case nsEventTypeLeftMouseDown:
			t.buttonClicked()
			return 0
		case nsEventTypeRightMouseDown:
			t.showMenu()
			return 0
		}
		return event
	})
	trayClass("NSEvent").Send(selAddLocalMonitorForEventsMatching,
		uintptr(nsEventMaskLeftMouseDown|nsEventMaskRightMouseDown), objc.ID(t.monitorBlock))
}

func ensureTray() bool {
	if tray.item != 0 {
		return true
	}
	target := ensureTrayTarget()
	if target == 0 {
		return false
	}
	bar := trayClass("NSStatusBar").Send(selSystemStatusBar)
	if bar == 0 {
		return false
	}
	item := bar.Send(selStatusItemWithLength, float64(nsVariableStatusItemLength))
	if item == 0 {
		return false
	}
	tray.item = item
	tray.target = target
	button := item.Send(selButton)
	button.Send(selSetTarget, target)
	button.Send(selSetAction, selButtonClicked)
	if !tray.iconSet {
		if icon := fyne.CurrentApp().Icon(); icon != nil {
			tray.setIconResource(icon)
		} else {
			tray.setIconResource(theme.BrokenImageIcon())
		}
	}
	tray.applyIcon()
	tray.installMonitor()
	return true
}

func (d *gLDriver) SetSystemTrayMenu(m *fyne.Menu) {
	async.EnsureMain(func() {
		d.systrayMenu = m
		if m == nil {
			return
		}
		if !ensureTray() {
			return
		}
		addMissingTrayQuit(m, d)
		tray.actions = make(map[int64]func())
		tray.menu = buildTrayMenu(m)
		tray.menu.Send(selSetDelegate, tray.target)
		tray.item.Send(selSetVisible, true)
	})
}

func buildTrayMenu(m *fyne.Menu) objc.ID {
	menu := trayClass("NSMenu").Send(selAlloc).Send(selInitWithTitle, trayNSString(m.Label))
	menu.Send(selSetAutoenablesItems, false)
	for _, item := range m.Items {
		if item == nil {
			continue
		}
		if item.IsSeparator {
			menu.Send(selAddItem, trayClass("NSMenuItem").Send(selSeparatorItem))
			continue
		}
		var action uintptr
		if item.Action != nil && item.ChildMenu == nil {
			action = uintptr(selMenuAction)
		}
		mi := trayClass("NSMenuItem").Send(selAlloc).Send(
			selInitWithTitleActionKeyEquivalent, trayNSString(item.Label), action, trayNSString(""))
		if item.ChildMenu != nil {
			mi.Send(selSetSubmenu, buildTrayMenu(item.ChildMenu))
		} else if item.Action != nil {
			tray.nextTag++
			tray.actions[tray.nextTag] = item.Action
			mi.Send(selSetTag, tray.nextTag)
			mi.Send(selSetTarget, tray.target)
		}
		mi.Send(selSetEnabled, !item.Disabled)
		if item.Checked {
			mi.Send(selSetState, int64(nsControlStateValueOn))
		}
		if item.Icon != nil {
			if img := newTrayImage(item.Icon.Content()); img != 0 {
				if _, ok := item.Icon.(*theme.ThemedResource); ok {
					img.Send(selSetTemplate, true)
				}
				mi.Send(selSetImage, img)
			}
		}
		if shortcut, ok := item.Shortcut.(fyne.KeyboardShortcut); ok {
			if key := trayKeyEquivalent(shortcut); key != "" {
				mi.Send(selKeyEquivalent, trayNSString(key))
				mi.Send(selKeyEquivalentModifierMask, uintptr(trayModifiers(shortcut.Mod())))
			}
		}
		menu.Send(selAddItem, mi)
	}
	return menu
}

func (d *gLDriver) SetSystemTrayIcon(resource fyne.Resource) {
	async.EnsureMain(func() {
		if resource == nil {
			return
		}
		tray.setIconResource(resource)
	})
}

func (d *gLDriver) SetSystemTrayWindow(w fyne.Window) {
	async.EnsureMain(func() {
		if !ensureTray() {
			return
		}
		if w == nil {
			return
		}
		w.SetCloseIntercept(w.Hide)
		glw, ok := w.(*window)
		if !ok {
			return
		}
		if glw.decorate {
			tray.onTap = glw.Show
		} else {
			tray.onTap = glw.toggleVisible
		}
	})
}

func (d *gLDriver) SystemTrayMenu() *fyne.Menu {
	return d.systrayMenu
}

func (*gLDriver) startTray() {
	// The cgo-free macOS tray is created on demand by SetSystemTrayMenu.
}

func (*gLDriver) HideSystemTray() {
	async.EnsureMain(func() {
		if tray.item != 0 {
			tray.item.Send(selSetVisible, false)
		}
	})
}

func (*gLDriver) ShowSystemTray() {
	async.EnsureMain(func() {
		if tray.item != 0 {
			tray.item.Send(selSetVisible, true)
		}
	})
}

func addMissingTrayQuit(menu *fyne.Menu, d *gLDriver) {
	localQuit := lang.L("Quit")
	var lastItem *fyne.MenuItem
	if len(menu.Items) > 0 {
		lastItem = menu.Items[len(menu.Items)-1]
		if lastItem.Label == localQuit {
			lastItem.IsQuit = true
		}
	}
	if lastItem == nil || !lastItem.IsQuit {
		quitItem := fyne.NewMenuItem(localQuit, nil)
		quitItem.IsQuit = true
		menu.Items = append(menu.Items, fyne.NewMenuItemSeparator(), quitItem)
	}
	for _, item := range menu.Items {
		if item.IsQuit && item.Action == nil {
			item.Action = d.Quit
		}
	}
}

func trayModifiers(mod fyne.KeyModifier) uint64 {
	var flags uint64
	if mod&fyne.KeyModifierShift != 0 {
		flags |= 1 << 17 // NSEventModifierFlagShift
	}
	if mod&fyne.KeyModifierControl != 0 {
		flags |= 1 << 18 // NSEventModifierFlagControl
	}
	if mod&fyne.KeyModifierAlt != 0 {
		flags |= 1 << 19 // NSEventModifierFlagOption
	}
	if mod&fyne.KeyModifierSuper != 0 {
		flags |= 1 << 20 // NSEventModifierFlagCommand
	}
	return flags
}

func trayKeyEquivalent(shortcut fyne.KeyboardShortcut) string {
	switch shortcut.Key() {
	case fyne.KeyReturn:
		return "\r"
	case fyne.KeyEnter:
		return "\x03"
	case fyne.KeyEscape:
		return "\x1b"
	case fyne.KeyBackspace:
		return "\x08"
	case fyne.KeyDelete:
		return "\x7f"
	case fyne.KeyTab:
		return "\t"
	case fyne.KeySpace:
		return " "
	case fyne.KeyLeft:
		return "\uf702"
	case fyne.KeyRight:
		return "\uf703"
	case fyne.KeyUp:
		return "\uf700"
	case fyne.KeyDown:
		return "\uf701"
	case fyne.KeyHome:
		return "\uf729"
	case fyne.KeyEnd:
		return "\uf72b"
	case fyne.KeyPageUp:
		return "\uf72c"
	case fyne.KeyPageDown:
		return "\uf72d"
	case fyne.KeyF1:
		return "\uf704"
	case fyne.KeyF2:
		return "\uf705"
	case fyne.KeyF3:
		return "\uf706"
	case fyne.KeyF4:
		return "\uf707"
	case fyne.KeyF5:
		return "\uf708"
	case fyne.KeyF6:
		return "\uf709"
	case fyne.KeyF7:
		return "\uf70a"
	case fyne.KeyF8:
		return "\uf70b"
	case fyne.KeyF9:
		return "\uf70c"
	case fyne.KeyF10:
		return "\uf70d"
	case fyne.KeyF11:
		return "\uf70e"
	case fyne.KeyF12:
		return "\uf70f"
	}
	key := strings.ToLower(string(shortcut.Key()))
	if len([]rune(key)) != 1 {
		return ""
	}
	return key
}
