package vault

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/zalando/go-keyring"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// keyringEntry changes one entry and reads it back. go-keyring returns nil when
// the user dismisses a confirmation dialog of the keyring, so only what is
// there afterwards says whether the change was made.
type keyringEntry struct {
	library keyringLibrary
	ref     host.SecretRef
	// before is what replace found, for revert.
	before  string
	existed bool
}

func (e *keyringEntry) read() (string, error) {
	return e.library.Get(keyringService, string(e.ref))
}

// replace writes secret. When it fails, the entry is as it was before.
func (e *keyringEntry) replace(ctx context.Context, secret string) error {
	// Reading first makes the unlock dialog appear before anything is written.
	before, err := e.read()
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	e.before, e.existed = before, err == nil
	// If the caller gave up meanwhile, it was told that nothing was saved.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := e.write(secret); err != nil {
		return e.revertAfter(err)
	}
	return nil
}

func (e *keyringEntry) write(secret string) error {
	if err := e.library.Set(keyringService, string(e.ref), secret); err != nil {
		return err
	}
	written, err := e.read()
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	if err != nil || written != secret {
		return fmt.Errorf("%w: write of entry %q", ErrRefused, e.ref)
	}
	return nil
}

func (e *keyringEntry) remove() error {
	if err := e.library.Delete(keyringService, string(e.ref)); err != nil {
		return err
	}
	_, err := e.read()
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("%w: removal of entry %q", ErrRefused, e.ref)
}

// revertAfter makes sure that a write that failed left nothing behind.
func (e *keyringEntry) revertAfter(failure error) error {
	if errors.Is(failure, ErrRefused) {
		return failure
	}
	if err := e.revert(); err != nil {
		return fmt.Errorf("%w: %q: %w: %w", ErrOrphaned, e.ref, err, failure)
	}
	return failure
}

// revertUnclaimed reverts a write whose caller already left, so only the log
// can tell that it failed.
func (e *keyringEntry) revertUnclaimed() {
	if err := e.revert(); err != nil {
		slog.Error("secret_entry_orphaned", "secret_ref", e.ref, "error", err.Error())
	}
}

func (e *keyringEntry) revert() error {
	if e.existed {
		return e.write(e.before)
	}
	if err := e.remove(); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
