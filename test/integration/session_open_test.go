//go:build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// recordingVerifier accepts every host key and keeps the last one presented.
type recordingVerifier struct {
	presented ssh.HostKey
}

func (r *recordingVerifier) VerifyHostKey(_ context.Context, _ ssh.Endpoint, key ssh.HostKey) error {
	r.presented = key
	return nil
}

type openedShell struct {
	sessions *session.Service
	observer *sessiontest.FakeObserver
	id       session.ID
}

func openShell(t *testing.T, server *Server, user string, verifier ssh.HostKeyVerifier) openedShell {
	t.Helper()
	observer := sessiontest.NewFakeObserver()
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier)
	sessions := session.NewService(dialer, observer)
	t.Cleanup(sessions.CloseAll)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	id, err := sessions.Open(ctx, session.OpenRequest{
		Target:      server.Target(user),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() as %q error = %v", user, err)
	}
	return openedShell{sessions: sessions, observer: observer, id: id}
}

func (o openedShell) enter(t *testing.T, line string) {
	t.Helper()
	if err := o.sessions.Write(o.id, []byte(line+"\r")); err != nil {
		t.Fatalf("Write(%q) error = %v", line, err)
	}
}

func (o openedShell) expect(t *testing.T, wanted string) {
	t.Helper()
	check(t, WaitFor(t.Context(), fmt.Sprintf("output %q", wanted), func(context.Context) error {
		if output := o.observer.Output(); !strings.Contains(output, wanted) {
			return fmt.Errorf("got output %q", output)
		}
		return nil
	}))
}

func (o openedShell) expectEnd(t *testing.T, wanted session.EndReason) {
	t.Helper()
	// t.Context() ends only after the test returns, so it cannot bound a wait.
	limit := time.After(waitLimit)
	select {
	case reason := <-o.observer.Ended:
		if reason != wanted {
			t.Errorf("session ended with %q, want %q", reason, wanted)
		}
	case <-limit:
		t.Fatalf("session did not end within %s, want %q", waitLimit, wanted)
	}
}

// The wanted text of each command differs from what is typed, so the echo of
// the terminal cannot satisfy it.
func TestSessionOpenRunsACommand(t *testing.T) {
	server := Start(t.Context(), t)
	for _, user := range []string{PasswordUser, ZshUser} {
		shell := openShell(t, server, user, ssh.AcceptAnyHostKey{})
		shell.enter(t, "echo $((6*7))-$(whoami)")
		shell.expect(t, "42-"+user)
		shell.enter(t, "exit")
		shell.expectEnd(t, session.EndExited)
	}
}

func TestSessionOpenSudoAsksForThePassword(t *testing.T) {
	server := Start(t.Context(), t)
	shell := openShell(t, server, SudoUser, ssh.AcceptAnyHostKey{})
	shell.enter(t, `sudo sh -c 'echo uid=$(id -u)'`)
	shell.expect(t, "password for "+SudoUser)
	shell.enter(t, string(TestPassword))
	shell.expect(t, "uid=0")
}

func TestSessionOpenEndsAsLostWhenTheServerDropsIt(t *testing.T) {
	server := Start(t.Context(), t)
	shell := openShell(t, server, PasswordUser, ssh.AcceptAnyHostKey{})
	server.DropConnections(t.Context(), t)
	shell.expectEnd(t, session.EndConnectionLost)
	openShell(t, server, PasswordUser, ssh.AcceptAnyHostKey{})
}

func TestSessionOpenIsShownTheHostKeyOfTheHarness(t *testing.T) {
	server := Start(t.Context(), t)
	verifier := &recordingVerifier{}
	openShell(t, server, PasswordUser, verifier)
	first := server.HostKey.Fingerprint
	if verifier.presented.Fingerprint != first {
		t.Errorf("presented host key %s, want %s", verifier.presented.Fingerprint, first)
	}
	server.ReplaceHostKey(t.Context(), t)
	openShell(t, server, PasswordUser, verifier)
	if got := verifier.presented.Fingerprint; got == first || got != server.HostKey.Fingerprint {
		t.Errorf("host key after replacing = %s, want %s and not %s", got, server.HostKey.Fingerprint, first)
	}
}

func TestSessionOpenSurvivesAPausedServer(t *testing.T) {
	server := Start(t.Context(), t)
	shell := openShell(t, server, PasswordUser, ssh.AcceptAnyHostKey{})
	server.Pause(t.Context(), t)
	shell.enter(t, "echo back-$((1+1))")
	server.Resume(t.Context(), t)
	shell.expect(t, "back-2")
}

// dialWithKey logs in as KeyUser. The deadline on the socket bounds the
// handshake and everything read through the client afterwards.
func dialWithKey(t *testing.T, server *Server, signer gossh.Signer) *gossh.Client {
	t.Helper()
	network := net.Dialer{Timeout: ssh.ConnectTimeout}
	conn, err := network.DialContext(t.Context(), "tcp", server.Endpoint.String())
	check(t, err)
	check(t, conn.SetDeadline(time.Now().Add(waitLimit)))
	clientConn, channels, requests, err := gossh.NewClientConn(conn, server.Endpoint.String(), &gossh.ClientConfig{
		User:            KeyUser,
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(signer)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	check(t, err)
	return gossh.NewClient(clientConn, channels, requests)
}

// Key login is not part of the session service until issue #6, so the harness
// accounts are checked with x/crypto directly. Port forwarding (#25) likewise.
func TestSessionOpenPreconditionsForKeysAndForwarding(t *testing.T) {
	server := Start(t.Context(), t)
	signer, err := gossh.ParsePrivateKeyWithPassphrase(server.ClientKey.EncryptedPrivateKey, []byte(KeyPassphrase))
	check(t, err)
	client := dialWithKey(t, server, signer)
	defer func() { _ = client.Close() }()
	remote := server.StartTCPService(t.Context(), t, 7000)
	echo, err := client.Dial("tcp", remote.String())
	check(t, err)
	defer func() { _ = echo.Close() }()
	_, err = io.WriteString(echo, "ping")
	check(t, err)
	reply := make([]byte, 4)
	_, err = io.ReadFull(echo, reply)
	check(t, err)
	if string(reply) != "ping" {
		t.Errorf("echo service replied %q, want %q", reply, "ping")
	}
}
