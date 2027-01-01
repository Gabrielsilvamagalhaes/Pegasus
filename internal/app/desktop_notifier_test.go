package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

// FakeNotificationSender records what would be shown. Err fails every call.
type FakeNotificationSender struct {
	Err  error
	Sent []notifications.NotificationOptions
	// Respond is what the notifier wants to hear of a click with.
	Respond func(notifications.NotificationResult)
}

func (f *FakeNotificationSender) ServiceStartup(context.Context, application.ServiceOptions) error {
	return f.Err
}

func (f *FakeNotificationSender) ServiceShutdown() error { return f.Err }

func (f *FakeNotificationSender) SendNotification(options notifications.NotificationOptions) error {
	f.Sent = append(f.Sent, options)
	return f.Err
}

func (f *FakeNotificationSender) OnNotificationResponse(respond func(notifications.NotificationResult)) {
	f.Respond = respond
}

func TestAClickOnANotificationOpensWhatItIsAbout(t *testing.T) {
	sender, opened := &FakeNotificationSender{}, []string{}
	notifier := NewDesktopNotifier(sender)
	open := func(what string) func() { return func() { opened = append(opened, what) } }
	notifier.NotifyOpening(OpeningNotice{ID: "chat-1", Title: "Pegasus", Body: "first", OnClick: open("first")})
	notifier.NotifyOpening(OpeningNotice{ID: "chat-1", Title: "Pegasus", Body: "second", OnClick: open("second")})
	click := func(id, action string) {
		response := notifications.NotificationResponse{ID: id, ActionIdentifier: action}
		sender.Respond(notifications.NotificationResult{Response: response})
	}
	click("other", notifications.DefaultActionIdentifier)
	click("chat-1", "dismissed")
	click("chat-1", notifications.DefaultActionIdentifier)
	if !slices.Equal(opened, []string{"second"}) {
		t.Errorf("opened %q, want what the last one with the ID is about, once", opened)
	}
	if len(sender.Sent) != 2 || sender.Sent[1].ID != "chat-1" || sender.Sent[1].Body != "second" {
		t.Errorf("sent %+v", sender.Sent)
	}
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
