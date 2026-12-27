package app

import (
	"context"
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

// FakeNotificationSender records what would be shown. Err fails every call.
type FakeNotificationSender struct {
	Err  error
	Sent []notifications.NotificationOptions
}

func (f *FakeNotificationSender) ServiceStartup(context.Context, application.ServiceOptions) error {
	return f.Err
}

func (f *FakeNotificationSender) ServiceShutdown() error { return f.Err }

func (f *FakeNotificationSender) SendNotification(options notifications.NotificationOptions) error {
	f.Sent = append(f.Sent, options)
	return f.Err
}

func TestDesktopNotifierShowsWhatItIsGiven(t *testing.T) {
	sender := &FakeNotificationSender{}
	var notifier approval.Notifier = NewDesktopNotifier(sender)
	notifier.Notify("Pegasus", "waiting")
	notifier.Notify("Pegasus", "waiting")
	if len(sender.Sent) != 2 || sender.Sent[0].Title != "Pegasus" || sender.Sent[0].Body != "waiting" {
		t.Fatalf("sent %+v, want both notifications", sender.Sent)
	}
	if sender.Sent[0].ID == "" || sender.Sent[0].ID == sender.Sent[1].ID {
		t.Errorf("IDs = %q and %q, want two of them", sender.Sent[0].ID, sender.Sent[1].ID)
	}
}

func TestADesktopWithoutNotificationsStopsNothing(t *testing.T) {
	notifier := NewDesktopNotifier(&FakeNotificationSender{Err: errors.New("no session bus")})
	notifier.Notify("Pegasus", "waiting")
	startErr := notifier.ServiceStartup(t.Context(), application.ServiceOptions{})
	if stopErr := notifier.ServiceShutdown(); startErr != nil || stopErr != nil {
		t.Errorf("startup and shutdown errors = %v and %v, want none", startErr, stopErr)
	}
}
