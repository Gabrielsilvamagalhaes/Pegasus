package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const sudoOfDeploy vault.Secret = "s3cret-sudo"

// FakeSystemdHost is the server of the session "s", of the saved host "web". Its sudo wants
// sudoOfDeploy when AsksPassword. Saved is the password in the keyring, and SaveErr fails
// saving one.
type FakeSystemdHost struct {
	AsksPassword bool
	Crashes      bool
	Unsaved      bool
	Saved        vault.Secret
	SaveErr      error
	Err          error
	Refused      []host.ID
	Commands     []string
	Inputs       []string
	Program      session.Program
	Private      []session.ID
}

func (f *FakeSystemdHost) systemdServer(id session.ID) (systemd.Server, error) {
	if id != "s" {
		return nil, session.ErrUnknownSession
	}
	return f, nil
}

func (f *FakeSystemdHost) entry(session.ID) (session.Entry, error) {
	if f.Unsaved {
		return session.Entry{}, nil
	}
	return session.Entry{HostID: "web"}, nil
}

func (f *FakeSystemdHost) SudoPassword(context.Context, host.ID, ssh.Target) (vault.Secret, error) {
	if f.Saved == "" {
		return "", vault.ErrNotFound
	}
	return f.Saved, nil
}

func (f *FakeSystemdHost) NoteRefused(id host.ID) { f.Refused = append(f.Refused, id) }

func (f *FakeSystemdHost) save(_ context.Context, _ host.ID, password vault.Secret) error {
	if f.SaveErr == nil {
		f.Saved = password
	}
	return f.SaveErr
}

func (f *FakeSystemdHost) Exec(_ context.Context, command string) (string, error) {
	f.Commands = append(f.Commands, command)
	switch {
	case f.Err != nil:
		return "", f.Err
	case strings.Contains(command, "sleep 1") && f.Crashes:
		return "failed 2\n", nil
	case strings.Contains(command, "sleep 1"):
		return "fine\n", nil
	case f.AsksPassword:
		return "sudo: a password is required\n\npegasus-exit:1\n", nil
	}
	return "\npegasus-exit:0\n", nil
}

func (f *FakeSystemdHost) ExecInput(_ context.Context, command, input string) (string, error) {
	f.Commands, f.Inputs = append(f.Commands, command), append(f.Inputs, input)
	if input != string(sudoOfDeploy)+"\n" {
		return "Sorry, try again.\n\npegasus-exit:1\n", nil
	}
	return "\npegasus-exit:0\n", nil
}

func (f *FakeSystemdHost) OpenProgram(
	_ context.Context, _ session.ID, program session.Program, command string, _ ssh.WindowSize,
) (session.ID, error) {
	f.Commands, f.Program = append(f.Commands, command), program
	return "p", f.Err
}

func (f *FakeSystemdHost) KeepPrivacy(id session.ID) { f.Private = append(f.Private, id) }

func changeOn(
	t *testing.T, server *FakeSystemdHost, action systemd.Action, password vault.Secret, keep bool,
) (SystemdOutcome, error) {
	t.Helper()
	service := NewSystemdService(server, server, server, server)
	return service.ChangeSystemdService(t.Context(), "s",
		SystemdChange{Action: action, Unit: "nginx.service", Password: password, KeepPassword: keep})
}

func TestSystemdServiceReadsTheServices(t *testing.T) {
	server := &FakeSystemdHost{}
	service := NewSystemdService(server, server, server, server)
	_, err := service.SystemdOverview(t.Context(), "s")
	expectCode(t, err, "systemd.unreadable")
	_, err = service.SystemdOverview(t.Context(), "gone")
	expectCode(t, err, codeSystemdSessionEnded)
	server.Err = ssh.ErrConnectionLost
	_, err = service.SystemdOverview(t.Context(), "s")
	expectCode(t, err, codeSystemdSessionEnded)
	server.Err = errors.New("no channel")
	_, err = service.SystemdOverview(t.Context(), "s")
	expectCode(t, err, codeSystemdUnknown)
}

func TestAServiceIsWatchedAfterItStarts(t *testing.T) {
	for action, want := range map[systemd.Action]systemd.Aftermath{
		systemd.Start: {HasFailed: true, Seconds: 2}, systemd.Restart: {HasFailed: true, Seconds: 2}, systemd.Stop: {}, systemd.Reload: {},
	} {
		outcome, err := changeOn(t, &FakeSystemdHost{Crashes: true}, action, "", false)
		if err != nil || outcome.Aftermath != want {
			t.Errorf("%s = %+v, %v; want %+v", action, outcome, err, want)
		}
	}
}

func TestTheSavedSudoPasswordIsUsedWithoutAsking(t *testing.T) {
	server := &FakeSystemdHost{AsksPassword: true, Saved: sudoOfDeploy}
	if _, err := changeOn(t, server, systemd.Stop, "", false); err != nil {
		t.Errorf("ChangeSystemdService() error = %v", err)
	}
	if !slices.Equal(server.Inputs, []string{"s3cret-sudo\n"}) {
		t.Errorf("gave sudo %q, want the saved password once", server.Inputs)
	}
}

func TestTheUserIsAskedWithoutASavedPasswordThatWorks(t *testing.T) {
	for name, server := range map[string]*FakeSystemdHost{
		"none":       {AsksPassword: true},
		"no host":    {AsksPassword: true, Unsaved: true, Saved: sudoOfDeploy},
		"an old one": {AsksPassword: true, Saved: "old"},
	} {
		_, err := changeOn(t, server, systemd.Stop, "", false)
		expectCode(t, err, "systemd.needs_password")
		if isNoted := len(server.Refused) == 1; isNoted != (name == "an old one") {
			t.Errorf("%s: noted %q as refused", name, server.Refused)
		}
	}
}

func TestATypedPasswordIsTriedOnceAndKeptWhenItWorked(t *testing.T) {
	server := &FakeSystemdHost{AsksPassword: true, Saved: "old"}
	_, err := changeOn(t, server, systemd.Stop, "typo", true)
	expectCode(t, err, "systemd.wrong_password")
	if len(server.Inputs) != 1 || server.Saved != "old" {
		t.Errorf("gave sudo %q and keeps %q, want one try and nothing new", server.Inputs, string(server.Saved))
	}
	if _, err := changeOn(t, server, systemd.Stop, sudoOfDeploy, false); err != nil || server.Saved != "old" {
		t.Errorf("error = %v, keeps %q; want nothing saved without asking", err, string(server.Saved))
	}
	if _, err := changeOn(t, server, systemd.Stop, sudoOfDeploy, true); err != nil || server.Saved != sudoOfDeploy {
		t.Errorf("error = %v, keeps %q; want the password saved", err, string(server.Saved))
	}
}

func TestAPasswordThatCannotBeSavedDoesNotUndoTheChange(t *testing.T) {
	server := &FakeSystemdHost{AsksPassword: true, SaveErr: errors.New("the disk is full")}
	outcome, err := changeOn(t, server, systemd.Stop, sudoOfDeploy, true)
	if err != nil || outcome.KeepFailure != codeSudoStorage {
		t.Errorf("ChangeSystemdService() = %+v, %v; want only the password to fail", outcome, err)
	}
}

func TestChangesThatNeverReachTheServer(t *testing.T) {
	server := &FakeSystemdHost{}
	_, err := changeOn(t, server, systemd.Stop, "two\nlines", false)
	expectCode(t, err, codeSudoInvalidPassword)
	_, err = NewSystemdService(server, server, server, server).ChangeSystemdService(t.Context(), "gone", SystemdChange{})
	expectCode(t, err, codeSystemdSessionEnded)
	if len(server.Commands) != 0 {
		t.Errorf("ran %q, want nothing", server.Commands)
	}
}

func TestTheLogOfAServiceOpensPrivate(t *testing.T) {
	server := &FakeSystemdHost{}
	service := NewSystemdService(server, server, server, server)
	opened, err := service.FollowSystemdLogs(t.Context(), "s", "nginx.service", "nginx", TerminalSize{Columns: 80, Rows: 24})
	if err != nil || opened != "p" || server.Program != (session.Program{Kind: "service-logs", Name: "nginx"}) {
		t.Errorf("FollowSystemdLogs() = %q, %v with %+v; want the log of nginx", opened, err, server.Program)
	}
	if !slices.Equal(server.Private, []session.ID{"p"}) {
		t.Errorf("kept %q private, want the new tab", server.Private)
	}
	_, err = service.FollowSystemdLogs(t.Context(), "s", "nginx", "nginx", TerminalSize{})
	expectCode(t, err, "systemd.invalid_unit")
	server.Err = errors.New("no channel")
	_, err = service.FollowSystemdLogs(t.Context(), "s", "nginx.service", "nginx", TerminalSize{})
	expectCode(t, err, codeSystemdUnknown)
	if len(server.Private) != 1 {
		t.Errorf("kept %q private, want nothing more", server.Private)
	}
}
