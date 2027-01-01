package app

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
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
	// UnappliedChanges counts the changes of database rows that would be lost.
	UnappliedChanges int `json:"unappliedChanges"`
	// WorkingAgents are the agents of the chat that would be cut off.
	WorkingAgents []chat.AgentNumber `json:"workingAgents"`
	// IsSeveral is whether the chat has several agents, which the user tells apart by
	// their numbers.
	IsSeveral bool `json:"isSeveral"`
}

func (c CloseRequested) losesNothing() bool {
	return c.ActiveSessions+c.UnsavedFiles+c.UnappliedChanges+len(c.WorkingAgents) == 0
}

// sessionLister says which sessions are live. *session.Registry implements it.
type sessionLister interface {
	List() []session.Entry
}

// chatAgentLister says what the agents of the chat do. *chat.Team implements it.
type chatAgentLister interface {
	Status() chat.Status
}

// closingWindow is the part of the Wails window the guard drives.
type closingWindow interface {
	// onClosing runs intercept before the window closes, which keep prevents.
	onClosing(intercept func(keep func()))
	close()
}

// shownWindow puts the main window away and back. *mainWindowRaiser implements it.
type shownWindow interface {
	hide()
	raise()
}

// windowTray is where a closed window can go. *TrayService implements it.
type windowTray interface {
	takesWindow() bool
	noteWindowHidden()
}

// WindowCloseGuard decides what closing the window does. It goes to the system tray
// (issue #41), or, where it cannot, stays open while sessions are live, files are not
// saved, changes of a database are not applied or an agent of the chat works, until the
// user confirms. It is bound to the frontend.
//
//	guard := newWindowCloseGuard(registry, tray, raiser, wails.Event.Emit)
type WindowCloseGuard struct {
	sessions sessionLister
	tray     windowTray
	shown    shownWindow
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit func(name string, data ...any) bool

	mutex     sync.Mutex
	agents    chatAgentLister
	window    closingWindow
	confirmed bool
	unsaved   int
	unapplied int
}

func newWindowCloseGuard(
	sessions sessionLister, tray windowTray, shown shownWindow, emit func(string, ...any) bool,
) *WindowCloseGuard {
	return &WindowCloseGuard{sessions: sessions, tray: tray, shown: shown, emit: emit}
}

// guardWindowClose guards the windows created from now on.
func guardWindowClose(
	wails *application.App, sessions sessionLister, tray windowTray, shown shownWindow,
) *WindowCloseGuard {
	guard := newWindowCloseGuard(sessions, tray, shown, wails.Event.Emit)
	wails.Window.OnCreate(func(created application.Window) {
		guard.watch(wailsClosingWindow{window: created})
	})
	return guard
}

// followAgents makes the guard ask while an agent of the chat works. The chat is built
// after the window is guarded.
func (g *WindowCloseGuard) followAgents(agents chatAgentLister) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.agents = agents
}

func (g *WindowCloseGuard) watch(window closingWindow) {
	g.mutex.Lock()
	g.window = window
	g.mutex.Unlock()
	window.onClosing(g.onWindowClosing)
}

func (g *WindowCloseGuard) onWindowClosing(keep func()) {
	if g.isConfirmed() {
		return
	}
	if g.tray.takesWindow() {
		keep()
		g.shown.hide()
		g.tray.noteWindowHidden()
		return
	}
	if losses := g.losses(); !losses.losesNothing() {
		keep()
		g.emit("window:close-requested", losses)
	}
}

// losses is what quitting now would end.
func (g *WindowCloseGuard) losses() CloseRequested {
	working, isSeveral := g.workingAgents()
	return CloseRequested{
		ActiveSessions:   len(g.sessions.List()),
		UnsavedFiles:     g.UnsavedFiles(),
		UnappliedChanges: g.UnappliedChanges(),
		WorkingAgents:    working,
		IsSeveral:        isSeveral,
	}
}

func (g *WindowCloseGuard) workingAgents() (working []chat.AgentNumber, isSeveral bool) {
	g.mutex.Lock()
	agents := g.agents
	g.mutex.Unlock()
	working = []chat.AgentNumber{}
	if agents == nil {
		return working, false
	}
	status := agents.Status()
	for _, agent := range status.Agents {
		if agent.State == chat.AgentWorking {
			working = append(working, agent.Number)
		}
	}
	return working, status.IsSeveral
}

func (g *WindowCloseGuard) showWindow() { g.shown.raise() }

// requestQuit quits, or asks in the window first when that would end something.
func (g *WindowCloseGuard) requestQuit() {
	losses := g.losses()
	if losses.losesNothing() {
		g.ConfirmClose()
		return
	}
	g.shown.raise()
	g.emit("window:close-requested", losses)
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

// NoteUnappliedChanges tells how many changes of database rows wait to be applied. The
// interface calls it whenever that changes.
//
//	guard.NoteUnappliedChanges(3)
func (g *WindowCloseGuard) NoteUnappliedChanges(count int) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.unapplied = max(count, 0)
}

// UnappliedChanges returns what NoteUnappliedChanges was told last.
//
//	if guard.UnappliedChanges() > 0 { askFirst() }
func (g *WindowCloseGuard) UnappliedChanges() int {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.unapplied
}

// ConfirmClose closes the window for good, which quits Pegasus and ends its sessions.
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
