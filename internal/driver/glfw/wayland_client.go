//go:build !wasm && (linux || freebsd || openbsd || netbsd) && ((!x11 && !wayland) || wayland)

package glfw

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Minimal cgo-free Wayland client binding. Fyne only needs two operations from
// libwayland-client: probe the registry for xdg-decoration support, and ask
// wl_surface for frame callbacks. The library is loaded at run time with
// purego, like GLFW and OpenGL.

const (
	wlDisplayGetRegistry = 1
	wlSurfaceFrame       = 3
)

var wayland struct {
	once        sync.Once
	err         error
	displayConn func(name uintptr) uintptr
	displayDisc func(display uintptr)
	roundtrip   func(display uintptr) int32
	marshal     func(proxy uintptr, opcode uint32, iface uintptr, version uint32, flags uint32, extra uintptr) uintptr
	addListener func(proxy uintptr, listener uintptr, data uintptr) int32
	proxyDestr  func(proxy uintptr)
	proxyVer    func(proxy uintptr) uint32

	registryInterface uintptr
	callbackInterface uintptr

	registryListener [2]uintptr
	callbackListener [1]uintptr
}

type waylandFrameState struct {
	ready bool
	cb    uintptr
	dead  bool
}

var waylandFrames struct {
	sync.Mutex
	next   uintptr
	states map[uintptr]*waylandFrameState
}

var waylandProbes struct {
	sync.Mutex
	next  uintptr
	found map[uintptr]bool
}

func loadWayland() error {
	wayland.once.Do(func() {
		handles := []string{"libwayland-client.so.0", "libwayland-client.so"}
		var h uintptr
		var err error
		for _, name := range handles {
			h, err = purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err == nil {
				break
			}
		}
		if err != nil {
			wayland.err = err
			return
		}

		purego.RegisterLibFunc(&wayland.displayConn, h, "wl_display_connect")
		purego.RegisterLibFunc(&wayland.displayDisc, h, "wl_display_disconnect")
		purego.RegisterLibFunc(&wayland.roundtrip, h, "wl_display_roundtrip")
		purego.RegisterLibFunc(&wayland.marshal, h, "wl_proxy_marshal_flags")
		purego.RegisterLibFunc(&wayland.addListener, h, "wl_proxy_add_listener")
		purego.RegisterLibFunc(&wayland.proxyDestr, h, "wl_proxy_destroy")
		purego.RegisterLibFunc(&wayland.proxyVer, h, "wl_proxy_get_version")

		if wayland.registryInterface, err = purego.Dlsym(h, "wl_registry_interface"); err != nil {
			wayland.err = err
			return
		}
		if wayland.callbackInterface, err = purego.Dlsym(h, "wl_callback_interface"); err != nil {
			wayland.err = err
			return
		}

		globalCB := purego.NewCallback(func(data, registry uintptr, name uint32, iface *byte, version uint32) {
			if cString(iface) != "zxdg_decoration_manager_v1" {
				return
			}
			waylandProbes.Lock()
			if waylandProbes.found != nil {
				waylandProbes.found[data] = true
			}
			waylandProbes.Unlock()
		})
		removeCB := purego.NewCallback(func(data, registry uintptr, name uint32) {})
		wayland.registryListener[0] = globalCB
		wayland.registryListener[1] = removeCB

		wayland.callbackListener[0] = purego.NewCallback(func(data, cb uintptr, t uint32) {
			waylandFrames.Lock()
			if st := waylandFrames.states[data]; st != nil {
				st.ready = true
				if st.cb == cb {
					st.cb = 0
				}
			}
			waylandFrames.Unlock()
			if cb != 0 {
				wayland.proxyDestr(cb)
			}
		})
	})
	return wayland.err
}

func cString(p *byte) string {
	if p == nil {
		return ""
	}
	var buf []byte
	for i := 0; i < 4096; i++ {
		b := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if b == 0 {
			break
		}
		buf = append(buf, b)
	}
	return string(buf)
}

func newWaylandFrameState() uintptr {
	if err := loadWayland(); err != nil {
		return 0
	}
	waylandFrames.Lock()
	defer waylandFrames.Unlock()
	if waylandFrames.states == nil {
		waylandFrames.states = make(map[uintptr]*waylandFrameState)
	}
	waylandFrames.next++
	id := waylandFrames.next
	waylandFrames.states[id] = &waylandFrameState{ready: true}
	return id
}

func waylandFrameReady(id uintptr) bool {
	if id == 0 {
		return true
	}
	waylandFrames.Lock()
	defer waylandFrames.Unlock()
	st := waylandFrames.states[id]
	return st == nil || st.ready
}

func waylandFrameRequest(surface unsafe.Pointer, id uintptr) {
	if id == 0 || surface == nil || loadWayland() != nil {
		return
	}

	waylandFrames.Lock()
	st := waylandFrames.states[id]
	if st == nil || st.dead {
		waylandFrames.Unlock()
		return
	}
	old := st.cb
	st.cb = 0
	st.ready = false
	waylandFrames.Unlock()
	if old != 0 {
		wayland.proxyDestr(old)
	}

	surf := uintptr(surface)
	cb := wayland.marshal(surf, wlSurfaceFrame, wayland.callbackInterface, wayland.proxyVer(surf), 0, 0)
	if cb == 0 {
		return
	}
	wayland.addListener(cb, uintptr(unsafe.Pointer(&wayland.callbackListener[0])), id)

	waylandFrames.Lock()
	if st := waylandFrames.states[id]; st != nil && !st.dead {
		st.cb = cb
		waylandFrames.Unlock()
		return
	}
	waylandFrames.Unlock()
	wayland.proxyDestr(cb)
}

func waylandFrameMarkReady(id uintptr) {
	if id == 0 {
		return
	}
	waylandFrames.Lock()
	if st := waylandFrames.states[id]; st != nil {
		st.ready = true
	}
	waylandFrames.Unlock()
}

func waylandFrameFree(id uintptr) {
	if id == 0 {
		return
	}
	waylandFrames.Lock()
	st := waylandFrames.states[id]
	var cb uintptr
	if st != nil {
		cb = st.cb
		st.cb = 0
		st.dead = true
		delete(waylandFrames.states, id)
	}
	waylandFrames.Unlock()
	if cb != 0 {
		wayland.proxyDestr(cb)
	}
}

// waylandHasSSD reports whether the running Wayland compositor advertises
// xdg-decoration support: 1 when present, 0 when absent, -1 when no Wayland
// display could be reached.
func waylandHasSSD() int {
	if err := loadWayland(); err != nil {
		return -1
	}
	display := wayland.displayConn(0)
	if display == 0 {
		return -1
	}
	defer wayland.displayDisc(display)

	registry := wayland.marshal(display, wlDisplayGetRegistry, wayland.registryInterface, wayland.proxyVer(display), 0, 0)
	if registry == 0 {
		return -1
	}

	waylandProbes.Lock()
	if waylandProbes.found == nil {
		waylandProbes.found = make(map[uintptr]bool)
	}
	waylandProbes.next++
	id := waylandProbes.next
	waylandProbes.found[id] = false
	waylandProbes.Unlock()

	if wayland.addListener(registry, uintptr(unsafe.Pointer(&wayland.registryListener[0])), id) != 0 {
		wayland.proxyDestr(registry)
		waylandProbes.Lock()
		delete(waylandProbes.found, id)
		waylandProbes.Unlock()
		return -1
	}
	wayland.roundtrip(display)

	waylandProbes.Lock()
	found := waylandProbes.found[id]
	delete(waylandProbes.found, id)
	waylandProbes.Unlock()

	wayland.proxyDestr(registry)
	if found {
		return 1
	}
	return 0
}
