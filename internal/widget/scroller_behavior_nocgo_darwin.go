//go:build darwin && !cgo && !ci && !ios && !iossimulator

package widget

import (
	"fyne.io/fyne/v2"
	intdarwin "fyne.io/fyne/v2/internal/darwin"
)

func isScrollerPageOnTap() bool {
	return !intdarwin.UserDefaultsBool("AppleScrollerPagingBehavior")
}

// scrollBarAlwaysVisible returns true when the macOS "Show scroll bars" preference
// is set to "Always" (NSScrollerStyleLegacy = 0).
func scrollBarAlwaysVisible() bool {
	return intdarwin.ScrollerPreferredStyle() == 0
}

var (
	isWatchingMacScrollerStyle bool
	scrollerStyleSubscribers   = map[uint64]func(){}
	scrollerStyleNextID        uint64
)

func subscribeScrollerStyle(fn func()) uint64 {
	isWatchingMacScrollerStyle = true
	id := scrollerStyleNextID
	scrollerStyleNextID++
	scrollerStyleSubscribers[id] = fn
	return id
}

func unsubscribeScrollerStyle(id uint64) {
	delete(scrollerStyleSubscribers, id)
}

func scrollerStyleChanged() {
	fyne.Do(func() {
		for _, fn := range scrollerStyleSubscribers {
			fn()
		}
	})
}
