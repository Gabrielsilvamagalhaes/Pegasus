package app

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failures of the terminal, translated under errors in locales/en/terminal.json.
// Other features bring their own codes, see codeError.
const (
	codeInvalidTarget   ErrorCode = "terminal.invalid_target"
	codeUnreachable     ErrorCode = "terminal.unreachable"
	codeAuthRejected    ErrorCode = "terminal.auth_rejected"
	codeHostKeyRejected ErrorCode = "terminal.host_key_rejected"
	codeShellTimeout    ErrorCode = "terminal.shell_timeout"
	codeTerminalFailure ErrorCode = "terminal.unknown"
)

// terminalSessions is the part of session.Service this service drives.
type terminalSessions interface {
	Open(ctx context.Context, request session.OpenRequest) (session.ID, error)
	Write(id session.ID, typed []byte) error
	Resize(id session.ID, size ssh.WindowSize) error
	Close(id session.ID) error
	CloseAll()
}

// outputCreditor lets the frontend pace the output it receives.
type outputCreditor interface {
	grantCredit(id session.ID, bytes int)
}

// TerminalSize is a terminal size in character cells.
//
//	size := TerminalSize{Columns: 80, Rows: 24}
type TerminalSize struct {
	Columns int `json:"columns"`
	Rows    int `json:"rows"`
}

// PasswordLogin is what the connection form submits. The password lives only
// in this value and in the credential built from it.
//
//	login := PasswordLogin{Address: "203.0.113.7", Port: 22, User: "deploy", Password: typed}
type PasswordLogin struct {
	Address  string       `json:"address"`
	Port     int          `json:"port"`
	User     string       `json:"user"`
	Password ssh.Password `json:"password"`
	Size     TerminalSize `json:"size"`
}

// TerminalService is the frontend's access to interactive sessions.
//
//	service := NewTerminalService(sessions, relay)
type TerminalService struct {
	sessions terminalSessions
	output   outputCreditor
}

// NewTerminalService returns the service that drives sessions and paces their
// output through output.
//
//	application.NewService(NewTerminalService(deps.sessions, deps.terminalRelay))
func NewTerminalService(sessions terminalSessions, output outputCreditor) *TerminalService {
	return &TerminalService{sessions: sessions, output: output}
}

// OpenWithPassword connects and returns the ID of the new session. Its output
// is held back until GrantOutputCredit, so none is lost before the terminal is
// on screen.
//
//	id, err := service.OpenWithPassword(ctx, login)
func (t *TerminalService) OpenWithPassword(ctx context.Context, login PasswordLogin) (session.ID, error) {
	id, err := t.sessions.Open(ctx, session.OpenRequest{
		Target: ssh.Target{
			Endpoint: ssh.Endpoint{Address: login.Address, Port: login.Port},
			User:     login.User,
		},
		Credentials: session.TypedPassword{Password: login.Password},
		Size:        ssh.WindowSize(login.Size),
	})
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	return id, nil
}

// Write types raw bytes into the session. Callers must wait for one Write to
// return before the next: Wails runs calls concurrently.
//
//	err := service.Write(id, []byte("ls\r"))
func (t *TerminalService) Write(id session.ID, typed []byte) error {
	return t.sessions.Write(id, typed)
}

// Resize changes the size of the remote PTY.
//
//	err := service.Resize(id, TerminalSize{Columns: 120, Rows: 40})
func (t *TerminalService) Resize(id session.ID, size TerminalSize) error {
	return t.sessions.Resize(id, ssh.WindowSize(size))
}

// GrantOutputCredit lets the session emit that many more bytes of output. The
// frontend grants a window when it is ready, then as much as it has rendered.
//
//	service.GrantOutputCredit(id, 256*1024)
func (t *TerminalService) GrantOutputCredit(id session.ID, bytes int) {
	t.output.grantCredit(id, bytes)
}

// Close ends the session. Closing one that already ended is not an error.
//
//	err := service.Close(id)
func (t *TerminalService) Close(id session.ID) error {
	if err := t.sessions.Close(id); !errors.Is(err, session.ErrUnknownSession) {
		return err
	}
	return nil
}

// ServiceShutdown ends every session when the application quits. Wails calls it.
//
//	err := service.ServiceShutdown()
func (t *TerminalService) ServiceShutdown() error {
	t.sessions.CloseAll()
	return nil
}

func terminalFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, ssh.ErrInvalidTarget):
		return codeInvalidTarget
	case errors.Is(err, ssh.ErrUnreachable):
		return codeUnreachable
	case errors.Is(err, ssh.ErrAuthRejected):
		return codeAuthRejected
	case errors.Is(err, ssh.ErrHostKeyRejected):
		return codeHostKeyRejected
	case errors.Is(err, ssh.ErrShellTimeout):
		return codeShellTimeout
	default:
		return codeTerminalFailure
	}
}
