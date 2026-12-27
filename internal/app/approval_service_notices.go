package app

import (
	"fmt"
	"log/slog"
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

// windowFocus follows the focus of the window through its events. Asking the
// window instead waits for the main thread, which waits for the agent when the
// application quits.
type windowFocus struct{ hasFocus atomic.Bool }

// followWindowFocus follows the windows created from now on.
func followWindowFocus(wails *application.App) *windowFocus {
	focus := &windowFocus{}
	wails.Window.OnCreate(func(created application.Window) {
		created.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { focus.hasFocus.Store(true) })
		created.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { focus.hasFocus.Store(false) })
	})
	return focus
}

// approvalNotices tells a user who looks elsewhere that the agent waits, once
// for each request. A slow desktop holds neither the agent nor the queue up.
type approvalNotices struct {
	notifier approval.Notifier
	sessions sessionLister
	focus    *windowFocus

	waiting chan session.ID
	closed  chan struct{}
	closing sync.Once
	sending sync.WaitGroup
}

// newApprovalNotices follows the requests of queue until close.
func newApprovalNotices(
	queue *approval.Queue, notifier approval.Notifier, sessions sessionLister, focus *windowFocus,
) *approvalNotices {
	notices := &approvalNotices{
		notifier: notifier, sessions: sessions, focus: focus,
		waiting: make(chan session.ID, approval.MaxPending), closed: make(chan struct{}),
	}
	notices.sending.Go(notices.send)
	queue.OnAsked(notices.onAsked)
	return notices
}

func (a *approvalNotices) onAsked(pending approval.Pending) {
	if a.focus.hasFocus.Load() {
		return
	}
	select {
	case a.waiting <- pending.SessionID:
	default:
		slog.Warn("approval_notice_dropped", "session_id", pending.SessionID)
	}
}

func (a *approvalNotices) send() {
	for {
		select {
		case <-a.closed:
			return
		case id := <-a.waiting:
			a.notifier.Notify(approvalNoticeTitle, a.textFor(id))
		}
	}
}

// textFor names a saved host only: the label of any other session can hold an
// address and a login user.
func (a *approvalNotices) textFor(id session.ID) string {
	for _, live := range a.sessions.List() {
		if live.SessionID == id && live.HostID != "" {
			return fmt.Sprintf(approvalNoticeFormat, live.Label)
		}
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
