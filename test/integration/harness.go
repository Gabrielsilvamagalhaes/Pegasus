//go:build integration

// Package integration runs the core against a real sshd in a Docker container.
// It needs the docker command and a running daemon, and builds only with the
// integration tag, so the unit tests never touch either.
//
//	go test -tags=integration ./test/integration/
package integration

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// The accounts of the container.
//
//	target := server.Target(integration.SudoUser)
const (
	// PasswordUser logs in with TestPassword.
	PasswordUser = "pwuser"
	// KeyUser logs in with Server.ClientKey only: it has no password.
	KeyUser = "keyuser"
	// SudoUser logs in with TestPassword and may run sudo, which asks for it.
	SudoUser = "sudouser"
	// ZshUser logs in with TestPassword and has zsh as login shell.
	ZshUser = "zshuser"
)

// The secrets of the container. They protect nothing outside of it.
//
//	source := session.TypedPassword{Password: integration.TestPassword}
const (
	TestPassword  ssh.Password = "pegasus-test-only"
	KeyPassphrase string       = "pegasus-test-passphrase"
)

const (
	imageTag     = "pegasus-test-sshd"
	buildContext = "sshd" // relative to this package, where go test runs
	hostKeyPath  = "/etc/ssh/ssh_host_ed25519_key"
	waitLimit    = 30 * time.Second
	pollInterval = 50 * time.Millisecond
	buildLimit   = 5 * time.Minute
	removeLimit  = 30 * time.Second
)

// KeyPair is the client key generated for one server. KeyUser accepts it.
//
//	signer, err := gossh.ParsePrivateKey(server.ClientKey.PrivateKey)
type KeyPair struct {
	// PrivateKey is an unencrypted OpenSSH PEM file.
	PrivateKey []byte
	// EncryptedPrivateKey is the same key protected by KeyPassphrase.
	EncryptedPrivateKey []byte
	// AuthorizedKey is the public half as an authorized_keys line.
	AuthorizedKey string
}

// Server is one running container. Its methods end the test on failure, so
// they must be called from the test's own goroutine.
//
//	server := integration.Start(t.Context(), t)
type Server struct {
	// Endpoint is where sshd listens, on 127.0.0.1.
	Endpoint ssh.Endpoint
	// HostKey is the key the server presents.
	HostKey ssh.HostKey
	// ClientKey is the key KeyUser accepts.
	ClientKey KeyPair

	container string
}

// Start builds the image, runs a container of its own for the test and returns
// once sshd answers. The container is removed when the test ends.
//
//	server := integration.Start(t.Context(), t)
func Start(ctx context.Context, t testing.TB) *Server {
	t.Helper()
	buildImage(ctx, t)
	server := &Server{ClientKey: newKeyPair(t)}
	server.run(ctx, t)
	server.Endpoint = server.publishedEndpoint(ctx, t)
	check(t, WaitFor(ctx, "the SSH banner of the container", server.greets))
	server.HostKey = server.readHostKey(ctx, t)
	return server
}

// Target returns where and as whom to log in.
//
//	request := session.OpenRequest{Target: server.Target(integration.PasswordUser)}
func (s *Server) Target(user string) ssh.Target {
	return ssh.Target{Endpoint: s.Endpoint, User: user}
}

// Exec runs a command in the container as root, outside SSH, and returns its
// trimmed standard output. Use it to prepare or inspect the server.
//
//	content := server.Exec(ctx, t, "cat", "/home/pwuser/uploaded.txt")
func (s *Server) Exec(ctx context.Context, t testing.TB, command ...string) string {
	t.Helper()
	output, err := docker(ctx, append([]string{"exec", s.container}, command...)...)
	check(t, err)
	return output
}

// DropConnections kills every SSH connection from the server side. sshd keeps
// listening, so a client can reconnect. It fails when there is none to drop.
//
//	server.DropConnections(ctx, t) // the session ends with session.EndConnectionLost
func (s *Server) DropConnections(ctx context.Context, t testing.TB) {
	t.Helper()
	s.Exec(ctx, t, "pkill", "-KILL", "-x", "sshd-session")
}

// Pause freezes the whole server: connections stay open and nothing answers,
// as when a network silently disappears. Resume undoes it.
//
//	server.Pause(ctx, t)
func (s *Server) Pause(ctx context.Context, t testing.TB) {
	t.Helper()
	_, err := docker(ctx, "pause", s.container)
	check(t, err)
}

// Resume unfreezes a paused server.
//
//	server.Resume(ctx, t)
func (s *Server) Resume(ctx context.Context, t testing.TB) {
	t.Helper()
	_, err := docker(ctx, "unpause", s.container)
	check(t, err)
}

// ReplaceHostKey gives the server a new host key on the same endpoint, updates
// HostKey and returns once new connections are shown it.
//
//	server.ReplaceHostKey(ctx, t) // the next Dial sees another fingerprint
func (s *Server) ReplaceHostKey(ctx context.Context, t testing.TB) {
	t.Helper()
	s.Exec(ctx, t, "sh", "-c", fmt.Sprintf(
		"rm %[1]s %[1]s.pub && ssh-keygen -q -t ed25519 -N '' -f %[1]s && pkill -HUP -x sshd", hostKeyPath))
	s.HostKey = s.readHostKey(ctx, t)
	check(t, WaitFor(ctx, "sshd to present its new host key", s.presentsHostKey))
}

// StartTCPService runs an echo service inside the container, reachable only
// from there, and returns its address as the SSH server sees it.
//
//	remote := server.StartTCPService(ctx, t, 7000) // forward a local port to remote
func (s *Server) StartTCPService(ctx context.Context, t testing.TB, port int) ssh.Endpoint {
	t.Helper()
	if port < 1 || port > 65535 {
		t.Fatalf("invalid service port %d: expected 1-65535", port)
	}
	listen := fmt.Sprintf("TCP-LISTEN:%d,bind=127.0.0.1,reuseaddr,fork", port)
	_, err := docker(ctx, "exec", "--detach", s.container, "socat", listen, "EXEC:cat")
	check(t, err)
	service := ssh.Endpoint{Address: "127.0.0.1", Port: port}
	check(t, WaitFor(ctx, "the TCP service on "+service.String(), func(ctx context.Context) error {
		_, err := docker(ctx, "exec", s.container, "socat", "-u", "OPEN:/dev/null", "TCP:"+service.String())
		return err
	}))
	return service
}

// WaitFor calls attempt until it returns nil, for at most 30 seconds. awaited
// names what is being waited for in the error.
//
//	err := integration.WaitFor(ctx, "the file", func(context.Context) error { return statFile() })
func WaitFor(ctx context.Context, awaited string, attempt func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, waitLimit)
	defer cancel()
	for {
		failure := attempt(ctx)
		if failure == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for %s: %w: last attempt: %w", awaited, ctx.Err(), failure)
		case <-time.After(pollInterval):
		}
	}
}

func buildImage(ctx context.Context, t testing.TB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, buildLimit)
	defer cancel()
	_, err := docker(ctx, "build", "--quiet", "--tag", imageTag,
		"--build-arg", "TEST_PASSWORD="+string(TestPassword), buildContext)
	check(t, err)
}

func (s *Server) run(ctx context.Context, t testing.TB) {
	t.Helper()
	container, err := docker(ctx, "run", "--detach", "--init", "--label", imageTag,
		"--publish", "127.0.0.1::22", "--env", "AUTHORIZED_KEY="+s.ClientKey.AuthorizedKey, imageTag)
	check(t, err)
	s.container = container
	t.Cleanup(func() { s.remove(t) })
}

// remove runs during cleanup, when the test's context has already ended.
func (s *Server) remove(t testing.TB) {
	ctx, cancel := context.WithTimeout(context.Background(), removeLimit)
	defer cancel()
	if t.Failed() {
		logs, err := exec.CommandContext(ctx, "docker", "logs", s.container).CombinedOutput()
		t.Logf("sshd log (read error: %v):\n%s", err, logs)
	}
	if _, err := docker(ctx, "rm", "--force", "--volumes", s.container); err != nil {
		t.Errorf("remove test container: %v", err)
	}
}

func (s *Server) publishedEndpoint(ctx context.Context, t testing.TB) ssh.Endpoint {
	t.Helper()
	published, err := docker(ctx, "port", s.container, "22/tcp")
	check(t, err)
	address, text, err := net.SplitHostPort(published)
	check(t, err)
	port, err := strconv.Atoi(text)
	check(t, err)
	return ssh.Endpoint{Address: address, Port: port}
}

// greets reads the banner because Docker's proxy accepts TCP connections
// before sshd listens.
func (s *Server) greets(ctx context.Context) error {
	var network net.Dialer
	conn, err := network.DialContext(ctx, "tcp", s.Endpoint.String())
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	banner := make([]byte, 4)
	if _, err := conn.Read(banner); err != nil {
		return err
	}
	if string(banner) != "SSH-" {
		return fmt.Errorf("unexpected banner %q: expected it to start with %q", banner, "SSH-")
	}
	return nil
}

func (s *Server) readHostKey(ctx context.Context, t testing.TB) ssh.HostKey {
	t.Helper()
	line := s.Exec(ctx, t, "cat", hostKeyPath+".pub")
	key, _, _, _, err := gossh.ParseAuthorizedKey([]byte(line))
	check(t, err)
	return ssh.HostKey{Algorithm: key.Type(), Fingerprint: gossh.FingerprintSHA256(key), Marshaled: key.Marshal()}
}

// presentsHostKey starts a handshake and stops it at the host key.
func (s *Server) presentsHostKey(ctx context.Context) error {
	var network net.Dialer
	conn, err := network.DialContext(ctx, "tcp", s.Endpoint.String())
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	var presented []byte
	stopAtKey := errors.New("host key seen")
	config := &gossh.ClientConfig{User: "probe", HostKeyCallback: func(_ string, _ net.Addr, key gossh.PublicKey) error {
		presented = key.Marshal()
		return stopAtKey
	}}
	_, _, _, err = gossh.NewClientConn(conn, s.Endpoint.String(), config)
	if !bytes.Equal(presented, s.HostKey.Marshaled) {
		return fmt.Errorf("server does not present %s yet: %w", s.HostKey.Fingerprint, err)
	}
	return nil
}

func newKeyPair(t testing.TB) KeyPair {
	t.Helper()
	const comment = "pegasus-test"
	public, private, err := ed25519.GenerateKey(nil)
	check(t, err)
	plain, err := gossh.MarshalPrivateKey(private, comment)
	check(t, err)
	encrypted, err := gossh.MarshalPrivateKeyWithPassphrase(private, comment, []byte(KeyPassphrase))
	check(t, err)
	authorized, err := gossh.NewPublicKey(public)
	check(t, err)
	return KeyPair{
		PrivateKey:          pem.EncodeToMemory(plain),
		EncryptedPrivateKey: pem.EncodeToMemory(encrypted),
		AuthorizedKey:       strings.TrimSpace(string(gossh.MarshalAuthorizedKey(authorized))),
	}
}

func docker(ctx context.Context, arguments ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "docker", arguments...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("run docker %s: %w: %s",
			strings.Join(arguments, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
