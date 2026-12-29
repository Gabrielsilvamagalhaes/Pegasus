package agentchange

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// ServerFiles reads and writes the files of a server through a live session.
// *files.Browser implements it.
//
//	var server agentchange.ServerFiles = files.NewBrowser(channels)
type ServerFiles interface {
	Look(ctx context.Context, id session.ID, target string) (files.Sight, error)
	Save(ctx context.Context, id session.ID, target, text string, expected files.Version) (files.Version, error)
	Recreate(ctx context.Context, id session.ID, target string, content []byte, mode fs.FileMode) error
	Remove(ctx context.Context, id session.ID, target string, expected files.Version) error
}

// Clock tells the time. The system clock is the default.
//
//	history := agentchange.NewHistory(database, secrets, browser).WithClock(clock)
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// History is what agents changed in the last days. It is safe for concurrent use.
//
//	history := agentchange.NewHistory(database, vault.NewKeyring(), browser)
type History struct {
	kept   repository
	seal   *seal
	server ServerFiles
	clock  Clock
	// changed is set before anything else is called.
	changed func()
}

// NewHistory returns the history in database, whose key is in secrets.
//
//	history := agentchange.NewHistory(database, vault.NewKeyring(), browser)
func NewHistory(database Database, secrets vault.SecretStore, server ServerFiles) *History {
	return &History{
		kept: repository{database: database}, seal: &seal{secrets: secrets}, server: server,
		clock: systemClock{}, changed: func() {},
	}
}

// WithClock changes the clock. Call it before anything else.
//
//	history := agentchange.NewHistory(database, secrets, browser).WithClock(clock)
func (h *History) WithClock(clock Clock) *History {
	h.clock = clock
	return h
}

// OnChanged has listener called after every change of what List returns, but for what
// expires. Call it before anything else.
//
//	history.OnChanged(func() { emit("agentchanges:changed") })
func (h *History) OnChanged(listener func()) { h.changed = listener }

// Begin keeps a change that is about to be made, so that a crash in between cannot lose
// the earlier version. Discard it when the change is not made. Without a keyring the
// change is listed, and what needs a content of it cannot be done.
//
//	id, err := history.Begin(ctx, attempt)
func (h *History) Begin(ctx context.Context, attempt Attempt) (ID, error) {
	sealed, err := h.sealed(ctx, attempt)
	if err != nil {
		slog.Warn("agent_change_not_kept", "error", err.Error())
		sealed = sealedContents{}
		if attempt.Missing == NothingMissing {
			attempt.Missing = NoKeyring
		}
	}
	compared := Compare(attempt.Before, attempt.After)
	id, err := h.kept.insert(ctx, Change{
		At: h.clock.Now(), Attempt: attempt, HasLines: compared.Outcome == linediff.Lines,
		LinesAdded: compared.Diff.Added, LinesRemoved: compared.Diff.Removed,
	}, sealed)
	if err != nil {
		return 0, err
	}
	h.changed()
	return id, h.Expire(ctx)
}

func (h *History) sealed(ctx context.Context, attempt Attempt) (sealed sealedContents, err error) {
	if attempt.Before.Content != nil {
		if sealed.before, err = h.seal.close(ctx, attempt.Before.Content, purposeBefore(attempt.Path)); err != nil {
			return sealedContents{}, err
		}
	}
	if attempt.After.Content != nil {
		sealed.after, err = h.seal.close(ctx, attempt.After.Content, purposeAfter(attempt.Path))
	}
	return sealed, err
}

func purposeBefore(path string) string { return "before\n" + path }
func purposeAfter(path string) string  { return "after\n" + path }

// Discard forgets a change that was not made.
//
//	err := history.Discard(ctx, id)
func (h *History) Discard(ctx context.Context, id ID) error {
	defer h.changed()
	return h.kept.change(ctx, "forget a change that was not made", deleteChange, id)
}

// Expire deletes what is older than KeptFor. List and Begin do it too.
//
//	err := history.Expire(ctx)
func (h *History) Expire(ctx context.Context) error {
	return h.kept.makeRoom(ctx, h.clock.Now().Add(-KeptFor), maxKeptBytes)
}

// List returns the changes, newest first.
//
//	changes, err := history.List(ctx)
func (h *History) List(ctx context.Context) ([]Change, error) {
	if err := h.Expire(ctx); err != nil {
		return nil, err
	}
	return h.kept.list(ctx)
}

// Difference tells what a change did to the file.
//
//	comparison, err := history.Difference(ctx, id)
func (h *History) Difference(ctx context.Context, id ID) (linediff.Comparison, error) {
	change, sealed, err := h.kept.find(ctx, id)
	if err != nil {
		return linediff.Comparison{}, err
	}
	if err := h.openBefore(ctx, &change, sealed); err != nil {
		return linediff.Comparison{}, err
	}
	if err := h.openAfter(ctx, &change, sealed); err != nil {
		return linediff.Comparison{}, err
	}
	return Compare(change.Before, change.After), nil
}

func (h *History) openBefore(ctx context.Context, change *Change, sealed sealedContents) (err error) {
	if sealed.before != nil {
		change.Before.Content, err = h.seal.open(ctx, sealed.before, purposeBefore(change.Path))
	}
	return err
}

func (h *History) openAfter(ctx context.Context, change *Change, sealed sealedContents) (err error) {
	if sealed.after != nil {
		change.After.Content, err = h.seal.open(ctx, sealed.after, purposeAfter(change.Path))
	}
	return err
}

// Login returns the account that a change was made with. Undo needs a session of it.
//
//	login, err := history.Login(ctx, id)
func (h *History) Login(ctx context.Context, id ID) (Login, error) {
	change, _, err := h.kept.find(ctx, id)
	return change.Login, err
}

// DeleteAll forgets every change and the key of their contents. The files on the servers
// stay as they are.
//
//	err := history.DeleteAll(ctx)
func (h *History) DeleteAll(ctx context.Context) error {
	defer h.changed()
	if err := h.kept.change(ctx, "delete the changes of agents", deleteChanges); err != nil {
		return err
	}
	if err := h.seal.forget(ctx); err != nil {
		// Nothing is left to read with it, but for what the disk still holds.
		return fmt.Errorf("the changes are deleted: %w", err)
	}
	return nil
}
