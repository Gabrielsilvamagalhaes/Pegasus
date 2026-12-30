package session_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// HeldEndObserver holds the end of a session back, as the terminal relay does
// until the screen is ready for it.
type HeldEndObserver struct {
	*sessiontest.FakeObserver
	Ending  chan struct{}
	Release chan struct{}
}

func (h *HeldEndObserver) SessionEnded(ctx context.Context, id session.ID, reason session.EndReason) {
	h.Ending <- struct{}{}
	<-h.Release
	h.FakeObserver.SessionEnded(ctx, id, reason)
}

func newRegistry(t *testing.T, observer session.Observer) (*session.Registry, *sshtest.FakeShell) {
	t.Helper()
	shell := sshtest.NewFakeShell()
	dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: shell}}
	registry := session.NewRegistry(dialer, observer)
	t.Cleanup(registry.Sessions().CloseAll)
	return registry, shell
}

func openRegistered(t *testing.T, registry *session.Registry, origin session.Origin) session.ID {
	t.Helper()
	id, err := registry.Open(t.Context(), origin, openRequest(session.TypedPassword{Password: "s3cret"}))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return id
}

func TestRegistryRecordsWhereEachSessionCameFrom(t *testing.T) {
	registry, _ := newRegistry(t, sessiontest.NewFakeObserver())
	var announced []session.Entry
	registry.OnOpened(func(entry session.Entry) { announced = append(announced, entry) })
	origin := session.Origin{HostID: "h1", Label: "web-1", Opener: session.OpenerAgent}
	id := openRegistered(t, registry, origin)
	target := openRequest(nil).Target
	want := session.Entry{
		SessionID: id, HostID: "h1", Label: "web-1", Opener: session.OpenerAgent,
		Address: target.Endpoint.Address, Port: target.Endpoint.Port, User: target.User,
	}
	if listed := registry.List(); len(listed) != 1 || listed[0] != want {
		t.Errorf("List() = %+v, want %+v", listed, want)
	}
	if len(announced) != 1 || announced[0] != want {
		t.Errorf("announced %+v, want %+v", announced, want)
	}
}

func TestRegistryListsOldestFirstAndForgetsEndedSessions(t *testing.T) {
	dialer := &sshtest.FakeSSHDialer{}
	observer := sessiontest.NewFakeObserver()
	registry := session.NewRegistry(dialer, observer)
	t.Cleanup(registry.Sessions().CloseAll)
	var ids []session.ID
	for range 2 {
		dialer.Connection = &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
		ids = append(ids, openRegistered(t, registry, session.Origin{Opener: session.OpenerUser}))
	}
	if listed := registry.List(); len(listed) != 2 || listed[0].SessionID != ids[0] {
		t.Fatalf("List() = %+v, want %v in order", listed, ids)
	}
	if err := registry.Sessions().Close(ids[0]); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if listed := registry.List(); len(listed) != 1 || listed[0].SessionID != ids[1] {
		t.Errorf("List() = %+v, want only %q", listed, ids[1])
	}
}

func TestRegistryTellsOfAnEndOnceTheSessionIsGone(t *testing.T) {
	observer := sessiontest.NewFakeObserver()
	registry, shell := newRegistry(t, observer)
	left := make(chan int, 1)
	registry.OnEnded(func() { left <- len(registry.List()) })
	openRegistered(t, registry, session.Origin{Opener: session.OpenerUser})
	shell.Exit()
	if count := <-left; count != 0 {
		t.Errorf("sessions listed at the end = %d, want 0", count)
	}
}

func TestRegistryKeepsASessionWhoseEndIsHeldBack(t *testing.T) {
	observer := &HeldEndObserver{
		FakeObserver: sessiontest.NewFakeObserver(),
		Ending:       make(chan struct{}), Release: make(chan struct{}),
	}
	registry, shell := newRegistry(t, observer)
	openRegistered(t, registry, session.Origin{Opener: session.OpenerUser})
	shell.Exit()
	<-observer.Ending
	if listed := registry.List(); len(listed) != 1 {
		t.Errorf("List() = %+v while the end is held back, want the session", listed)
	}
	close(observer.Release)
	<-observer.Ended
}

func TestRegistryRegistersNothingWhenOpeningFails(t *testing.T) {
	refused := &sshtest.FakeSSHDialer{Failures: []error{ssh.ErrUnreachable}}
	registry := session.NewRegistry(refused, sessiontest.NewFakeObserver())
	_, err := registry.Open(t.Context(), session.Origin{}, openRequest(session.TypedPassword{}))
	if !errors.Is(err, ssh.ErrUnreachable) || len(registry.List()) != 0 {
		t.Errorf("Open() error = %v, list = %v, want ErrUnreachable and empty", err, registry.List())
	}
}

func ExampleNewRegistry() {
	dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}}
	registry := session.NewRegistry(dialer, sessiontest.NewFakeObserver())
	defer registry.Sessions().CloseAll()
	origin := session.Origin{Label: "web-1", Opener: session.OpenerUser}
	if _, err := registry.Open(context.Background(), origin, openRequest(session.TypedPassword{})); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(registry.List()[0].Label)
	// Output: web-1
}
