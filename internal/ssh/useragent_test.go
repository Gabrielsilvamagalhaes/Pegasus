package ssh_test

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeUserAgent is an ssh-agent in memory. With Silent set it never signs.
type FakeUserAgent struct {
	agent.ExtendedAgent
	Socket string
	Silent chan struct{}
}

func (f *FakeUserAgent) SignWithFlags(
	key gossh.PublicKey, data []byte, flags agent.SignatureFlags,
) (*gossh.Signature, error) {
	if f.Silent != nil {
		<-f.Silent
		return nil, errors.New("nobody touched the key")
	}
	return f.ExtendedAgent.SignWithFlags(key, data, flags)
}

// serveUnix gives every connection to a socket of its own to serve.
func serveUnix(t *testing.T, serve func(net.Conn)) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "agent")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var serving sync.WaitGroup
	serving.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			serving.Go(func() { serve(conn); _ = conn.Close() })
		}
	})
	t.Cleanup(func() { _ = listener.Close(); serving.Wait() })
	return socket
}

func newUserAgent(t *testing.T, keys ...agent.AddedKey) *FakeUserAgent {
	t.Helper()
	fake := &FakeUserAgent{ExtendedAgent: agent.NewKeyring().(agent.ExtendedAgent)}
	for _, key := range keys {
		if err := fake.Add(key); err != nil {
			t.Fatal(err)
		}
	}
	fake.Socket = serveUnix(t, func(conn net.Conn) { _ = agent.ServeAgent(fake, conn) })
	return fake
}

// FakeSigningWatcher counts the signatures and keeps how to give up on the last.
type FakeSigningWatcher struct {
	Started chan func()
	Settled chan struct{}
}

func newSigningWatcher() *FakeSigningWatcher {
	return &FakeSigningWatcher{Started: make(chan func(), 8), Settled: make(chan struct{}, 8)}
}

func (f *FakeSigningWatcher) SigningStarted(cancel func()) func() {
	f.Started <- cancel
	return func() { f.Settled <- struct{}{} }
}

func ed25519Key(t *testing.T, name string) agent.AddedKey {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return agent.AddedKey{PrivateKey: &private, Comment: name}
}

func rsaKey(t *testing.T, name string) agent.AddedKey {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return agent.AddedKey{PrivateKey: private, Comment: name}
}

func publicOf(t *testing.T, key agent.AddedKey) gossh.PublicKey {
	t.Helper()
	private := key.PrivateKey
	if pointer, ok := private.(*ed25519.PrivateKey); ok {
		private = *pointer
	}
	public, err := gossh.NewPublicKey(private.(crypto.Signer).Public())
	if err != nil {
		t.Fatal(err)
	}
	return public
}

// newKeyServer lets in who has the key, and hangs up after 6 others as OpenSSH does.
func newKeyServer(t *testing.T, accepted gossh.PublicKey) unixNetwork {
	t.Helper()
	config := &gossh.ServerConfig{MaxAuthTries: 6}
	config.PublicKeyCallback = func(_ gossh.ConnMetadata, key gossh.PublicKey) (*gossh.Permissions, error) {
		if gossh.FingerprintSHA256(key) != gossh.FingerprintSHA256(accepted) {
			return nil, errors.New("refused")
		}
		return nil, nil
	}
	hostKey, err := gossh.NewSignerFromKey(*ed25519Key(t, "").PrivateKey.(*ed25519.PrivateKey))
	if err != nil {
		t.Fatal(err)
	}
	config.AddHostKey(hostKey)
	return unixNetwork(serveUnix(t, func(conn net.Conn) {
		server, _, requests, err := gossh.NewServerConn(conn, config)
		if err != nil {
			return
		}
		go gossh.DiscardRequests(requests)
		_ = server.Wait()
	}))
}

// unixNetwork reaches the socket it names, whatever address is asked for.
type unixNetwork string

func (u unixNetwork) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", string(u))
}

func TestUserAgentListsItsKeys(t *testing.T) {
	small, large := ed25519Key(t, "ana@laptop"), rsaKey(t, "")
	held := ssh.NewUserAgent(&net.Dialer{}, newUserAgent(t, small, large).Socket, newSigningWatcher())
	got, err := held.Keys(t.Context())
	want := []ssh.HeldKey{
		{Fingerprint: gossh.FingerprintSHA256(publicOf(t, small)), Algorithm: "ssh-ed25519", Name: "ana@laptop"},
		{Fingerprint: gossh.FingerprintSHA256(publicOf(t, large)), Algorithm: "ssh-rsa", Bits: 2048},
	}
	if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Keys() = %+v, %v; want %+v", got, err, want)
	}
}

func TestNoUserAgentIsToldFromOneWithoutTheKey(t *testing.T) {
	for _, socket := range []string{"", filepath.Join(t.TempDir(), "gone")} {
		held := ssh.NewUserAgent(&net.Dialer{}, socket, newSigningWatcher())
		if _, err := held.Keys(t.Context()); !errors.Is(err, ssh.ErrNoUserAgent) {
			t.Errorf("socket %q: Keys() error = %v, want ErrNoUserAgent", socket, err)
		}
	}
	empty := ssh.NewUserAgent(&net.Dialer{}, newUserAgent(t).Socket, newSigningWatcher())
	if keys, err := empty.Keys(t.Context()); err != nil || keys == nil || len(keys) != 0 {
		t.Errorf("Keys() = %v, %v; want an empty list", keys, err)
	}
	for _, fingerprint := range []string{"", "SHA256:other"} {
		if _, err := empty.Credential(t.Context(), fingerprint); !errors.Is(err, ssh.ErrNoHeldKey) {
			t.Errorf("Credential(%q) error = %v, want ErrNoHeldKey", fingerprint, err)
		}
	}
}

func TestHeldKeysLogIn(t *testing.T) {
	first, second := ed25519Key(t, "first"), rsaKey(t, "second")
	fake := newUserAgent(t, first, second)
	fingerprint := gossh.FingerprintSHA256(publicOf(t, second))
	for chosen, count := range map[string]int{"": 2, fingerprint: 1} {
		watcher := newSigningWatcher()
		held := ssh.NewUserAgent(&net.Dialer{}, fake.Socket, watcher)
		credential, err := held.Credential(t.Context(), chosen)
		if err != nil || credential.Count() != count {
			t.Fatalf("Credential(%q) = %d keys, %v; want %d", chosen, credential.Count(), err, count)
		}
		dialer := ssh.NewDialer(newKeyServer(t, publicOf(t, second)), ssh.AcceptAnyHostKey{})
		connection, err := dialer.Dial(t.Context(), testTarget(), credential)
		if err != nil {
			t.Fatalf("Dial() error = %v", err)
		}
		_ = connection.Close()
		if len(watcher.Started) != 1 || len(watcher.Settled) != 1 {
			t.Errorf("watcher heard %d starts and %d ends, want 1", len(watcher.Started), len(watcher.Settled))
		}
	}
}

func TestRefusedHeldKeysAreARejection(t *testing.T) {
	keys := make([]agent.AddedKey, 0, 8)
	for range 8 { // more than the server lets anyone try
		keys = append(keys, ed25519Key(t, ""))
	}
	for _, offered := range [][]agent.AddedKey{keys[:1], keys} {
		held := ssh.NewUserAgent(&net.Dialer{}, newUserAgent(t, offered...).Socket, newSigningWatcher())
		credential, err := held.Credential(t.Context(), "")
		if err != nil {
			t.Fatal(err)
		}
		dialer := ssh.NewDialer(newKeyServer(t, publicOf(t, ed25519Key(t, ""))), ssh.AcceptAnyHostKey{})
		if _, err := dialer.Dial(t.Context(), testTarget(), credential); !errors.Is(err, ssh.ErrAuthRejected) {
			t.Errorf("%d keys: Dial() error = %v, want ErrAuthRejected", len(offered), err)
		}
	}
}

// The user has time to touch the key, more than the handshake may take, and can give up.
func TestASignatureOutlivesTheHandshakeDeadlineUntilTheUserGivesUp(t *testing.T) {
	key := ed25519Key(t, "")
	fake := newUserAgent(t, key)
	fake.Silent = make(chan struct{})
	t.Cleanup(func() { close(fake.Silent) })
	watcher := newSigningWatcher()
	credential, err := ssh.NewUserAgent(&net.Dialer{}, fake.Socket, watcher).Credential(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	const handshake = 300 * time.Millisecond
	dialer := ssh.NewDialer(newKeyServer(t, publicOf(t, key)), ssh.AcceptAnyHostKey{}).WithTimeouts(handshake, handshake)
	failed := make(chan error, 1)
	go func() {
		_, err := dialer.Dial(t.Context(), testTarget(), credential)
		failed <- err
	}()
	giveUp := <-watcher.Started
	select {
	case err := <-failed:
		t.Fatalf("Dial() ended while the user was asked: %v", err)
	case <-time.After(2 * handshake):
	}
	giveUp()
	if err := <-failed; !errors.Is(err, ssh.ErrNotSigned) || errors.Is(err, ssh.ErrAuthRejected) {
		t.Errorf("Dial() error = %v, want ErrNotSigned alone", err)
	}
}
