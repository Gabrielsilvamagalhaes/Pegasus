package session_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

type fixture struct {
	sessions *session.Service
	observer *sessiontest.FakeObserver
	dialer   *sshtest.FakeSSHDialer
	shell    *sshtest.FakeShell
}

func newFixture(t *testing.T, failures ...error) fixture {
	t.Helper()
	shell := sshtest.NewFakeShell()
	dialer := &sshtest.FakeSSHDialer{Failures: failures, Connection: &sshtest.FakeConnection{Shell: shell}}
	observer := sessiontest.NewFakeObserver()
	sessions := session.NewService(dialer, observer)
	t.Cleanup(sessions.CloseAll)
	return fixture{sessions: sessions, observer: observer, dialer: dialer, shell: shell}
}

func openRequest(source session.CredentialSource) session.OpenRequest {
	return session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "host", Port: 22}, User: "root"},
		Credentials: source,
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	}
}

func (f fixture) open(t *testing.T) session.ID {
	t.Helper()
	id, err := f.sessions.Open(t.Context(), openRequest(session.TypedPassword{Password: "x"}))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return id
}

func TestSessionCarriesInputOutputAndSize(t *testing.T) {
	f := newFixture(t)
	id := f.open(t)
	if err := f.sessions.Write(id, []byte("ls\r")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if err := f.sessions.Resize(id, ssh.WindowSize{Columns: 100, Rows: 30}); err != nil {
		t.Fatalf("Resize() error = %v", err)
	}
	f.shell.Print("README.md")
	f.shell.Exit()
	<-f.observer.Ended
	if f.shell.Typed() != "ls\r" || f.observer.Output() != "README.md" {
		t.Errorf("typed %q and printed %q, want %q and %q", f.shell.Typed(), f.observer.Output(), "ls\r", "README.md")
	}
	if want := []ssh.WindowSize{{Columns: 80, Rows: 24}, {Columns: 100, Rows: 30}}; !slices.Equal(f.shell.Sizes(), want) {
		t.Errorf("PTY sizes = %v, want %v", f.shell.Sizes(), want)
	}
}

func TestSessionReportsWhyItEnded(t *testing.T) {
	cases := map[session.EndReason]func(fixture, session.ID){
		session.EndExited:         func(f fixture, _ session.ID) { f.shell.Exit() },
		session.EndConnectionLost: func(f fixture, _ session.ID) { f.shell.Drop() },
		session.EndClosed:         func(f fixture, id session.ID) { _ = f.sessions.Close(id) },
	}
	for want, end := range cases {
		t.Run(string(want), func(t *testing.T) {
			f := newFixture(t)
			end(f, f.open(t))
			if got := <-f.observer.Ended; got != want {
				t.Errorf("end reason = %q, want %q", got, want)
			}
		})
	}
}

func TestClosedSessionIsUnknown(t *testing.T) {
	f := newFixture(t)
	id := f.open(t)
	if err := f.sessions.Close(id); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := f.sessions.Write(id, []byte("x")); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Write() error = %v, want ErrUnknownSession", err)
	}
}

func TestCloseAllEndsSessionsAndRefusesNewOnes(t *testing.T) {
	f := newFixture(t)
	f.open(t)
	f.sessions.CloseAll()
	if got := <-f.observer.Ended; got != session.EndClosed {
		t.Errorf("end reason = %q, want %q", got, session.EndClosed)
	}
	_, err := f.sessions.Open(t.Context(), openRequest(session.TypedPassword{Password: "x"}))
	if !errors.Is(err, session.ErrShuttingDown) {
		t.Errorf("Open() error = %v, want ErrShuttingDown", err)
	}
}

func TestCloseAllReleasesPendingOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Hang: true}}
		sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		opened := make(chan error, 1)
		go func() {
			_, err := sessions.Open(ctx, openRequest(session.TypedPassword{Password: "x"}))
			opened <- err
		}()
		synctest.Wait()
		sessions.CloseAll()
		select {
		case err := <-opened:
			if !errors.Is(err, session.ErrShuttingDown) {
				t.Errorf("Open() error = %v, want ErrShuttingDown", err)
			}
		case <-time.After(time.Hour): // fake time
			t.Error("Open() is still pending after CloseAll()")
		}
	})
}

func TestOpenAsksForAnotherCredentialAfterRejection(t *testing.T) {
	f := newFixture(t, ssh.ErrAuthRejected)
	source := &sessiontest.FakeCredentialSource{Credentials: []ssh.Credential{ssh.Password("old"), ssh.Password("new")}}
	if _, err := f.sessions.Open(t.Context(), openRequest(source)); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if want := []ssh.Credential{ssh.Password("old"), ssh.Password("new")}; !slices.Equal(f.dialer.Credentials, want) {
		t.Errorf("dialer did not receive both credentials in order")
	}
	first, second := source.Requests[0], source.Requests[1]
	if first.Attempt != 1 || first.Rejection != nil || second.Attempt != 2 || second.Rejection == nil {
		t.Errorf("requests = %+v, %+v, want attempt 1 without and attempt 2 with a rejection", first, second)
	}
}

func TestOpenReportsRejectionWhenTypedPasswordFails(t *testing.T) {
	f := newFixture(t, ssh.ErrAuthRejected)
	_, err := f.sessions.Open(t.Context(), openRequest(session.TypedPassword{Password: "x"}))
	if !errors.Is(err, ssh.ErrAuthRejected) || len(f.dialer.Credentials) != 1 {
		t.Errorf("Open() error = %v after %d attempts, want ErrAuthRejected after 1", err, len(f.dialer.Credentials))
	}
}

func TestOpenGivesUpOnSourceThatNeverDoes(t *testing.T) {
	reject := ssh.ErrAuthRejected
	f := newFixture(t, reject, reject, reject, reject, reject, reject, reject)
	source := &sessiontest.FakeCredentialSource{Credentials: slices.Repeat([]ssh.Credential{ssh.Password("x")}, 7)}
	_, err := f.sessions.Open(t.Context(), openRequest(source))
	if !errors.Is(err, reject) || len(f.dialer.Credentials) != 5 {
		t.Errorf("Open() error = %v after %d attempts, want ErrAuthRejected after 5", err, len(f.dialer.Credentials))
	}
}

func TestOpenDoesNotRetryOtherFailures(t *testing.T) {
	f := newFixture(t, ssh.ErrUnreachable)
	_, err := f.sessions.Open(t.Context(), openRequest(session.TypedPassword{Password: "x"}))
	if !errors.Is(err, ssh.ErrUnreachable) || len(f.dialer.Credentials) != 1 {
		t.Errorf("Open() error = %v after %d attempts, want ErrUnreachable after 1", err, len(f.dialer.Credentials))
	}
}
