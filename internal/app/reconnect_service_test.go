package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeLostTabs is everything a reconnection touches, and records it.
type FakeLostTabs struct {
	Err      error
	KeptTab  session.ID
	Wanted   []session.Reconnection
	Origins  []session.Origin
	Requests []session.OpenRequest
	Kept     []session.ID
	Resumed  []session.ID
	Checked  []ssh.Endpoint
}

func (f *FakeLostTabs) IsKeptPrivate(id session.ID) bool { return id == f.KeptTab }

func (f *FakeLostTabs) KeepPrivacy(id session.ID) { f.Kept = append(f.Kept, id) }

func (f *FakeLostTabs) Reach(_ context.Context, server ssh.Endpoint) error {
	f.Checked = append(f.Checked, server)
	return f.Err
}

func (f *FakeLostTabs) resumeForwards(_ context.Context, ended session.ID) {
	f.Resumed = append(f.Resumed, ended)
}

// FakeHostReconnector records in the FakeLostTabs what it is asked to open.
type FakeHostReconnector struct{ *FakeLostTabs }

func (f FakeHostReconnector) Open(_ context.Context, wanted session.Reconnection) (session.ID, error) {
	f.Wanted = append(f.Wanted, wanted)
	return "new", f.Err
}

// FakeTypedServers does it for the servers that are not saved.
type FakeTypedServers struct{ *FakeLostTabs }

func (f FakeTypedServers) Open(
	_ context.Context, origin session.Origin, request session.OpenRequest,
) (session.ID, error) {
	f.Origins, f.Requests = append(f.Origins, origin), append(f.Requests, request)
	return "new", f.Err
}

func (f FakeTypedServers) List() []session.Entry { return nil }

// FakeQuestioner stands for the questions to the user.
type FakeQuestioner struct{ session.CredentialPrompter }

func reconnectOver(fake *FakeLostTabs) *ReconnectService {
	return NewReconnectService(FakeHostReconnector{fake}, FakeTypedServers{fake}, fake, fake, fake, FakeQuestioner{})
}

func lostTab() LostTab {
	return LostTab{SessionID: "old", Size: TerminalSize{Columns: 80, Rows: 24}, Directory: "/srv/app"}
}

func TestReconnectHostGivesTheNewSessionWhatTheLostOneHad(t *testing.T) {
	fake := &FakeLostTabs{KeptTab: "old"}
	id, err := reconnectOver(fake).ReconnectHost(t.Context(), "h1", lostTab(), "typed")
	want := session.Reconnection{
		HostID: "h1", Lost: "old", Private: true, Size: ssh.WindowSize{Columns: 80, Rows: 24}, Directory: "/srv/app", Secret: "typed",
	}
	if err != nil || id != "new" || fake.Wanted[0] != want {
		t.Errorf("ReconnectHost() = %q, %v, asked for another session than wanted", id, err)
	}
	if !slices.Equal(fake.Kept, []session.ID{"new"}) || !slices.Equal(fake.Resumed, []session.ID{"old"}) {
		t.Errorf("kept %v private and resumed the forwards of %v, want new and old", fake.Kept, fake.Resumed)
	}
}

func TestOnlyAReconnectionThatTheUserAskedForAsksThem(t *testing.T) {
	fake := &FakeLostTabs{}
	service := reconnectOver(fake)
	if _, err := service.AskAndReconnectHost(t.Context(), "h1", lostTab()); err != nil {
		t.Fatalf("AskAndReconnectHost() error = %v", err)
	}
	if _, err := service.ReconnectHost(t.Context(), "h1", lostTab(), ""); err != nil {
		t.Fatalf("ReconnectHost() error = %v", err)
	}
	if fake.Wanted[0].Prompter == nil || fake.Wanted[1].Prompter != nil {
		t.Error("the user is asked by the wrong call, want only by AskAndReconnectHost")
	}
}

func TestReconnectTypedOpensTheSameServer(t *testing.T) {
	fake := &FakeLostTabs{}
	id, err := reconnectOver(fake).ReconnectTyped(t.Context(), passwordLogin(), lostTab())
	if err != nil || id != "new" {
		t.Fatalf("ReconnectTyped() = %q, %v", id, err)
	}
	want := session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 2222}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "s3cret"}, Size: ssh.WindowSize{Columns: 80, Rows: 24},
		ShellIntegration: true, Directory: "/srv/app",
	}
	if fake.Requests[0] != want || fake.Origins[0] != (session.Origin{Opener: session.OpenerUser, Replaces: "old"}) {
		t.Errorf("opened %+v for another request than wanted", fake.Origins[0])
	}
	if len(fake.Kept) != 0 || len(fake.Resumed) != 1 {
		t.Errorf("kept %v private, resumed %v; want a shared tab and its forwards", fake.Kept, fake.Resumed)
	}
}

func TestAFailedReconnectionKeepsItsCodeAndStartsNoForward(t *testing.T) {
	cases := map[ErrorCode]error{
		"terminal.unreachable":        ssh.ErrUnreachable,
		"terminal.auth_rejected":      ssh.ErrAuthRejected,
		"reconnect.credential_needed": &session.CredentialNeededError{},
	}
	for want, cause := range cases {
		fake := &FakeLostTabs{Err: fmt.Errorf("open: %w", cause), KeptTab: "old"}
		_, err := reconnectOver(fake).ReconnectHost(t.Context(), "h1", lostTab(), "")
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("ReconnectHost() error = %v, want code %q", err, want)
		}
		if len(fake.Resumed)+len(fake.Kept) != 0 {
			t.Errorf("resumed %v and kept %v after a failure, want none", fake.Resumed, fake.Kept)
		}
	}
}

func TestCheckServerOnlyLooksWhetherItAnswers(t *testing.T) {
	fake := &FakeLostTabs{Err: ssh.ErrUnreachable}
	err := reconnectOver(fake).CheckServer(t.Context(), "203.0.113.7", 22)
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != codeUnreachable {
		t.Errorf("CheckServer() error = %v, want code %q", err, codeUnreachable)
	}
	fake.Err = nil
	if err := reconnectOver(fake).CheckServer(t.Context(), "203.0.113.7", 22); err != nil {
		t.Errorf("CheckServer() error = %v, want nil", err)
	}
	if len(fake.Requests) != 0 || fake.Checked[0] != (ssh.Endpoint{Address: "203.0.113.7", Port: 22}) {
		t.Errorf("checked %v and opened %d sessions, want the address and none", fake.Checked, len(fake.Requests))
	}
}
