package session_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// installRun puts one new key on a server that prints says.
type installRun struct {
	trialRun
	saved host.Authentication
	says  string
	made  session.MadeKey
	// command is what the server was asked to run.
	command string
}

func (r *installRun) install(t *testing.T, candidate session.HostCandidate) error {
	t.Helper()
	folder := FakeKeyFolder{}
	maker := session.NewKeyMaker(&folder, &r.secrets)
	made, err := maker.Make(wishedKey())
	if err != nil {
		t.Fatal(err)
	}
	r.made, r.files.Files = made, map[string][]byte{made.Path: folder.Private["id_web"]}
	connection := &sshtest.FakeConnection{ExecOutput: r.says}
	r.dialer.Connection = connection
	sources := session.KeySources{Files: &r.files, Held: r.held, Made: maker}
	trials := session.NewHostTrials(&r.dialer, FakeSavedHosts{}, sources, &r.secrets)
	err = session.NewKeyInstalls(FakeHostAuthentications{Current: r.saved}, trials).Install(t.Context(), made.Path, candidate)
	r.command = strings.Join(connection.Commands, "\n")
	return err
}

func TestANewKeyIsPutOnTheServerAndTried(t *testing.T) {
	typed := savedCandidate()
	typed.Password = "typed"
	saved := savedCandidate()
	saved.Authentication = host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/id_web"}
	for want, candidate := range map[ssh.Password]session.HostCandidate{"typed": typed, "saved": saved} {
		run := installRun{says: "Welcome\npegasus-key-added\n", saved: host.Authentication{Method: host.PasswordAuth}}
		run.secrets.Password = "saved"
		if err := run.install(t, candidate); err != nil {
			t.Fatalf("Install() error = %v", err)
		}
		if len(run.dialer.Credentials) != 2 || run.dialer.Credentials[0] != want {
			t.Errorf("the server was not entered with the %q password and then the key", string(want))
		}
		if _, isKey := run.dialer.Credentials[1].(ssh.PrivateKey); !isKey {
			t.Errorf("tried with %T, want ssh.PrivateKey", run.dialer.Credentials[1])
		}
		if !strings.HasSuffix(run.command, "' sh '"+run.made.Line+"'") {
			t.Errorf("command = %s", run.command)
		}
	}
}

func assertInstallError(t *testing.T, err error, code string) {
	t.Helper()
	var failure *session.KeyInstallError
	if !errors.As(err, &failure) || failure.FailureCode() != code {
		t.Errorf("Install() error = %v, want %s", err, code)
	}
}

func TestAnInstallSaysWhereItStopped(t *testing.T) {
	denied := installRun{says: "touch: cannot touch '.ssh/authorized_keys': Permission denied\n"}
	candidate := savedCandidate()
	candidate.Password = "typed"
	err := denied.install(t, candidate)
	assertInstallError(t, err, "keyauth.install_failed")
	if !strings.Contains(err.Error(), "Permission denied") || len(denied.dialer.Credentials) != 1 {
		t.Errorf("error = %v after %d logins, want what the server said after 1", err, len(denied.dialer.Credentials))
	}
	refused := installRun{says: "pegasus-key-added\n"}
	refused.dialer.Failures = []error{nil, ssh.ErrAuthRejected}
	assertInstallError(t, refused.install(t, candidate), "keyauth.install_refused")
	wrong := installRun{}
	wrong.dialer.Failures = []error{ssh.ErrAuthRejected}
	assertInstallError(t, wrong.install(t, candidate), "keyauth.install_login")
}

func TestAnInstallWithoutALoginAsksForThePassword(t *testing.T) {
	added := savedCandidate()
	added.ID = ""
	for _, candidate := range []session.HostCandidate{savedCandidate(), added} {
		run := installRun{saved: host.Authentication{Method: host.PasswordAuth}}
		if err := run.install(t, candidate); !errors.Is(err, session.ErrNoTrialPassword) {
			t.Errorf("Install() error = %v, want ErrNoTrialPassword", err)
		}
	}
}

// The command runs in a real shell, with a folder in place of the home on the server.
func TestTheInstallCommandAddsOneLine(t *testing.T) {
	run := installRun{says: "pegasus-key-added\n"}
	candidate := savedCandidate()
	candidate.Password = "typed"
	if err := run.install(t, candidate); err != nil {
		t.Fatal(err)
	}
	line := run.made.Line + "\n"
	for before, want := range map[string]string{
		"": line, "other": "other\n" + line, "other\n": "other\n" + line, line + "other\n": line + "other\n",
	} {
		home := t.TempDir()
		file := filepath.Join(home, ".ssh", "authorized_keys")
		if before != "" {
			writeUnder(t, file, before)
		}
		for range 2 {
			command := exec.CommandContext(t.Context(), "sh", "-c", run.command)
			command.Env = append(os.Environ(), "HOME="+home)
			if output, err := command.CombinedOutput(); err != nil || string(output) != "pegasus-key-added\n" {
				t.Fatalf("the command printed %q, %v", output, err)
			}
		}
		if after, err := os.ReadFile(file); err != nil || string(after) != want {
			t.Errorf("from %q to %q, %v; want %q", before, after, err, want)
		}
	}
}

func writeUnder(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
