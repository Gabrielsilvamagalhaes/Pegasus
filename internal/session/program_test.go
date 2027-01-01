package session_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

var logsProgram = session.Program{Kind: "docker-logs", Name: "web"}

// programDesk is a login shell on a server that also runs programs.
type programDesk struct {
	connection *sshtest.FakeConnection
	registry   *session.Registry
	shell      session.ID
}

func newProgramDesk(t *testing.T) programDesk {
	t.Helper()
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell(), ProgramShell: sshtest.NewFakeShell()}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	openOnServerThatSays(t, registry, "h1")
	return programDesk{connection: connection, registry: registry, shell: registry.List()[0].SessionID}
}

func (d programDesk) open(t *testing.T) session.ID {
	t.Helper()
	size := ssh.WindowSize{Columns: 80, Rows: 24}
	id, err := d.registry.OpenProgram(context.Background(), d.shell, logsProgram, "docker logs web", size)
	if err != nil {
		t.Fatalf("OpenProgram() error = %v", err)
	}
	return id
}

func TestAProgramHasASessionOfItsOwnOnTheSameHost(t *testing.T) {
	desk := newProgramDesk(t)
	var opened session.Entry
	desk.registry.OnOpened(func(entry session.Entry) { opened = entry })
	id := desk.open(t)
	if opened.SessionID != id || opened.HostID != "h1" || opened.Program != logsProgram || opened.Opener != session.OpenerUser {
		t.Errorf("opened = %+v, want the program on h1", opened)
	}
	if got := desk.connection.Programs; len(got) != 1 || got[0] != "docker logs web" {
		t.Errorf("programs = %q, want the command", got)
	}
	if err := desk.registry.Sessions().Write(id, []byte("q")); err != nil || desk.connection.ProgramShell.Typed() != "q" {
		t.Errorf("Write() = %v, typed %q; want it in the program", err, desk.connection.ProgramShell.Typed())
	}
}

func TestClosingAProgramLeavesTheLoginShell(t *testing.T) {
	desk := newProgramDesk(t)
	streams := make(chan *FakeStream, 2)
	open := func(context.Context, string) (io.ReadWriteCloser, error) {
		stream := &FakeStream{closed: make(chan struct{})}
		streams <- stream
		return stream, nil
	}
	desk.connection.Subsystem, desk.connection.Stream = open, open
	id := desk.open(t)
	tunnel, err := desk.registry.Tunnel(id)
	if err != nil {
		t.Fatalf("Tunnel() error = %v", err)
	}
	if _, err := tunnel.OpenSubsystem(context.Background(), "sftp"); err != nil {
		t.Fatalf("OpenSubsystem() error = %v", err)
	}
	if _, err := tunnel.OpenCommand(context.Background(), "sudo"); err != nil {
		t.Fatalf("OpenCommand() error = %v", err)
	}
	if err := desk.registry.Sessions().Close(id); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	for range 2 {
		select {
		case <-(<-streams).closed:
		case <-time.After(5 * time.Second):
			t.Error("what was opened for the program is still open")
		}
	}
	if listed := desk.registry.List(); len(listed) != 1 || listed[0].SessionID != desk.shell {
		t.Errorf("List() = %+v, want the login shell alone", listed)
	}
}

func TestAProgramEndsWithTheConnection(t *testing.T) {
	desk := newProgramDesk(t)
	tunnel, err := desk.registry.Tunnel(desk.open(t))
	if err != nil {
		t.Fatalf("Tunnel() error = %v", err)
	}
	if err := desk.registry.Sessions().Close(desk.shell); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	select {
	case <-tunnel.Ended():
	case <-time.After(5 * time.Second):
		t.Error("the program is still running")
	}
}

func TestOpenProgramFails(t *testing.T) {
	desk := newProgramDesk(t)
	size := ssh.WindowSize{Columns: 80, Rows: 24}
	if _, err := desk.registry.OpenProgram(t.Context(), "gone", logsProgram, "x", size); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("OpenProgram() beside no session error = %v, want ErrUnknownSession", err)
	}
	desk.connection.ProgramShell = nil
	if _, err := desk.registry.OpenProgram(t.Context(), desk.shell, logsProgram, "x", size); err == nil {
		t.Error("OpenProgram() on a server that refuses error = nil, want an error")
	}
}

// FakeStream says when it was closed.
type FakeStream struct{ closed chan struct{} }

func (*FakeStream) Read([]byte) (int, error)       { return 0, io.EOF }
func (*FakeStream) Write(sent []byte) (int, error) { return len(sent), nil }
func (f *FakeStream) Close() error                 { close(f.closed); return nil }
