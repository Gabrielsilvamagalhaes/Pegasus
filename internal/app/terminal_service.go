package app

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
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
	// codeHostNotFound belongs to package host, whose own failure carries it.
	codeHostNotFound ErrorCode = "hosts.not_found"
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

// sessionRegistry is the part of session.Registry this service uses.
type sessionRegistry interface {
	Open(ctx context.Context, origin session.Origin, request session.OpenRequest) (session.ID, error)
	List() []session.Entry
}

// savedHostOpener opens sessions on saved hosts. *session.HostSessions
// implements it.
type savedHostOpener interface {
	Open(ctx context.Context, id host.ID, opener session.Opener, size ssh.WindowSize) (session.ID, error)
	OpenPrivate(ctx context.Context, id host.ID, size ssh.WindowSize) (session.ID, error)
	OpenAgain(ctx context.Context, id host.ID, size ssh.WindowSize, last session.LastTab) (session.ID, error)
}

// tabPrivacy knows which tabs the user keeps from every agent. *session.AgentSessions
// implements it.
type tabPrivacy interface {
	IsKeptPrivate(id session.ID) bool
	KeepPrivacy(id session.ID)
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
	// HostID and Label say which saved host this is, and are empty for none.
	HostID host.ID `json:"hostId,omitempty"`
	Label  string  `json:"label,omitempty"`
	// Directory is where the shell starts, for a tab of the last time.
	Directory string `json:"directory,omitempty"`
}

// TerminalService is the frontend's access to interactive sessions.
//
//	service := NewTerminalService(sessions, relay)
type TerminalService struct {
	sessions terminalSessions
	output   outputCreditor
	// registry is nil when sessions are not registered, as in most tests.
	registry sessionRegistry
	// savedHosts is nil in tests that open no saved host.
	savedHosts savedHostOpener
	// privacy is nil in tests that open no saved host again.
	privacy tabPrivacy
}

// NewTerminalService returns the service that drives sessions and paces their
// output through output.
//
//	application.NewService(NewTerminalService(deps.sessions, deps.terminalRelay))
func NewTerminalService(sessions terminalSessions, output outputCreditor) *TerminalService {
	return &TerminalService{sessions: sessions, output: output}
}

// withRegistry makes the service register the sessions it opens, and list them.
func (t *TerminalService) withRegistry(registry sessionRegistry) *TerminalService {
	t.registry = registry
	return t
}

// withSavedHosts lets the service open saved hosts by ID.
func (t *TerminalService) withSavedHosts(savedHosts savedHostOpener) *TerminalService {
	t.savedHosts = savedHosts
	return t
}

// withPrivacy lets the service know which tabs the user keeps from the agent.
func (t *TerminalService) withPrivacy(privacy tabPrivacy) *TerminalService {
	t.privacy = privacy
	return t
}

// ListSessions returns the live sessions, oldest first, including those the
// interface did not open. Later ones arrive as "session:opened" events.
//
//	entries := service.ListSessions()
func (t *TerminalService) ListSessions() []session.Entry {
	if t.registry == nil {
		return []session.Entry{}
	}
	return t.registry.List()
}

// OpenWithPassword connects and returns the ID of the new session. Its output
// is held back until GrantOutputCredit, so none is lost before the terminal is
// on screen.
//
//	id, err := service.OpenWithPassword(ctx, login)
func (t *TerminalService) OpenWithPassword(ctx context.Context, login PasswordLogin) (session.ID, error) {
	id, err := t.open(ctx, login)
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	return id, nil
}

// OpenSavedHost connects to a saved host with its saved credential, asking the
// user through "credentials:asked" when there is none or the server refuses it.
// Its output is held back as OpenWithPassword does.
//
//	id, err := service.OpenSavedHost(ctx, saved.ID, TerminalSize{Columns: 80, Rows: 24})
func (t *TerminalService) OpenSavedHost(ctx context.Context, id host.ID, size TerminalSize) (session.ID, error) {
	opened, err := t.savedHosts.Open(ctx, id, session.OpenerUser, ssh.WindowSize(size))
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	return opened, nil
}

// ReopenSavedHost is OpenSavedHost for the tab of a session that ended. A tab that the
// user keeps from the agent stays so, and no agent finds the new session before that.
//
//	id, err := service.ReopenSavedHost(ctx, saved.ID, TerminalSize{Columns: 80, Rows: 24}, ended)
func (t *TerminalService) ReopenSavedHost(
	ctx context.Context, id host.ID, size TerminalSize, ended session.ID,
) (session.ID, error) {
	if !t.privacy.IsKeptPrivate(ended) {
		return t.OpenSavedHost(ctx, id, size)
	}
	opened, err := t.savedHosts.OpenPrivate(ctx, id, ssh.WindowSize(size))
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	t.privacy.KeepPrivacy(opened)
	return opened, nil
}

// OpenLastTab is OpenSavedHost for a tab that was there when Pegasus last ran. One that
// the user kept from the agent stays so from the first moment of the session.
//
//	id, err := service.OpenLastTab(ctx, saved.ID, size, session.LastTab{Directory: "/srv"})
func (t *TerminalService) OpenLastTab(
	ctx context.Context, id host.ID, size TerminalSize, last session.LastTab,
) (session.ID, error) {
	opened, err := t.savedHosts.OpenAgain(ctx, id, ssh.WindowSize(size), last)
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	if last.Private {
		t.privacy.KeepPrivacy(opened)
	}
	return opened, nil
}

func (t *TerminalService) open(ctx context.Context, login PasswordLogin) (session.ID, error) {
	request := session.OpenRequest{
		Target: ssh.Target{
			Endpoint: ssh.Endpoint{Address: login.Address, Port: login.Port},
			User:     login.User,
		},
		Credentials: session.TypedPassword{Password: login.Password},
		Size:        ssh.WindowSize(login.Size),
		// It draws the blocks. A saved host has a switch for it, which only
		// OpenSavedHost reads.
		ShellIntegration: login.HostID == "",
		Directory:        login.Directory,
	}
	if t.registry == nil {
		return t.sessions.Open(ctx, request)
	}
	origin := session.Origin{HostID: login.HostID, Label: login.Label, Opener: session.OpenerUser}
	return t.registry.Open(ctx, origin, request)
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

// announceSessions tells the frontend of every session opened, whoever asked.
func announceSessions(registry *session.Registry, emit func(name string, data ...any) bool) {
	registry.OnOpened(func(entry session.Entry) { emit("session:opened", entry) })
}

func terminalFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, ssh.ErrInvalidTarget):
		return codeInvalidTarget
	case errors.Is(err, ssh.ErrUnreachable):
		return codeUnreachable
	case errors.Is(err, ssh.ErrNotSigned):
		return codeHeldKeyUnsigned
	case errors.Is(err, ssh.ErrAuthRejected):
		return codeAuthRejected
	case errors.Is(err, ssh.ErrHostKeyRejected):
		return codeHostKeyRejected
	case errors.Is(err, ssh.ErrShellTimeout):
		return codeShellTimeout
	case errors.Is(err, host.ErrNotFound):
		return codeHostNotFound
	default:
		return codeTerminalFailure
	}
}
