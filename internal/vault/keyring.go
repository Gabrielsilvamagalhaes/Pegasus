package vault

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

const (
	// keyringService groups the entries of Pegasus in the keyring.
	keyringService = "pegasus"
	// keyringLimit leaves the user time to answer the desktop's unlock dialog,
	// which the keyring library waits for without a limit of its own.
	keyringLimit = 30 * time.Second
)

// keyringLibrary is the part of go-keyring in use, whose calls take no context.
type keyringLibrary interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

// Keyring is the SecretStore of the OS keyring: Secret Service on Linux. Calls
// give up after a limit, so a locked keyring never blocks a connection.
//
//	store := vault.NewKeyring()
type Keyring struct {
	library keyringLibrary
	limit   time.Duration
	// turn lets one call at a time reach the library, whose concurrent unlock
	// dialogs would receive each other's answers.
	turn chan struct{}

	mutex sync.Mutex
	// current is the call holding the turn, or nil.
	current *keyringCall
}

// keyringCall is one library call in progress.
type keyringCall struct {
	// abandoned means its caller stopped waiting, so whoever comes next fails at
	// once instead of waiting for a dialog nobody answers.
	abandoned bool
	// finished means the outcome is on its way to the caller, who can no longer
	// give up. It and abandoned exclude each other.
	finished bool
}

// NewKeyring returns the keyring of the desktop session. It connects on the
// first call, so a missing service is only reported when it is needed.
//
//	secrets := vault.NewHostSecrets(refs, vault.NewKeyring())
func NewKeyring() *Keyring { return newKeyring(osKeyring{}, keyringLimit) }

func newKeyring(library keyringLibrary, limit time.Duration) *Keyring {
	return &Keyring{library: library, limit: limit, turn: make(chan struct{}, 1)}
}

// Save implements SecretStore. A write that ends after the caller was told that
// it failed is reverted (issue #5): nothing would refer to the entry.
//
//	err := store.Save(ctx, ref, secret)
func (k *Keyring) Save(ctx context.Context, ref host.SecretRef, secret Secret) error {
	entry := &keyringEntry{library: k.library, ref: ref}
	_, err := k.call(ctx, keyringOperation{
		run:    func(ctx context.Context) (string, error) { return "", entry.replace(ctx, string(secret)) },
		revert: entry.revertUnclaimed,
	})
	return err
}

// Read implements SecretStore.
//
//	secret, err := store.Read(ctx, ref)
func (k *Keyring) Read(ctx context.Context, ref host.SecretRef) (Secret, error) {
	entry := &keyringEntry{library: k.library, ref: ref}
	found, err := k.call(ctx, keyringOperation{run: func(context.Context) (string, error) { return entry.read() }})
	return Secret(found), err
}

// Delete implements SecretStore. One that ends after the caller gave up is not
// reverted: the reference then leads to nothing, which reads as not saved.
//
//	err := store.Delete(ctx, ref)
func (k *Keyring) Delete(ctx context.Context, ref host.SecretRef) error {
	entry := &keyringEntry{library: k.library, ref: ref}
	_, err := k.call(ctx, keyringOperation{run: func(context.Context) (string, error) { return "", entry.remove() }})
	return err
}

// keyringOperation is what one call does with the library.
type keyringOperation struct {
	run func(ctx context.Context) (string, error)
	// revert takes back a run that succeeded too late, or is nil.
	revert func()
}

type keyringReply struct {
	found string
	err   error
}

// call runs one operation and waits for it up to the limit. The library cannot
// be interrupted, so an operation given up on keeps its goroutine until the
// dialog is answered; holding the turn keeps that to one goroutine.
func (k *Keyring) call(ctx context.Context, operation keyringOperation) (string, error) {
	limited, cancel := context.WithTimeout(ctx, k.limit)
	defer cancel()
	running, err := k.takeTurn(limited)
	if err != nil {
		return "", gaveUp(ctx, err)
	}
	replies := k.start(limited, running, operation)
	select {
	case reply := <-replies:
		return reply.found, classifyKeyringError(reply.err)
	case <-limited.Done():
		if k.abandon(running) {
			return "", gaveUp(ctx, limited.Err())
		}
		reply := <-replies
		return reply.found, classifyKeyringError(reply.err)
	}
}

// start needs the turn, which it gives back when the operation is over,
// reverting included.
func (k *Keyring) start(ctx context.Context, running *keyringCall, operation keyringOperation) <-chan keyringReply {
	replies := make(chan keyringReply, 1)
	go func() {
		defer k.endTurn()
		found, err := operation.run(ctx)
		if k.finish(running) {
			replies <- keyringReply{found: found, err: err}
			return
		}
		if err == nil && operation.revert != nil {
			operation.revert()
		}
	}()
	return replies
}

func (k *Keyring) takeTurn(ctx context.Context) (*keyringCall, error) {
	if k.isStuck() {
		return nil, errors.New("an earlier request still waits for it to be unlocked")
	}
	select {
	case k.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.current = &keyringCall{}
	return k.current, nil
}

func (k *Keyring) isStuck() bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return k.current != nil && k.current.abandoned
}

// abandon reports whether the caller may stop waiting. False means the outcome
// was decided just before.
func (k *Keyring) abandon(running *keyringCall) bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	running.abandoned = !running.finished
	return running.abandoned
}

// finish reports whether the caller is still there to receive the outcome.
func (k *Keyring) finish(running *keyringCall) bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	running.finished = !running.abandoned
	return running.finished
}

func (k *Keyring) endTurn() {
	k.mutex.Lock()
	k.current = nil
	k.mutex.Unlock()
	<-k.turn
}

// gaveUp tells a caller that cancelled from a keyring that did not answer.
func gaveUp(ctx context.Context, cause error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf("%w: %w", ErrLocked, cause)
}

// classifyKeyringError goes by text because the library exports one error
// only. Anything unknown counts as no keyring: the secret is then asked for.
func classifyKeyringError(err error) error {
	var failure *Failure
	switch {
	case err == nil, errors.As(err, &failure):
		return err
	case errors.Is(err, keyring.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, context.DeadlineExceeded), isLockedAnswer(err.Error()):
		return fmt.Errorf("%w: %w", ErrLocked, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
}

func isLockedAnswer(reason string) bool {
	return strings.Contains(reason, "failed to unlock") || strings.Contains(reason, "Secret.Error.IsLocked")
}

// osKeyring is go-keyring, whose functions are package-level.
type osKeyring struct{}

func (osKeyring) Get(service, user string) (string, error) { return keyring.Get(service, user) }
func (osKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}
func (osKeyring) Delete(service, user string) error { return keyring.Delete(service, user) }

var _ SecretStore = (*Keyring)(nil)
