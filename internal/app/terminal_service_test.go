package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func passwordLogin() PasswordLogin {
	return PasswordLogin{
		Address: "203.0.113.7", Port: 2222, User: "deploy", Password: "s3cret", Size: TerminalSize{Columns: 80, Rows: 24},
	}
}

func TestOpenWithPasswordBuildsTheRequest(t *testing.T) {
	sessions := &FakeTerminalSessions{}
	id, err := NewTerminalService(sessions, nil).OpenWithPassword(t.Context(), passwordLogin())
	if err != nil || id != "fake-session" {
		t.Fatalf("OpenWithPassword() = %q, %v, want %q", id, err, "fake-session")
	}
	want := session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 2222}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "s3cret"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},

		ShellIntegration: true,
	}
	if sessions.Opened[0] != want {
		t.Errorf("open request = %+v, want %+v", sessions.Opened[0], want)
	}
}

func TestOpenWithPasswordLeavesTheShellOfASavedHostAlone(t *testing.T) {
	sessions := &FakeTerminalSessions{}
	login := passwordLogin()
	login.HostID = "h1"
	if _, err := NewTerminalService(sessions, nil).OpenWithPassword(t.Context(), login); err != nil {
		t.Fatalf("OpenWithPassword() error = %v", err)
	}
	if sessions.Opened[0].ShellIntegration {
		t.Error("shell integration is on, want off: the switch of the host was not read")
	}
}

func TestOpenWithPasswordCodesFailures(t *testing.T) {
	cases := map[ErrorCode]error{
		"terminal.invalid_target":    ssh.ErrInvalidTarget,
		"terminal.unreachable":       ssh.ErrUnreachable,
		"terminal.auth_rejected":     ssh.ErrAuthRejected,
		"terminal.host_key_rejected": ssh.ErrHostKeyRejected,
		"terminal.shell_timeout":     ssh.ErrShellTimeout,
		"terminal.unknown":           errors.New("boom"),
	}
	for want, cause := range cases {
		sessions := &FakeTerminalSessions{Err: fmt.Errorf("open: %w", cause)}
		_, err := NewTerminalService(sessions, nil).OpenWithPassword(t.Context(), passwordLogin())
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("OpenWithPassword() error = %v, want code %q", err, want)
		}
	}
}

func TestPasswordLoginDecodesThePasswordAndNeverEncodesIt(t *testing.T) {
	var login PasswordLogin
	if err := json.Unmarshal([]byte(`{"password":"s3cret"}`), &login); err != nil || string(login.Password) != "s3cret" {
		t.Fatalf("decoded password differs from the one sent, error %v", err)
	}
	encoded, err := json.Marshal(login)
	if err != nil || strings.Contains(string(encoded), "s3cret") {
		t.Errorf("json = %s, %v, want it without the password", encoded, err)
	}
}

func TestWriteAndResizeReachTheSession(t *testing.T) {
	sessions := &FakeTerminalSessions{}
	service := NewTerminalService(sessions, nil)
	if err := service.Write("fake-session", []byte("ls\r")); err != nil || string(sessions.Typed) != "ls\r" {
		t.Errorf("Write() typed %q, error %v, want %q", sessions.Typed, err, "ls\r")
	}
	size := TerminalSize{Columns: 120, Rows: 40}
	if err := service.Resize("fake-session", size); err != nil || sessions.Sizes[0] != ssh.WindowSize(size) {
		t.Errorf("Resize() sizes %v, error %v, want %v", sessions.Sizes, err, size)
	}
}

func TestCloseIgnoresOnlySessionsAlreadyEnded(t *testing.T) {
	broken := errors.New("broken")
	for cause, want := range map[error]error{session.ErrUnknownSession: nil, broken: broken} {
		service := NewTerminalService(&FakeTerminalSessions{Err: cause}, nil)
		if err := service.Close("fake-session"); !errors.Is(err, want) {
			t.Errorf("Close() error = %v when the session returns %v, want %v", err, cause, want)
		}
	}
}

func TestShutdownClosesEverySession(t *testing.T) {
	sessions := &FakeTerminalSessions{}
	if err := NewTerminalService(sessions, nil).ServiceShutdown(); err != nil || !sessions.ClosedAll {
		t.Errorf("ServiceShutdown() error = %v, closed all = %t, want nil and true", err, sessions.ClosedAll)
	}
}

// FakeSessionRegistry records the origins it is given.
type FakeSessionRegistry struct {
	Origins []session.Origin
	Entries []session.Entry
}

func (f *FakeSessionRegistry) Open(
	_ context.Context, origin session.Origin, _ session.OpenRequest,
) (session.ID, error) {
	f.Origins = append(f.Origins, origin)
	return "registered", nil
}

func (f *FakeSessionRegistry) List() []session.Entry { return f.Entries }

func TestOpenWithPasswordRegistersTheHostAndTheUser(t *testing.T) {
	registry := &FakeSessionRegistry{Entries: []session.Entry{{SessionID: "registered"}}}
	service := NewTerminalService(&FakeTerminalSessions{}, nil).withRegistry(registry)
	login := passwordLogin()
	login.HostID, login.Label = "h1", "web-1"
	id, err := service.OpenWithPassword(t.Context(), login)
	want := session.Origin{HostID: "h1", Label: "web-1", Opener: session.OpenerUser}
	if err != nil || id != "registered" || registry.Origins[0] != want {
		t.Errorf("OpenWithPassword() = %q, %v, origins %+v, want %+v", id, err, registry.Origins, want)
	}
	if listed := service.ListSessions(); len(listed) != 1 || listed[0].SessionID != "registered" {
		t.Errorf("ListSessions() = %+v, want the registered one", listed)
	}
}

func TestListSessionsWithoutARegistryIsEmpty(t *testing.T) {
	listed := NewTerminalService(&FakeTerminalSessions{}, nil).ListSessions()
	if listed == nil || len(listed) != 0 {
		t.Errorf("ListSessions() = %v, want an empty list", listed)
	}
}
