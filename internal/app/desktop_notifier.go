package app

import (
	"context"
	"crypto/rand"
	"log/slog"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// notificationSender is the part of notifications.NotificationService this file
// uses.
type notificationSender interface {
	ServiceStartup(ctx context.Context, options application.ServiceOptions) error
	ServiceShutdown() error
	SendNotification(options notifications.NotificationOptions) error
	OnNotificationResponse(callback func(result notifications.NotificationResult))
}

// DesktopNotifier is the approval.Notifier that talks to the desktop. It is a
// service only so that Wails starts and stops it: the frontend has no use for
// it, and a desktop without notifications is no reason not to start.
//
//	notifier := NewDesktopNotifier(notifications.New())
//	notifier.Notify("Pegasus", "The agent is waiting for your approval")
type DesktopNotifier struct {
	sender notificationSender

	mutex sync.Mutex
	// clicks has what a click on the last notification of an ID does.
	clicks map[string]func()
}

// OpeningNotice is a notification that a click opens something for. It takes the place of
// an earlier one with its ID, so there are as many IDs as things to open.
//
//	OpeningNotice{ID: "chat-agent-1", Title: "Pegasus", Body: "The agent finished.", OnClick: showChat}
type OpeningNotice struct {
	ID, Title, Body string
	OnClick         func()
}

// NewDesktopNotifier returns a notifier that sends through sender.
//
//	deps.notifier = NewDesktopNotifier(notifications.New())
func NewDesktopNotifier(sender notificationSender) *DesktopNotifier {
	notifier := &DesktopNotifier{sender: sender, clicks: map[string]func(){}}
	sender.OnNotificationResponse(notifier.onResponse)
	return notifier
}

// ServiceStartup connects to the desktop. Wails calls it.
//
//	err := notifier.ServiceStartup(ctx, options)
func (d *DesktopNotifier) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	if err := d.sender.ServiceStartup(ctx, options); err != nil {
		slog.Warn("notifications_unavailable", "error", err.Error())
	}
	return nil
}

// ServiceShutdown disconnects from the desktop. Wails calls it.
//
//	err := notifier.ServiceShutdown()
func (d *DesktopNotifier) ServiceShutdown() error {
	if err := d.sender.ServiceShutdown(); err != nil {
		slog.Warn("notifications_not_closed", "error", err.Error())
	}
	return nil
}

// Notify implements approval.Notifier.
//
//	notifier.Notify("Pegasus", "The agent is waiting for your approval")
//
//wails:ignore
func (d *DesktopNotifier) Notify(title, body string) {
	d.show(rand.Text(), title, body)
}

// NotifyOpening shows a notification that a click opens something for.
//
//	notifier.NotifyOpening(OpeningNotice{ID: "chat-agent-1", Title: "Pegasus", Body: text, OnClick: showChat})
//
//wails:ignore
func (d *DesktopNotifier) NotifyOpening(notice OpeningNotice) {
	d.mutex.Lock()
	d.clicks[notice.ID] = notice.OnClick
	d.mutex.Unlock()
	d.show(notice.ID, notice.Title, notice.Body)
}

// onResponse runs on a goroutine of the sender.
func (d *DesktopNotifier) onResponse(result notifications.NotificationResult) {
	if result.Error != nil || result.Response.ActionIdentifier != notifications.DefaultActionIdentifier {
		return
	}
	d.mutex.Lock()
	onClick := d.clicks[result.Response.ID]
	d.mutex.Unlock()
	if onClick != nil {
		onClick()
	}
}

func (d *DesktopNotifier) show(id, title, body string) {
	options := notifications.NotificationOptions{ID: id, Title: title, Body: body}
	if err := d.sender.SendNotification(options); err != nil {
		slog.Warn("notification_not_shown", "error", err.Error())
	}
}
