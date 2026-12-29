package app

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// CloseRequested is the payload of the "window:close-requested" event: the
// window stayed open and the user has to confirm.
//
//	emit("window:close-requested", CloseRequested{ActiveSessions: 2})
type CloseRequested struct {
	ActiveSessions int `json:"activeSessions"`
	// UnsavedFiles counts the open files whose text would be lost.
	UnsavedFiles int `json:"unsavedFiles"`
}

// sessionLister says which sessions are live. *session.Registry implements it.
type sessionLister interface {
	List() []session.Entry
}

// closingWindow is the part of the Wails window the guard drives.
type closingWindow interface {
	// onClosing runs intercept before the window closes, which keep prevents.
	onClosing(intercept func(keep func()))
	close()
}

// WindowCloseGuard keeps the window open while sessions are live or files are not
// saved, until the user confirms. It is bound to the frontend.
//
//	guard := newWindowCloseGuard(registry, wails.Event.Emit)
type WindowCloseGuard struct {
	sessions sessionLister
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit func(name string, data ...any) bool

	mutex     sync.Mutex
	window    closingWindow
	confirmed bool
	unsaved   int
}

func newWindowCloseGuard(sessions sessionLister, emit func(string, ...any) bool) *WindowCloseGuard {
	return &WindowCloseGuard{sessions: sessions, emit: emit}
}

// guardWindowClose guards the windows created from now on.
func guardWindowClose(wails *application.App, sessions sessionLister) *WindowCloseGuard {
	guard := newWindowCloseGuard(sessions, wails.Event.Emit)
	wails.Window.OnCreate(func(created application.Window) {
		guard.watch(wailsClosingWindow{window: created})
	})
	return guard
}

func (g *WindowCloseGuard) watch(window closingWindow) {
	g.mutex.Lock()
	g.window = window
	g.mutex.Unlock()
	window.onClosing(g.onWindowClosing)
}

func (g *WindowCloseGuard) onWindowClosing(keep func()) {
	active, unsaved := len(g.sessions.List()), g.UnsavedFiles()
	if active+unsaved == 0 || g.isConfirmed() {
		return
	}
	keep()
	g.emit("window:close-requested", CloseRequested{ActiveSessions: active, UnsavedFiles: unsaved})
}

// NoteUnsavedFiles tells how many open files have text that is not saved. The interface
// calls it whenever that changes.
//
//	guard.NoteUnsavedFiles(2)
func (g *WindowCloseGuard) NoteUnsavedFiles(count int) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.unsaved = max(count, 0)
}

// UnsavedFiles returns what NoteUnsavedFiles was told last.
//
//	if guard.UnsavedFiles() > 0 { askFirst() }
func (g *WindowCloseGuard) UnsavedFiles() int {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.unsaved
}

// ConfirmClose closes the window the user agreed to close, ending its sessions.
//
//	guard.ConfirmClose()
func (g *WindowCloseGuard) ConfirmClose() {
	g.mutex.Lock()
	g.confirmed = true
	window := g.window
	g.mutex.Unlock()
	// Outside the lock: closing runs onWindowClosing, which takes it.
	if window != nil {
		window.close()
	}
}

func (g *WindowCloseGuard) isConfirmed() bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.confirmed
}

// wailsClosingWindow adapts a Wails window to closingWindow.
type wailsClosingWindow struct {
	window application.Window
}

func (w wailsClosingWindow) onClosing(intercept func(keep func())) {
	w.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		intercept(event.Cancel)
	})
}

func (w wailsClosingWindow) close() { w.window.Close() }
