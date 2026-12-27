package ssh_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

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
