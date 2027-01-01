package session

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// ProgramKind says what a program is for, which picks the words and the symbol of its tab.
//
//	program := session.Program{Kind: "docker-logs", Name: "web-api"}
type ProgramKind string

// Program is what a tab runs in place of the login shell, such as the shell of a container.
//
//	program := session.Program{Kind: "docker-shell", Name: "web-api"}
type Program struct {
	Kind ProgramKind `json:"kind"`
	// Name is the title of the tab.
	Name string `json:"name"`
}

// programConnection is the connection of another session, as the session of a program has
// it: closing it ends the program and what was opened for this session, and leaves the
// connection to its owner. A command that Exec runs goes on without the program, because
// stopping a container ends its shell while that command waits for Docker.
type programConnection struct {
	ssh.Connection
	program io.Closer
	ctx     context.Context
	cancel  context.CancelFunc
}

func newProgramConnection(shared ssh.Connection, program io.Closer) programConnection {
	ctx, cancel := context.WithCancel(context.Background())
	return programConnection{Connection: shared, program: program, ctx: ctx, cancel: cancel}
}

func (p programConnection) Close() error {
	p.cancel()
	return p.program.Close()
}

func (p programConnection) DialTCP(ctx context.Context, remote ssh.Endpoint) (net.Conn, error) {
	conn, err := p.Connection.DialTCP(ctx, remote)
	if err == nil {
		context.AfterFunc(p.ctx, func() { _ = conn.Close() })
	}
	return conn, err
}

func (p programConnection) OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	stream, err := p.Connection.OpenSubsystem(ctx, name)
	return p.endingWithProgram(stream, err)
}

func (p programConnection) OpenCommand(ctx context.Context, command string) (io.ReadWriteCloser, error) {
	stream, err := p.Connection.OpenCommand(ctx, command)
	return p.endingWithProgram(stream, err)
}

func (p programConnection) endingWithProgram(stream io.ReadWriteCloser, err error) (io.ReadWriteCloser, error) {
	if err == nil {
		context.AfterFunc(p.ctx, func() { _ = stream.Close() })
	}
	return stream, err
}

// openProgram starts a session that runs command over the connection of another one,
// and ends with that one at the latest.
func (s *Service) openProgram(ctx context.Context, beside ID, command string, size ssh.WindowSize) (ID, error) {
	owner, err := s.find(beside)
	if err != nil {
		return "", err
	}
	program, err := owner.connection.OpenProgram(ctx, command, size)
	if err != nil {
		return "", fmt.Errorf("open a program beside session %q: %w", beside, err)
	}
	opened := newLiveSession(ID(rand.Text()), newProgramConnection(owner.connection, program), program)
	opened.useControl(s.controlFor(OpenRequest{}))
	if err := s.start(opened); err != nil {
		_ = opened.connection.Close()
		return "", err
	}
	return opened.id, nil
}

// OpenProgram opens a session of the user that runs command in place of a login shell,
// over the connection of the session beside, so nobody logs in again. No agent can use it
// until the user says so. It ends with the session beside at the latest. It fails with
// ErrUnknownSession when that one has ended.
//
//	id, err := registry.OpenProgram(ctx, entry.SessionID, program, "docker logs --follow web", size)
func (r *Registry) OpenProgram(
	ctx context.Context, beside ID, program Program, command string, size ssh.WindowSize,
) (ID, error) {
	entry, isRunning := r.runningEntry(beside)
	if !isRunning {
		return "", fmt.Errorf("%w: %q: expected the ID of an open session", ErrUnknownSession, beside)
	}
	id, err := r.sessions.openProgram(ctx, beside, command, size)
	if err != nil {
		return "", err
	}
	entry.SessionID, entry.Opener, entry.Program = id, OpenerUser, program
	entry.startsPrivate, entry.Shared = true, false
	for _, listener := range r.register(entry) {
		listener(entry)
	}
	return id, nil
}
