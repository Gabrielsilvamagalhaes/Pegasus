// Package session owns live terminal sessions: it opens them, carries their
// input and output, and ends them. It knows neither the user interface nor the
// SSH library.
package session

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// maxAuthAttempts stops a CredentialSource that never gives up from getting
// the user's address banned by the server.
const maxAuthAttempts = 5

// Conditions callers branch on with errors.Is.
var (
	// ErrUnknownSession means the ID never existed or its session has ended.
	ErrUnknownSession = errors.New("unknown session")
	// ErrShuttingDown means CloseAll already ran.
	ErrShuttingDown = errors.New("session service is shutting down")
)

// ID identifies a live session. It is random, so it can cross a trust boundary.
//
//	var id session.ID = "K7Q2..."
type ID string

// SSHDialer opens the SSH connection under a session. *ssh.Dialer implements it.
//
//	var dialer session.SSHDialer = ssh.NewDialer(network, verifier)
type SSHDialer interface {
	Dial(ctx context.Context, target ssh.Target, credential ssh.Credential) (ssh.Connection, error)
}

// OpenRequest describes the session to open.
//
//	request := session.OpenRequest{Target: target, Credentials: source, Size: ssh.WindowSize{Columns: 80, Rows: 24}}
type OpenRequest struct {
	Target      ssh.Target
	Credentials CredentialSource
	Size        ssh.WindowSize
	// ShellIntegration lets agents run commands in the session, see
	// AgentSessions.RunCommand. It needs bash or zsh as login shell, and
	// changes nothing for the user with any other.
	ShellIntegration bool
	// Directory is where the shell goes before its first prompt, for a tab that comes
	// back. It needs ShellIntegration. Empty, or gone, leaves the shell where it starts.
	Directory string
	// control says who controls the terminal, for a session of an agent.
	control *terminalControl
}

// Service opens sessions and routes calls to them by ID. It is safe for
// concurrent use.
//
//	sessions := session.NewService(dialer, observer)
//	defer sessions.CloseAll()
type Service struct {
	dialer   SSHDialer
	observer Observer
	// keepalive is how every session is probed, see WithKeepalive.
	keepalive ssh.Keepalive
	// commands is how long commands of agents may take, see WithCommandLimits.
	commands CommandLimits
	// commandClock is what they are timed with, see WithCommandClock.
	commandClock CommandClock

	mutex sync.Mutex
	live  map[ID]*liveSession
	// controlOfUser returns the control of a session that the user opens. It is nil
	// without AgentSessions.
	controlOfUser func() *terminalControl
	// lanes bring news to those who listen to the sessions of agents.
	lanes []closableLane
	// running ends when CloseAll starts, which releases the pending Opens.
	running context.Context
	stop    context.CancelFunc
}

// NewService returns a Service that connects through dialer and reports what
// happens in its sessions to observer.
//
//	sessions := session.NewService(ssh.NewDialer(network, verifier), observer)
func NewService(dialer SSHDialer, observer Observer) *Service {
	running, stop := context.WithCancel(context.Background())
	return &Service{
		dialer: dialer, observer: observer, commandClock: systemCommandClock{},
		live: map[ID]*liveSession{}, running: running, stop: stop,
	}
}

// Open connects, authenticates and starts a shell. ctx covers only the
// opening: cancelling it later does not end the session. CloseAll aborts it
// with ErrShuttingDown.
//
//	id, err := sessions.Open(ctx, request)
func (s *Service) Open(ctx context.Context, request OpenRequest) (ID, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(s.running, cancel)()
	id, err := s.open(ctx, request)
	if err != nil && s.running.Err() != nil {
		return "", fmt.Errorf("%w: %w", ErrShuttingDown, err)
	}
	return id, err
}

func (s *Service) open(ctx context.Context, request OpenRequest) (ID, error) {
	connection, err := logIn(ctx, s.dialer, request.Target, request.Credentials)
	if err != nil {
		return "", err
	}
	shell, err := connection.OpenShell(ctx, request.Size)
	if err != nil {
		_ = connection.Close()
		return "", fmt.Errorf("open shell on %s: %w", request.Target.Endpoint, err)
	}
	opened := newLiveSession(ID(rand.Text()), connection, shell)
	if request.ShellIntegration {
		opened.terminal = s.commandTerminalOf(opened, request)
	}
	opened.useControl(s.controlFor(request))
	if err := s.start(opened); err != nil {
		_ = connection.Close()
		return "", err
	}
	return opened.id, nil
}

func (s *Service) commandTerminalOf(opened *liveSession, request OpenRequest) *commandTerminal {
	terminal := newCommandTerminal(opened.id, opened.shell, opened.connection, s.commands)
	terminal.directory = request.Directory
	terminal.watching = commandWatch{clock: s.commandClock}
	terminal.resize(request.Size)
	return terminal
}

func (s *Service) controlFor(request OpenRequest) *terminalControl {
	if request.control != nil || s.controlOfUser == nil {
		return request.control
	}
	return s.controlOfUser()
}

// Write types raw bytes into the session's shell.
//
//	err := sessions.Write(id, []byte("ls\r"))
func (s *Service) Write(id ID, typed []byte) error {
	target, err := s.find(id)
	if err != nil {
		return err
	}
	if err := target.typeAsUser(typed); err != nil {
		return fmt.Errorf("write to session %q: %w", id, err)
	}
	return nil
}

// Resize changes the size of the session's remote PTY.
//
//	err := sessions.Resize(id, ssh.WindowSize{Columns: 120, Rows: 40})
func (s *Service) Resize(id ID, size ssh.WindowSize) error {
	target, err := s.find(id)
	if err != nil {
		return err
	}
	if err := target.shell.Resize(size); err != nil {
		return err
	}
	if target.terminal != nil {
		target.terminal.resize(size)
	}
	return nil
}

// Close ends the session and returns once its observer was told. An Observer
// must not call it from its own callbacks.
//
//	err := sessions.Close(id)
func (s *Service) Close(id ID) error {
	target, err := s.find(id)
	if err != nil {
		return err
	}
	target.close()
	return nil
}

// CloseAll ends every session, aborts the ones being opened, refuses new ones and
// stops telling the listeners of AgentSessions. Call it on shutdown.
//
//	defer sessions.CloseAll()
func (s *Service) CloseAll() {
	for _, target := range s.beginShutdown() {
		target.close()
	}
	s.closeLanes()
}

// logIn dials with one credential after another until the server accepts one.
func logIn(ctx context.Context, dialer SSHDialer, target ssh.Target, source CredentialSource) (ssh.Connection, error) {
	var rejection error
	for attempt := 1; attempt <= maxAuthAttempts; attempt++ {
		ask := CredentialRequest{Target: target, Attempt: attempt, Rejection: rejection}
		credential, err := source.Credential(ctx, ask)
		if rejection != nil && errors.Is(err, ErrNoMoreCredentials) {
			return nil, rejection
		}
		if err != nil {
			return nil, fmt.Errorf("get credential for %s: %w", target.Endpoint, err)
		}
		connection, err := dialer.Dial(ctx, target, credential)
		if !errors.Is(err, ssh.ErrAuthRejected) {
			return connection, err
		}
		rejection = err
	}
	return nil, fmt.Errorf("gave up after %d attempts: %w", maxAuthAttempts, rejection)
}

func (s *Service) start(opened *liveSession) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.running.Err(); err != nil {
		return err
	}
	s.live[opened.id] = opened
	s.observer.SessionOpened(opened.id)
	slog.Info("session_opened", "session_id", opened.id)
	waitLiveness, waitTerminal := s.watchLiveness(opened), opened.serveTerminal(s.observer)
	go func() {
		defer close(opened.done)
		defer waitLiveness()
		defer waitTerminal()
		reason := opened.relayOutput(s.observer)
		s.forget(opened.id)
		slog.Info("session_ended", "session_id", opened.id, "reason", reason)
	}()
	return nil
}

func (s *Service) find(id ID) (*liveSession, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, ok := s.live[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q: expected the ID of an open session", ErrUnknownSession, id)
	}
	return found, nil
}

func (s *Service) forget(id ID) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.live, id)
}

func (s *Service) beginShutdown() []*liveSession {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.stop()
	remaining := make([]*liveSession, 0, len(s.live))
	for _, target := range s.live {
		remaining = append(remaining, target)
	}
	return remaining
}
