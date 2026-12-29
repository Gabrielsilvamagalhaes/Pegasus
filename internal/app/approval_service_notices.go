package app

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What a notification says. It stays on the lock screen and in the history of
// the desktop, so it names the host and nothing of what was asked.
const (
	approvalNoticeTitle  = "Pegasus"
	approvalNoticeFormat = "The agent is waiting for your approval on %s."
	approvalNoticeText   = "The agent is waiting for your approval."
)

// focusedWindow is the part of the Wails window whose focus is followed.
type focusedWindow interface {
	onFocusChanged(listener func(hasFocus bool))
}

// windowFocus follows the focus of the window through its events. Asking the
// window instead waits for the main thread, which waits for the agent when the
// application quits.
type windowFocus struct {
	hasFocus atomic.Bool
	// onLost is set before there is a window.
	onLost func()
}

// followWindowFocus follows the windows created from now on.
func followWindowFocus(wails *application.App) *windowFocus {
	focus := &windowFocus{}
	wails.Window.OnCreate(func(created application.Window) { focus.watch(wailsFocusedWindow{window: created}) })
	return focus
}

func (w *windowFocus) watch(window focusedWindow) {
	window.onFocusChanged(func(hasFocus bool) {
		w.hasFocus.Store(hasFocus)
		if !hasFocus && w.onLost != nil {
			w.onLost()
		}
	})
}

// wailsFocusedWindow adapts a Wails window to focusedWindow.
type wailsFocusedWindow struct{ window application.Window }

func (w wailsFocusedWindow) onFocusChanged(listener func(hasFocus bool)) {
	w.window.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { listener(true) })
	w.window.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { listener(false) })
}

// approvalNoticeSetting is the part of approval.NoticeSetting this file uses.
type approvalNoticeSetting interface {
	Enabled() bool
	SetEnabled(ctx context.Context, isEnabled bool) error
}

// approvalNotices tells a user who looks elsewhere that the agent waits: when it
// asks, or when they leave the window with the question open. It tells once for
// each request, and not at all when the user turned it off. A slow desktop holds
// neither the agent nor the queue up.
type approvalNotices struct {
	notifier approval.Notifier
	sessions sessionLister
	focus    *windowFocus
	setting  approvalNoticeSetting

	mutex sync.Mutex
	// untold holds the requests that wait and that no notification told of,
	// oldest first.
	untold []approval.Pending

	wake    chan struct{}
	closed  chan struct{}
	closing sync.Once
	sending sync.WaitGroup
}

// newApprovalNotices follows the requests of queue until close.
func newApprovalNotices(
	queue *approval.Queue, notifier approval.Notifier, sessions sessionLister, focus *windowFocus,
	setting approvalNoticeSetting,
) *approvalNotices {
	notices := &approvalNotices{
		notifier: notifier, sessions: sessions, focus: focus, setting: setting,
		wake: make(chan struct{}, 1), closed: make(chan struct{}),
	}
	focus.onLost = notices.wakeUp
	queue.OnAsked(notices.onAsked)
	queue.OnSettled(notices.onSettled)
	notices.sending.Go(notices.send)
	return notices
}

func (a *approvalNotices) onAsked(pending approval.Pending) {
	a.mutex.Lock()
	a.untold = append(a.untold, pending)
	a.mutex.Unlock()
	a.wakeUp()
}

func (a *approvalNotices) onSettled(id approval.ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.untold = slices.DeleteFunc(a.untold, func(pending approval.Pending) bool { return pending.ID == id })
}

func (a *approvalNotices) wakeUp() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

func (a *approvalNotices) send() {
	for {
		select {
		case <-a.closed:
			return
		case <-a.wake:
		}
		for pending, isAway := a.next(); isAway; pending, isAway = a.next() {
			a.notifier.Notify(approvalNoticeTitle, a.textFor(pending.SessionID))
		}
	}
}

// next takes the oldest request to tell of, or none while the window has the
// focus or the user wants no notification.
func (a *approvalNotices) next() (pending approval.Pending, isAway bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.focus.hasFocus.Load() || !a.setting.Enabled() || len(a.untold) == 0 {
		return approval.Pending{}, false
	}
	pending, a.untold = a.untold[0], a.untold[1:]
	return pending, true
}

func (a *approvalNotices) textFor(id session.ID) string {
	if name, isSaved := savedHostName(a.sessions, id); isSaved {
		return fmt.Sprintf(approvalNoticeFormat, name)
	}
	return approvalNoticeText
}

// close waits for the notification on its way. The one of a desktop that hangs
// ends with the DesktopNotifier, which Wails stops first.
func (a *approvalNotices) close() {
	if a == nil {
		return
	}
	a.closing.Do(func() { close(a.closed) })
	a.sending.Wait()
}
