package ssh_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeStrictServer refuses every password and hangs up at MaxAuthTries. It is
// reached through a Unix socket, so the test uses no network.
type FakeStrictServer struct {
	listener net.Listener
	config   *gossh.ServerConfig
	serving  sync.WaitGroup
}

func newStrictServer(t *testing.T, tries int, promptToo bool) *FakeStrictServer {
	t.Helper()
	dir, err := os.MkdirTemp("", "strict")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", filepath.Join(dir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	server := &FakeStrictServer{listener: listener, config: strictConfig(t, tries, promptToo)}
	server.serving.Go(server.serve)
	t.Cleanup(func() { _ = listener.Close(); server.serving.Wait() })
	return server
}

func strictConfig(t *testing.T, tries int, promptToo bool) *gossh.ServerConfig {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	refused := errors.New("refused")
	config := &gossh.ServerConfig{MaxAuthTries: tries}
	config.PasswordCallback = func(gossh.ConnMetadata, []byte) (*gossh.Permissions, error) { return nil, refused }
	if promptToo {
		config.KeyboardInteractiveCallback = func(
			gossh.ConnMetadata, gossh.KeyboardInteractiveChallenge,
		) (*gossh.Permissions, error) {
			return nil, refused
		}
	}
	config.AddHostKey(signer)
	return config
}

func (f *FakeStrictServer) serve() {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		_, _, _, _ = gossh.NewServerConn(conn, f.config)
		_ = conn.Close()
	}
}

// DialContext implements ssh.NetworkDialer.
func (f *FakeStrictServer) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", f.listener.Addr().String())
}

// Regression for issue #5: a server at MaxAuthTries answers a wrong password
// with a disconnect, which was not reported as a rejected credential.
func TestDisconnectAfterTooManyFailuresIsARejection(t *testing.T) {
	for _, tries := range []int{1, 2} {
		for _, promptToo := range []bool{false, true} {
			t.Run(fmt.Sprintf("tries %d, prompt %t", tries, promptToo), func(t *testing.T) {
				dialer := ssh.NewDialer(newStrictServer(t, tries, promptToo), ssh.AcceptAnyHostKey{})
				_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password("wrong-secret"))
				if !errors.Is(err, ssh.ErrAuthRejected) || strings.Contains(err.Error(), "wrong-secret") {
					t.Errorf("Dial() error = %v, want ErrAuthRejected without the password", err)
				}
			})
		}
	}
}
