package ssh_test

import (
	"errors"
	"io"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func openShell(t *testing.T, server *sshtest.LoopbackServer) ssh.Shell {
	t.Helper()
	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
	connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	shell, err := connection.OpenShell(t.Context(), ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatalf("OpenShell() error = %v", err)
	}
	return shell
}

func typeInto(t *testing.T, shell ssh.Shell, text string) {
	t.Helper()
	if _, err := io.WriteString(shell, text); err != nil {
		t.Fatalf("Write(%q) error = %v", text, err)
	}
}

func TestShellCarriesInputAndOutput(t *testing.T) {
	shell := openShell(t, newServer(t))
	typeInto(t, shell, "hello")
	echoed := make([]byte, 5)
	if _, err := io.ReadFull(shell, echoed); err != nil || string(echoed) != "hello" {
		t.Errorf("Read() = %q, %v, want %q", echoed, err, "hello")
	}
}

func TestShellResizesRemotePTY(t *testing.T) {
	server := newServer(t)
	shell := openShell(t, server)
	if err := shell.Resize(ssh.WindowSize{Columns: 132, Rows: 43}); err != nil {
		t.Fatalf("Resize() error = %v", err)
	}
	for _, want := range [][2]uint32{{80, 24}, {132, 43}} {
		if got := <-server.Sizes; got != want {
			t.Errorf("remote PTY size = %v, want %v", got, want)
		}
	}
}

func TestShellRejectsImpossibleSize(t *testing.T) {
	shell := openShell(t, newServer(t))
	for _, size := range []ssh.WindowSize{{Columns: 0, Rows: 24}, {Columns: 80, Rows: 65536}} {
		if err := shell.Resize(size); err == nil {
			t.Errorf("Resize(%+v) error = nil, want an error", size)
		}
	}
}

func TestShellWaitTellsExitFromLostConnection(t *testing.T) {
	for typed, want := range map[string]error{"exit\n": nil, "drop\n": ssh.ErrConnectionLost} {
		shell := openShell(t, newServer(t))
		typeInto(t, shell, typed)
		if _, err := io.Copy(io.Discard, shell); err != nil {
			t.Errorf("reading after %q: error = %v", typed, err)
		}
		if err := shell.Wait(); !errors.Is(err, want) {
			t.Errorf("Wait() after %q = %v, want %v", typed, err, want)
		}
	}
}
