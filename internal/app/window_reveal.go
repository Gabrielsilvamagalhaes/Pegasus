package app

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// longestHidden is how long the window waits for its page. A blank window says
// more than none.
const longestHidden = 2 * time.Second

// hiddenWindow is the part of the Wails window that revealOnceLoaded drives.
type hiddenWindow interface {
	OnWindowEvent(events.WindowEventType, func(*application.WindowEvent)) func()
	Show() application.Window
}

// revealOnceLoaded shows a window that starts hidden once its page is loaded, or
// after longest. Until the webview draws, GTK paints the window in the color of the
// desktop, often white. Shown when the page only began to arrive, it stayed white for
// longer, and loading the scripts held up the opening. The returned function gives up
// the wait.
//
//	defer revealOnceLoaded(window, longestHidden)()
func revealOnceLoaded(window hiddenWindow, longest time.Duration) (stop func()) {
	var once sync.Once
	show := func() { once.Do(func() { window.Show() }) }
	timer := time.AfterFunc(longest, show)
	timer.Stop()
	// From here on and not before: Show would run a window that has not started a
	// second time.
	window.OnWindowEvent(events.Linux.WindowLoadStarted, func(*application.WindowEvent) { timer.Reset(longest) })
	window.OnWindowEvent(events.Linux.WindowLoadFinished, func(*application.WindowEvent) { show() })
	return func() { timer.Stop() }
}
