package sftpchannel_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

type subsystem func(ctx context.Context, name string) (io.ReadWriteCloser, error)

// openSession returns the registry of one live session whose server answers with sftp.
func openSession(t *testing.T, sftp subsystem) (*session.Registry, session.ID) {
	t.Helper()
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell(), Subsystem: sftp}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	id, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatal(err)
	}
	return registry, id
}

func TestAChannelOpensOnTheConnectionOfTheSession(t *testing.T) {
	server := &sftpchanneltest.FakeSFTPServer{}
	server.Start(t)
	registry, id := openSession(t, func(_ context.Context, name string) (io.ReadWriteCloser, error) {
		if name != "sftp" {
			t.Errorf("the subsystem = %q, want sftp", name)
		}
		return server.Near, nil
	})
	client, err := sftpchannel.NewSessions(registry).Open(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Lstat("/"); err != nil {
		t.Errorf("Lstat() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestAServerWithoutSFTPIsToldFromASessionThatEnded(t *testing.T) {
	registry, id := openSession(t, func(context.Context, string) (io.ReadWriteCloser, error) {
		return nil, ssh.ErrNoSubsystem
	})
	channels := sftpchannel.NewSessions(registry)
	if _, err := channels.Open(t.Context(), id); !errors.Is(err, sftpchannel.ErrNoSFTP) {
		t.Errorf("Open() error = %v, want ErrNoSFTP", err)
	}
	if _, err := channels.Open(t.Context(), "gone"); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Open() error = %v, want ErrUnknownSession", err)
	}
}

// closingStream ends at once, as the channel of a server does whose SFTP program is
// missing.
type closingStream struct{}

func (closingStream) Read([]byte) (int, error)       { return 0, io.EOF }
func (closingStream) Write(data []byte) (int, error) { return len(data), nil }
func (closingStream) Close() error                   { return nil }

func TestAChannelThatEndsAtOnceMeansNoSFTP(t *testing.T) {
	registry, id := openSession(t, func(context.Context, string) (io.ReadWriteCloser, error) {
		return closingStream{}, nil
	})
	if _, err := sftpchannel.NewSessions(registry).Open(t.Context(), id); !errors.Is(err, sftpchannel.ErrNoSFTP) {
		t.Errorf("Open() error = %v, want ErrNoSFTP", err)
	}
}

// lateStream tells when it is closed.
type lateStream struct {
	closingStream
	closed chan struct{}
}

func (l lateStream) Close() error { close(l.closed); return nil }

func TestOpenDoesNotWaitForAServerThatDoesNotAnswer(t *testing.T) {
	answer, late := make(chan struct{}), lateStream{closed: make(chan struct{})}
	registry, id := openSession(t, func(context.Context, string) (io.ReadWriteCloser, error) {
		<-answer
		return late, nil
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := sftpchannel.NewSessions(registry).Open(ctx, id); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Open() error = %v, want the end of the context", err)
	}
	close(answer)
	<-late.closed // a channel that comes late is not left open
}
