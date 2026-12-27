package ssh_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeKnownHosts keeps keys in memory. Overtake, when set, is stored just
// before the next key is added, as another process would.
type FakeKnownHosts struct {
	Err      error
	Overtake *ssh.HostKey

	mutex sync.Mutex
	keys  map[ssh.Endpoint]ssh.HostKey
}

func (f *FakeKnownHosts) Find(_ context.Context, endpoint ssh.Endpoint) (ssh.HostKey, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	key, found := f.keys[endpoint]
	if f.Err == nil && !found {
		return key, ssh.ErrUnknownHostKey
	}
	return key, f.Err
}

func (f *FakeKnownHosts) AddIfUnknown(_ context.Context, endpoint ssh.Endpoint, key ssh.HostKey) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.keys == nil {
		f.keys = map[ssh.Endpoint]ssh.HostKey{}
	}
	if f.Overtake != nil {
		key = *f.Overtake
	}
	if _, found := f.keys[endpoint]; !found {
		f.keys[endpoint] = key
	}
	return f.Err
}

// FakeHostKeyConfirmer answers its questions in order with Answers, and leaves
// the ones beyond them open until their context ends. Each takes Delay.
type FakeHostKeyConfirmer struct {
	Answers []bool
	Delay   time.Duration

	mutex sync.Mutex
	asked []string
}

func (f *FakeHostKeyConfirmer) ConfirmHostKey(ctx context.Context, _ ssh.Endpoint, key ssh.HostKey) (bool, error) {
	f.mutex.Lock()
	question := len(f.asked)
	f.asked = append(f.asked, key.Fingerprint)
	f.mutex.Unlock()
	time.Sleep(f.Delay)
	if question < len(f.Answers) {
		return f.Answers[question], nil
	}
	<-ctx.Done()
	return false, ctx.Err()
}

func (f *FakeHostKeyConfirmer) Asked() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.asked)
}

func expectHostKeyFailure(t *testing.T, err, want error, code string) {
	t.Helper()
	var failure *ssh.HostKeyFailure
	if !errors.Is(err, want) || !errors.As(err, &failure) || failure.FailureCode() != code {
		t.Fatalf("VerifyHostKey() error = %v, want %v with code %s", err, want, code)
	}
}

func TestConfirmedHostKeyIsVerifiedWithoutAsking(t *testing.T) {
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
	key := newHostKey(t)
	for range 3 {
		if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key); err != nil {
			t.Fatalf("VerifyHostKey() error = %v", err)
		}
	}
	if asked := confirmer.Asked(); !slices.Equal(asked, []string{key.Fingerprint}) {
		t.Errorf("asked about %v, want one question about %s", asked, key.Fingerprint)
	}
}

func TestChangedHostKeyIsRefusedWithBothFingerprints(t *testing.T) {
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true, true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
	known, presented := newHostKey(t), newHostKey(t)
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, known); err != nil {
		t.Fatalf("VerifyHostKey() error = %v", err)
	}
	err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, presented)
	expectHostKeyFailure(t, err, ssh.ErrHostKeyMismatch, "hostkey.mismatch")
	var failure *ssh.HostKeyFailure
	_ = errors.As(err, &failure)
	want := map[string]string{
		"endpoint": "test.invalid:22", "known": known.Fingerprint, "presented": presented.Fingerprint,
	}
	if got := failure.FailureParams(); !maps.Equal(got, want) {
		t.Errorf("FailureParams() = %v, want %v", got, want)
	}
	if asked := confirmer.Asked(); len(asked) != 1 {
		t.Errorf("asked %d questions, want none about the changed key", len(asked)-1)
	}
}

func TestDeclinedHostKeyIsAskedAboutAgain(t *testing.T) {
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{false, true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
	key := newHostKey(t)
	err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key)
	expectHostKeyFailure(t, err, ssh.ErrHostKeyDeclined, "hostkey.declined")
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key); err != nil {
		t.Errorf("VerifyHostKey() after the user changed their mind = %v", err)
	}
}

func TestStorageFailureNeverAcceptsAHostKey(t *testing.T) {
	full := errors.New("disk full")
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{Err: full}, confirmer)
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, newHostKey(t)); !errors.Is(err, full) {
		t.Errorf("VerifyHostKey() error = %v, want %v", err, full)
	}
	if asked := confirmer.Asked(); len(asked) != 0 {
		t.Errorf("asked about %v, want no question", asked)
	}
}

func TestKeyStoredMeanwhileByAnotherProcessWins(t *testing.T) {
	other := newHostKey(t)
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{Overtake: &other}, confirmer)
	err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, newHostKey(t))
	expectHostKeyFailure(t, err, ssh.ErrHostKeyMismatch, "hostkey.mismatch")
}

// verifyTogether starts one verification per key at the same endpoint, in
// order, and returns their errors in that order.
func verifyTogether(ctx context.Context, verifier ssh.HostKeyVerifier, keys ...ssh.HostKey) []error {
	failures := make([]error, len(keys))
	var verifying sync.WaitGroup
	for i, key := range keys {
		verifying.Go(func() { failures[i] = verifier.VerifyHostKey(ctx, testTarget().Endpoint, key) })
		synctest.Wait()
	}
	verifying.Wait()
	return failures
}

func TestSimultaneousFirstConnections(t *testing.T) {
	same, other := newHostKey(t), newHostKey(t)
	cases := map[string]struct {
		answers   []bool
		second    ssh.HostKey
		want      [2]error
		questions int
	}{
		"confirming one covers the other":   {[]bool{true}, same, [2]error{nil, nil}, 1},
		"declining one leaves the other":    {[]bool{false, true}, same, [2]error{ssh.ErrHostKeyDeclined, nil}, 2},
		"declining both":                    {[]bool{false, false}, same, [2]error{ssh.ErrHostKeyDeclined, ssh.ErrHostKeyDeclined}, 2},
		"another key cannot follow the one": {[]bool{true, true}, other, [2]error{nil, ssh.ErrHostKeyMismatch}, 1},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				confirmer := &FakeHostKeyConfirmer{Answers: test.answers, Delay: time.Second}
				verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
				got := verifyTogether(t.Context(), verifier, same, test.second)
				if !errors.Is(got[0], test.want[0]) || !errors.Is(got[1], test.want[1]) {
					t.Errorf("VerifyHostKey() errors = %v, want %v", got, test.want)
				}
				if asked := confirmer.Asked(); len(asked) != test.questions {
					t.Errorf("asked %d questions, want %d", len(asked), test.questions)
				}
			})
		})
	}
}

func TestUnansweredQuestionEndsAtTheLimitForEveryoneWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, &FakeHostKeyConfirmer{})
		started := time.Now()
		for _, err := range verifyTogether(t.Context(), verifier, newHostKey(t), newHostKey(t)) {
			expectHostKeyFailure(t, err, ssh.ErrHostKeyUnanswered, "hostkey.unanswered")
		}
		if waited := time.Since(started); waited != ssh.HostKeyAnswerLimit {
			t.Errorf("waited %s, want %s", waited, ssh.HostKeyAnswerLimit)
		}
	})
}

func TestCancelledConnectionStopsAsking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, &FakeHostKeyConfirmer{})
		for _, err := range verifyTogether(ctx, verifier, newHostKey(t), newHostKey(t)) {
			if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ssh.ErrHostKeyUnanswered) {
				t.Errorf("VerifyHostKey() error = %v, want the error of the caller's context", err)
			}
		}
	})
}

func TestNoCredentialReachesAServerWhoseKeyIsRefused(t *testing.T) {
	server := newServer(t)
	server.PromptOnly = true // the server records what it receives
	known := openKnownHosts(t, filepath.Join(t.TempDir(), "a.db"))
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{false}}
	dialer := ssh.NewDialer(server, ssh.NewTrustOnFirstUse(known, confirmer))
	_, declined := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	addKnownKey(t, known, testTarget().Endpoint, newHostKey(t))
	_, changed := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	for want, err := range map[error]error{ssh.ErrHostKeyDeclined: declined, ssh.ErrHostKeyMismatch: changed} {
		if !errors.Is(err, want) || !errors.Is(err, ssh.ErrHostKeyRejected) {
			t.Errorf("Dial() error = %v, want ErrHostKeyRejected wrapping %v", err, want)
		}
	}
	if answers := server.Answers(); len(answers) != 0 {
		t.Errorf("server received %d answers, want no credential", len(answers))
	}
}

// FakeManyKeyServer is an SSH server in memory that serves HostKeys, which
// sshtest.LoopbackServer cannot: it has a single key. It accepts typedPassword
// and opens no shell. HostKeys may change between dials.
type FakeManyKeyServer struct {
	HostKeys []gossh.Signer

	serving sync.WaitGroup
}

func newFakeManyKeyServer(t *testing.T, keys ...gossh.Signer) *FakeManyKeyServer {
	t.Helper()
	server := &FakeManyKeyServer{HostKeys: keys}
	t.Cleanup(server.serving.Wait)
	return server
}

// DialContext returns the client end of a new connection to the server.
func (f *FakeManyKeyServer) DialContext(context.Context, string, string) (net.Conn, error) {
	config := &gossh.ServerConfig{PasswordCallback: func(_ gossh.ConnMetadata, typed []byte) (*gossh.Permissions, error) {
		if string(typed) != typedPassword {
			return nil, errors.New("wrong password")
		}
		return nil, nil
	}}
	for _, key := range f.HostKeys {
		config.AddHostKey(key)
	}
	ends, err := connectedPair()
	if err != nil {
		return nil, err
	}
	f.serving.Go(func() { serveNoShell(ends[1], config) })
	return ends[0], nil
}

func serveNoShell(conn net.Conn, config *gossh.ServerConfig) {
	defer func() { _ = conn.Close() }()
	if _, _, requests, err := gossh.NewServerConn(conn, config); err == nil {
		gossh.DiscardRequests(requests)
	}
}

// connectedPair is what sshtest uses too. net.Pipe would deadlock, because it
// has no buffer and both ends of an SSH connection start by writing.
func connectedPair() (ends [2]net.Conn, err error) {
	descriptors, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return ends, err
	}
	for i, descriptor := range descriptors {
		file := os.NewFile(uintptr(descriptor), "socketpair")
		conn, wrapErr := net.FileConn(file)
		ends[i], err = conn, errors.Join(err, wrapErr, file.Close())
	}
	return ends, err
}

// certified returns key with a new host certificate, as each renewal makes.
func certified(t *testing.T, key gossh.Signer) gossh.Signer {
	t.Helper()
	certificate := &gossh.Certificate{
		Key: key.PublicKey(), CertType: gossh.HostCert, ValidBefore: gossh.CertTimeInfinity,
		ValidPrincipals: []string{testTarget().Endpoint.Address},
	}
	if err := certificate.SignCert(rand.Reader, newEd25519(t)); err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewCertSigner(certificate, key)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func dialOnce(t *testing.T, network ssh.NetworkDialer, verifier ssh.HostKeyVerifier) error {
	t.Helper()
	connection, err := ssh.NewDialer(network, verifier).Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err == nil {
		_ = connection.Close()
	}
	return err
}

func expectAsked(t *testing.T, confirmer *FakeHostKeyConfirmer, want ...string) {
	t.Helper()
	if asked := confirmer.Asked(); !slices.Equal(asked, want) {
		t.Errorf("asked about %v, want %v", asked, want)
	}
}

func TestHostCertificateIsTrustedByTheKeyInsideIt(t *testing.T) {
	keys := map[string]gossh.Signer{
		"ed25519": newEd25519(t), "ecdsa": newECDSA(t), "rsa": newRSA(t), "mldsa44-ed25519": newMLDSA44Ed25519(t),
	}
	for name, key := range keys {
		t.Run(name, func(t *testing.T) {
			confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
			verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
			server := newFakeManyKeyServer(t, key, certified(t, key))
			if err := dialOnce(t, server, verifier); err != nil {
				t.Fatalf("Dial() error = %v", err)
			}
			server.HostKeys = []gossh.Signer{key, certified(t, key)}
			if err := dialOnce(t, server, verifier); err != nil {
				t.Errorf("Dial() after the certificate was renewed = %v", err)
			}
			expectAsked(t, confirmer, gossh.FingerprintSHA256(key.PublicKey()))
		})
	}
}

// plainlyNamed announces a certificate under the name of the key inside it,
// against RFC 4253, so the negotiated algorithm says nothing about it.
type plainlyNamed struct{ gossh.Signer }

type plainlyNamedCertificate struct{ *gossh.Certificate }

func (p plainlyNamedCertificate) Type() string { return p.Key.Type() }

func (p plainlyNamed) PublicKey() gossh.PublicKey {
	return plainlyNamedCertificate{p.Signer.PublicKey().(*gossh.Certificate)}
}

func TestHostCertificateIsNeverTakenForAHostKey(t *testing.T) {
	certificate := certified(t, newEd25519(t))
	servers := map[string]gossh.Signer{
		"announced as a certificate": certificate,
		"announced as a plain key":   plainlyNamed{certificate},
		"mldsa44-ed25519":            certified(t, newMLDSA44Ed25519(t)),
	}
	for name, hostKey := range servers {
		t.Run(name, func(t *testing.T) {
			confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
			known := &FakeKnownHosts{}
			err := dialOnce(t, newFakeManyKeyServer(t, hostKey), ssh.NewTrustOnFirstUse(known, confirmer))
			var failure *ssh.HostKeyFailure
			if !errors.As(err, &failure) || failure.FailureCode() != "hostkey.certificate" {
				t.Fatalf("Dial() error = %v, want code hostkey.certificate", err)
			}
			if endpoint := failure.FailureParams()["endpoint"]; endpoint != "test.invalid:22" {
				t.Errorf("endpoint param = %q, want test.invalid:22", endpoint)
			}
			if !errors.Is(err, ssh.ErrHostKeyRejected) {
				t.Errorf("Dial() error = %v, want ErrHostKeyRejected", err)
			}
			expectAsked(t, confirmer)
			if _, err := known.Find(t.Context(), testTarget().Endpoint); !errors.Is(err, ssh.ErrUnknownHostKey) {
				t.Errorf("Find() error = %v, want nothing stored", err)
			}
		})
	}
}

func TestStoredHostKeyIsRequestedWhenTheServerGainsOthers(t *testing.T) {
	keys := map[string]gossh.Signer{"ed25519": newEd25519(t), "ecdsa": newECDSA(t), "rsa": newRSA(t)}
	for name, stored := range keys {
		t.Run(name, func(t *testing.T) {
			confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
			verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer)
			server := newFakeManyKeyServer(t, stored)
			if err := dialOnce(t, server, verifier); err != nil {
				t.Fatalf("Dial() error = %v", err)
			}
			server.HostKeys = slices.Collect(maps.Values(keys))
			if err := dialOnce(t, server, verifier); err != nil {
				t.Errorf("Dial() after the server gained keys = %v", err)
			}
			expectAsked(t, confirmer, gossh.FingerprintSHA256(stored.PublicKey()))
		})
	}
}

func TestServerThatDroppedTheStoredKeyIsRefused(t *testing.T) {
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, &FakeHostKeyConfirmer{Answers: []bool{true, true}})
	server := newFakeManyKeyServer(t, newEd25519(t))
	if err := dialOnce(t, server, verifier); err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	server.HostKeys = []gossh.Signer{newECDSA(t)}
	if err := dialOnce(t, server, verifier); !errors.Is(err, ssh.ErrHostKeyMismatch) {
		t.Errorf("Dial() error = %v, want ErrHostKeyMismatch", err)
	}
}

func ExampleNewTrustOnFirstUse() {
	server := sshtest.NewLoopbackServer("s3cret") // production passes a *net.Dialer
	defer server.Close()
	known := &FakeKnownHosts{} // production passes a *KnownHostStore
	verifier := ssh.NewTrustOnFirstUse(known, &FakeHostKeyConfirmer{Answers: []bool{true}})
	dialer := ssh.NewDialer(server, verifier)
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: "deploy"}
	connection, err := dialer.Dial(context.Background(), target, ssh.Password("s3cret"))
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	defer func() { _ = connection.Close() }()
	key, err := known.Find(context.Background(), target.Endpoint)
	fmt.Println("trusted", key.Algorithm, err)
	// Output: trusted ssh-ed25519 <nil>
}
