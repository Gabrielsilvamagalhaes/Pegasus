package app

import (
	"context"
	"crypto/rand"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// notificationSender is the part of notifications.NotificationService this file
// uses.
type notificationSender interface {
	ServiceStartup(ctx context.Context, options application.ServiceOptions) error
	ServiceShutdown() error
	SendNotification(options notifications.NotificationOptions) error
}

// DesktopNotifier is the approval.Notifier that talks to the desktop. It is a
// service only so that Wails starts and stops it: the frontend has no use for
// it, and a desktop without notifications is no reason not to start.
//
//	notifier := NewDesktopNotifier(notifications.New())
//	notifier.Notify("Pegasus", "The agent is waiting for your approval")
type DesktopNotifier struct {
	sender notificationSender
}

// NewDesktopNotifier returns a notifier that sends through sender.
//
//	deps.notifier = NewDesktopNotifier(notifications.New())
func NewDesktopNotifier(sender notificationSender) *DesktopNotifier {
	return &DesktopNotifier{sender: sender}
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
	options := notifications.NotificationOptions{ID: rand.Text(), Title: title, Body: body}
	if err := d.sender.SendNotification(options); err != nil {
		slog.Warn("notification_not_shown", "error", err.Error())
	}
}
