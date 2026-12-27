package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeNotifier keeps what the user would see.
type FakeNotifier struct{ Notices []string }

func (f *FakeNotifier) Notify(title, body string) { f.Notices = append(f.Notices, title+" | "+body) }

// FakeWatchedCommands lists Waiting.
type FakeWatchedCommands struct{ Waiting []session.CommandWaiting }

func (f FakeWatchedCommands) WaitingCommands() []session.CommandWaiting { return f.Waiting }

func TestAWaitingCommandReachesTheFrontendAndTheUser(t *testing.T) {
	notifier, emitted := &FakeNotifier{}, []string{}
	listener := newWaitingListener(notifier, func(name string, data ...any) bool {
		emitted = append(emitted, fmt.Sprintf("%s %+v", name, data))
		return false
	})
	listener(session.CommandWaiting{SessionID: "s", HostName: "web-1", Waiting: true, Notify: true})
	listener(session.CommandWaiting{SessionID: "s", HostName: "web-1", Waiting: true})
	listener(session.CommandWaiting{SessionID: "s", HostName: "web-1"})
	want := []string{"Pegasus | web-1: a command of the agent may be waiting for your input."}
	if !slices.Equal(notifier.Notices, want) {
		t.Errorf("notices = %q, want %q", notifier.Notices, want)
	}
	if len(emitted) != 3 || emitted[0] != "session:command-waiting [{SessionID:s HostName:web-1 Waiting:true Notify:true}]" {
		t.Errorf("emitted %q, want every change", emitted)
	}
}

func TestCommandStatusServiceListsTheWaitingCommands(t *testing.T) {
	waiting := []session.CommandWaiting{{SessionID: "s", HostName: "web-1", Waiting: true}}
	service := NewCommandStatusService(FakeWatchedCommands{Waiting: waiting})
	if listed := service.ListWaitingCommands(); !slices.Equal(listed, waiting) {
		t.Errorf("ListWaitingCommands() = %+v, want %+v", listed, waiting)
	}
}
