package session_test

import (
	"testing"
	"testing/synctest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

type probedSession struct {
	sessions   *session.Service
	id         session.ID
	clock      *sshtest.FakeClock
	shell      *sshtest.FakeShell
	connection *sshtest.ProbedConnection
	observer   *sessiontest.FakeObserver
}

// openProbed opens a session, inside a synctest bubble, on a silent server.
func openProbed(t *testing.T) probedSession {
	t.Helper()
	shell := sshtest.NewFakeShell()
	p := probedSession{
		clock: sshtest.NewFakeClock(), shell: shell,
		connection: sshtest.NewProbedConnection(shell), observer: sessiontest.NewFakeObserver(),
	}
	dialer := &sshtest.FakeSSHDialer{Connection: p.connection}
	p.sessions = session.NewService(dialer, p.observer).
		WithKeepalive(ssh.Keepalive{Limit: 2, Clock: p.clock})
	id, err := p.sessions.Open(t.Context(), session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "test.invalid", Port: 22}, User: "root"},
		Credentials: session.TypedPassword{Password: "s3cret"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	p.id = id
	synctest.Wait()
	return p
}

func (p probedSession) beat(times int) {
	for range times {
		p.clock.Advance()
		synctest.Wait()
	}
}

func (p probedSession) expectEnd(t *testing.T, wanted session.EndReason) {
	t.Helper()
	synctest.Wait()
	select {
	case reason := <-p.observer.Ended:
		if reason != wanted {
			t.Errorf("session ended with %q, want %q", reason, wanted)
		}
	default:
		t.Fatalf("session still running, want it ended with %q", wanted)
	}
	p.sessions.CloseAll()
}

func TestLivenessEndsASilentSessionAsUnanswered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := openProbed(t)
		p.beat(3)
		p.expectEnd(t, session.EndNoReply)
		if p.clock.Stopped() != 1 {
			t.Errorf("stopped tickers = %d, want 1", p.clock.Stopped())
		}
	})
}

func TestLivenessKeepsTheReasonOfOtherEnds(t *testing.T) {
	ends := map[session.EndReason]func(probedSession){
		session.EndExited:         func(p probedSession) { p.shell.Exit() },
		session.EndConnectionLost: func(p probedSession) { p.shell.Drop() },
		session.EndClosed:         func(p probedSession) { _ = p.sessions.Close(p.id) },
	}
	for wanted, end := range ends {
		t.Run(string(wanted), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := openProbed(t)
				p.beat(1) // a probe is in flight while the session ends
				end(p)
				p.expectEnd(t, wanted)
				if !p.connection.HungUp() || p.clock.Stopped() != 1 {
					t.Errorf("hung up = %t, stopped tickers = %d; want true and 1", p.connection.HungUp(), p.clock.Stopped())
				}
			})
		})
	}
}
