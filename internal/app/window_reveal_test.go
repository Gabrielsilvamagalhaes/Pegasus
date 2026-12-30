package app

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// fakeHiddenWindow counts how often it is shown. emit plays the webview.
type fakeHiddenWindow struct {
	listeners map[events.WindowEventType]func(*application.WindowEvent)
	shown     int
}

func (w *fakeHiddenWindow) OnWindowEvent(name events.WindowEventType, listener func(*application.WindowEvent)) func() {
	w.listeners[name] = listener
	return func() { delete(w.listeners, name) }
}

func (w *fakeHiddenWindow) Show() application.Window {
	w.shown++
	return nil
}

func (w *fakeHiddenWindow) emit(name events.WindowEventType) { w.listeners[name](nil) }

func TestTheWindowShowsWithItsPage(t *testing.T) {
	started, arrived := events.Linux.WindowLoadStarted, events.Linux.WindowLoadFinished
	tests := map[string]struct {
		emitted []events.WindowEventType
		wait    time.Duration
		want    int
	}{
		"not before it loads":           {nil, time.Minute, 0},
		"not while the page is awaited": {[]events.WindowEventType{started}, time.Second, 0},
		"when the page arrives":         {[]events.WindowEventType{started, arrived}, 0, 1},
		"when the page never arrives":   {[]events.WindowEventType{started}, time.Minute, 1},
		"once, also when loaded again":  {[]events.WindowEventType{started, arrived, started, arrived}, time.Minute, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				window := &fakeHiddenWindow{listeners: map[events.WindowEventType]func(*application.WindowEvent){}}
				defer revealOnceLoaded(window, longestHidden)()
				for _, event := range test.emitted {
					window.emit(event)
				}
				time.Sleep(test.wait)
				synctest.Wait()
				if window.shown != test.want {
					t.Errorf("shown %d times, want %d", window.shown, test.want)
				}
			})
		})
	}
}
