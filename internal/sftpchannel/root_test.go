package sftpchannel_test

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const rootPassword vault.Secret = "open sesame"

// fakeSudo asks as sudo does with -n, and with -S three times. What it reads goes to the
// file "typed" beside it.
const fakeSudo = `#!/bin/sh
here=$(dirname "$0")
if [ "$2" = -n ]; then
  [ -e "$here/free" ] || { echo "sudo: a password is required" >&2; exit 1; }
  shift 2; exec "$@"
fi
prompt=$4; shift 4
if [ -e "$here/free" ]; then exec "$@"; fi
for try in 1 2 3; do
  printf %s "$prompt" >&2
  IFS= read -r typed || exit 1
  printf '%s\n' "$typed" >> "$here/typed"
  if [ "$typed" = "open sesame" ]; then
    [ -e "$here/closed" ] && { echo "Sorry, user u is not allowed to execute '$*' as root on h." >&2; exit 1; }
    exec "$@"
  fi
  echo "Sorry, try again." >&2
done
exit 1
`

// FakeSudoServer runs what it is asked on this computer, with a sudo that makes nobody root.
type FakeSudoServer struct {
	folder string
	// Last is the last command.
	Last string
}

func newFakeSudoServer(t *testing.T, flags ...string) *FakeSudoServer {
	t.Helper()
	server := &FakeSudoServer{folder: t.TempDir()}
	if err := os.WriteFile(filepath.Join(server.folder, "sudo"), []byte(fakeSudo), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, flag := range flags {
		if err := os.WriteFile(filepath.Join(server.folder, flag), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return server
}

func (f *FakeSudoServer) run(ctx context.Context, command string) (io.ReadWriteCloser, error) {
	f.Last = command
	near, far := net.Pipe()
	shell := exec.CommandContext(ctx, "sh", "-c", command)
	shell.Env = []string{"PATH=" + f.folder + ":" + os.Getenv("PATH")}
	shell.Stdout, shell.WaitDelay = far, time.Second
	input, err := shell.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := shell.Start(); err != nil {
		return nil, err
	}
	go func() { _, _ = io.Copy(input, far); _ = input.Close() }()
	go func() { _ = shell.Wait(); _ = far.Close() }()
	return near, nil
}

func (f *FakeSudoServer) typed(t *testing.T) string {
	t.Helper()
	typed, err := os.ReadFile(filepath.Join(f.folder, "typed"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(typed)
}

// rootChannels are those of a live session whose server answers commands with run.
func rootChannels(
	t *testing.T, run func(context.Context, string) (io.ReadWriteCloser, error),
) (sftpchannel.Sessions, session.ID) {
	t.Helper()
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell(), Stream: run}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	id, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatal(err)
	}
	return sftpchannel.NewSessions(registry), id
}

func TestARootCommandGetsItsInputAndNotThePassword(t *testing.T) {
	for name, flags := range map[string][]string{"sudo asks": nil, "sudo asks nobody": {"free"}} {
		server := newFakeSudoServer(t, flags...)
		channels, id := rootChannels(t, server.run)
		answer, err := channels.RunAsRoot(t.Context(), id, rootPassword, "{ cat; echo 'it is' said; false; }", []byte("a\nb"))
		if err != nil || answer.Status != 1 || answer.Output != "a\nbit is said\n" {
			t.Errorf("%s: RunAsRoot() = %+v, %v", name, answer, err)
		}
		if strings.Contains(server.Last, string(rootPassword)) {
			t.Errorf("%s: the command line has the password", name)
		}
	}
}

func TestSudoSaysWhyItRunsNothing(t *testing.T) {
	cases := map[string]struct {
		flags    []string
		password vault.Secret
		want     error
		typed    string
	}{
		"no password given": {nil, "", sftpchannel.ErrSudoPasswordNeeded, ""},
		"a wrong password":  {nil, "nope", sftpchannel.ErrSudoRefused, "nope\n"},
		// The refusal repeats the whole command, with the halves of its marks.
		"a user without the right": {[]string{"closed"}, rootPassword, sftpchannel.ErrSudoNotAllowed, "open sesame\n"},
	}
	for name, tc := range cases {
		server := newFakeSudoServer(t, tc.flags...)
		channels, id := rootChannels(t, server.run)
		if _, err := channels.RunAsRoot(t.Context(), id, tc.password, "true", nil); !errors.Is(err, tc.want) {
			t.Errorf("%s: RunAsRoot() error = %v, want %v", name, err, tc.want)
		}
		if typed := server.typed(t); typed != tc.typed {
			t.Errorf("%s: sudo read %q, want %q", name, typed, tc.typed)
		}
	}
}

func TestAServerWithoutSudoIsToldWithItsWords(t *testing.T) {
	channels, id := rootChannels(t, func(context.Context, string) (io.ReadWriteCloser, error) {
		return struct {
			io.Reader
			io.WriteCloser
		}{strings.NewReader("sh: sudo: not found\n"), lateStream{closed: make(chan struct{})}}, nil
	})
	_, err := channels.OpenAsRoot(t.Context(), id, "")
	if failure, is := errors.AsType[*sftpchannel.SudoFailure](err); !is || failure.Reason != "sh: sudo: not found" {
		t.Errorf("OpenAsRoot() error = %v, want the words of the server", err)
	}
	if _, err := channels.OpenAsRoot(t.Context(), "gone", ""); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("OpenAsRoot() error = %v, want ErrUnknownSession", err)
	}
}

func TestSudoThatNeverAnswersHoldsNobodyUp(t *testing.T) {
	stream := silentStream{forever: make(chan struct{})}
	defer close(stream.forever)
	channels, id := rootChannels(t, func(context.Context, string) (io.ReadWriteCloser, error) { return stream, nil })
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := channels.OpenAsRoot(ctx, id, rootPassword); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("OpenAsRoot() error = %v, want the end of the context", err)
	}
}

// markPrinted finds the halves of the marks that a command prints, the ready one first.
var markPrinted = regexp.MustCompile(`printf %s%s (\w+) (\w+)`)

func TestSFTPStartsOnlyAfterTheReadyMark(t *testing.T) {
	server := &sftpchanneltest.FakeSFTPServer{}
	server.Start(t)
	channels, id := rootChannels(t, func(_ context.Context, command string) (io.ReadWriteCloser, error) {
		mark := markPrinted.FindStringSubmatch(command)
		near, far := net.Pipe()
		go func() {
			_, _ = io.WriteString(far, "a greeting\n"+mark[1]+mark[2])
			go func() { _, _ = io.Copy(server.Near, far) }()
			_, _ = io.Copy(far, server.Near)
		}()
		return near, nil
	})
	client, err := channels.OpenAsRoot(t.Context(), id, "")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Cut()
	if _, err := client.Lstat("/"); err != nil {
		t.Errorf("Lstat() error = %v", err)
	}
}

func TestAServerWhoseSFTPProgramIsNowhereOffersNone(t *testing.T) {
	channels, id := rootChannels(t, func(_ context.Context, command string) (io.ReadWriteCloser, error) {
		marks := markPrinted.FindAllStringSubmatch(command, 2)
		near, far := net.Pipe()
		go func() { _, _ = io.WriteString(far, marks[1][1]+marks[1][2]) }()
		return near, nil
	})
	if _, err := channels.OpenAsRoot(t.Context(), id, ""); !errors.Is(err, sftpchannel.ErrNoSFTP) {
		t.Errorf("OpenAsRoot() error = %v, want ErrNoSFTP", err)
	}
}
