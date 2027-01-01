package systemd_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
)

func TestActRunsSystemctl(t *testing.T) {
	server := &FakeSystemdServer{Output: "\npegasus-exit:0\n"}
	if err := systemd.Act(t.Context(), server, systemd.Restart, `a\x2db@1.service`, ""); err != nil {
		t.Fatalf("Act() error = %v", err)
	}
	if !strings.HasSuffix(server.Commands[0], `' silent restart 'a\x2db@1.service'`) || len(server.Inputs) != 0 {
		t.Errorf("ran %q with input %q, want a restart without input", server.Commands, server.Inputs)
	}
}

func TestActGivesThePasswordOnlyAsInput(t *testing.T) {
	server := &FakeSystemdServer{Output: "\npegasus-exit:0\n"}
	if err := systemd.Act(t.Context(), server, systemd.Stop, "nginx.service", "s3cret"); err != nil {
		t.Fatalf("Act() error = %v", err)
	}
	if !strings.HasSuffix(server.Commands[0], "' withPassword stop 'nginx.service'") || strings.Contains(server.Commands[0], "s3cret") {
		t.Errorf("ran %q, want a stop without the password in it", server.Commands)
	}
	if len(server.Inputs) != 1 || server.Inputs[0] != "s3cret\n" {
		t.Errorf("gave %q, want the password", server.Inputs)
	}
}

func TestActTellsWhyItFailed(t *testing.T) {
	const lecture = "We trust you have received the usual lecture from the local System\nAdministrator.\n\n"
	for _, each := range []struct {
		name, output string
		want         systemd.FailureKind
		message      string
	}{
		{"sudo asks", "sudo: a password is required", systemd.NeedsPassword, ""},
		{"sudo-rs asks", "sudo: interactive authentication is required", systemd.NeedsPassword, ""},
		{"wrong password", lecture + "Sorry, try again.\nsudo: no password was provided\nsudo: 1 incorrect password attempt", systemd.WrongPassword, ""},
		{"wrong password, sudo-rs", "sudo: Authentication failed, try again.\nsudo: interactive authentication is required", systemd.WrongPassword, ""},
		{"not in sudoers", "deploy is not in the sudoers file.\nThis incident has been reported to the administrator.", systemd.NoSudo, ""},
		{"other commands only", "Sorry, user deploy is not allowed to execute '/usr/bin/systemctl stop a.service' as root on web.", systemd.NoSudo, ""},
		{"not in sudoers, sudo-rs", "sudo: I'm sorry deploy. I'm afraid I can't do that", systemd.NoSudo, ""},
		{"no sudo", "sh: 1: sudo: not found", systemd.NoSudo, ""},
		{
			"bad file", lecture + "Failed to stop a.service: Unit a.service has a bad unit file setting.\nSee system logs and 'systemctl status a.service' for details.",
			systemd.Refused, "Failed to stop a.service: Unit a.service has a bad unit file setting.",
		},
		{"anything else", "first\nthe reason\n\n", systemd.Refused, "the reason"},
	} {
		t.Run(each.name, func(t *testing.T) {
			server := &FakeSystemdServer{Output: each.output + "\npegasus-exit:1\n"}
			expectKind(t, systemd.Act(t.Context(), server, systemd.Stop, "a.service", ""), each.want, each.message)
		})
	}
	expectKind(t, systemd.Act(t.Context(), &FakeSystemdServer{Output: "half"}, systemd.Stop, "a.service", ""), systemd.Unreadable, "")
}

func TestNothingRunsForAnInvalidName(t *testing.T) {
	server := &FakeSystemdServer{}
	for _, unit := range []systemd.UnitName{
		"", "nginx", "nginx.timer", "--now.service", "a b.service", "a'b.service", "a;reboot.service", "a$(x).service", "a\n.service", "../a.service",
		systemd.UnitName(strings.Repeat("a", 260) + ".service"),
	} {
		expectKind(t, systemd.Act(t.Context(), server, systemd.Stop, unit, ""), systemd.InvalidUnit, string(unit))
		_, err := systemd.Watch(t.Context(), server, unit)
		expectKind(t, err, systemd.InvalidUnit, string(unit))
		_, err = systemd.LogsCommand(unit)
		expectKind(t, err, systemd.InvalidUnit, string(unit))
	}
	expectKind(t, systemd.Act(t.Context(), server, "kill", "a.service", ""), systemd.Refused,
		`unknown action "kill": expected start, stop, restart or reload`)
	if len(server.Commands) != 0 {
		t.Errorf("ran %q, want nothing", server.Commands)
	}
}

func TestWatchTellsWhenAServiceFailed(t *testing.T) {
	for output, want := range map[string]systemd.Aftermath{
		"fine\n": {}, "failed 2\n": {HasFailed: true, Seconds: 2},
	} {
		got, err := systemd.Watch(t.Context(), &FakeSystemdServer{Output: output}, "a.service")
		if err != nil || got != want {
			t.Errorf("Watch() with %q = %+v, %v; want %+v", output, got, err, want)
		}
	}
	lost := errors.New("connection lost")
	if _, err := systemd.Watch(t.Context(), &FakeSystemdServer{Err: lost}, "a.service"); !errors.Is(err, lost) {
		t.Errorf("Watch() error = %v, want the one of the connection", err)
	}
}

func TestLogsCommandFollowsTheService(t *testing.T) {
	command, err := systemd.LogsCommand("postgresql@16-main.service")
	if err != nil || !strings.HasSuffix(command, " 'postgresql@16-main.service'") || !strings.Contains(command, "--lines=200 --follow") {
		t.Errorf("LogsCommand() = %q, %v; want it to follow the service", command, err)
	}
}
