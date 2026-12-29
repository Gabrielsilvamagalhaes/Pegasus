package agentchange

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Outcome is what became of Undo or Redo.
//
//	if outcome.Changed != nil { askWhetherToLoseThat(*outcome.Changed) }
type Outcome struct {
	// Changed is set when nothing was done because somebody changed the file since.
	Changed *Interference
}

// Interference is the file as somebody left it after the agent, or after the undo.
//
//	outcome, err = history.Undo(ctx, id, sessionID, outcome.Changed.Version)
type Interference struct {
	// Exists is false when the file is gone.
	Exists     bool
	ModifiedAt time.Time
	// Version is what Undo or Redo takes to replace this file all the same.
	Version files.Version
	// Effect is what going on would do to the file.
	Effect linediff.Comparison
}

// turn is one Undo or Redo: it takes a file from one version of a change to the other.
type turn struct {
	history  *History
	session  session.ID
	change   Change
	from, to Version
	// seen is the version that the user agreed to lose, or empty.
	seen files.Version
}

// Undo puts the earlier version of a file back, or removes the file that the agent
// created. Nothing is done when the file is not as the agent left it, unless seen is the
// version it has: take that from the outcome, once the user agreed to lose it.
//
//	outcome, err := history.Undo(ctx, id, sessionID, "")
func (h *History) Undo(ctx context.Context, id ID, through session.ID, seen files.Version) (Outcome, error) {
	change, sealed, err := h.kept.find(ctx, id)
	if err != nil {
		return Outcome{}, err
	}
	if err := h.openBefore(ctx, &change, sealed); err != nil {
		return Outcome{}, err
	}
	undoing := turn{history: h, session: through, change: change, from: change.After, to: change.Before, seen: seen}
	return undoing.run(ctx, h.clock.Now())
}

// Redo makes a change again that was undone. It minds later changes as Undo does.
//
//	outcome, err := history.Redo(ctx, id, sessionID, "")
func (h *History) Redo(ctx context.Context, id ID, through session.ID, seen files.Version) (Outcome, error) {
	change, sealed, err := h.kept.find(ctx, id)
	if err != nil {
		return Outcome{}, err
	}
	if err := h.openAfter(ctx, &change, sealed); err != nil {
		return Outcome{}, err
	}
	redoing := turn{history: h, session: through, change: change, from: change.Before, to: change.After, seen: seen}
	return redoing.run(ctx, time.Time{})
}

// maxLooks is how often the file is looked at when it changes between a look and a write.
const maxLooks = 3

// run also succeeds when the version is there already, as after an undo whose answer was
// lost with the connection.
func (t turn) run(ctx context.Context, undoneAt time.Time) (Outcome, error) {
	if t.to.Exists && t.to.Content == nil {
		return Outcome{}, failed("not_kept", fmt.Errorf("%w: %d", ErrNotKept, t.change.ID))
	}
	changed, err := t.write(ctx)
	for looks := 1; looks < maxLooks && isOvertaken(err); looks++ {
		changed, err = t.write(ctx)
	}
	if changed != nil || err != nil {
		return Outcome{Changed: changed}, err
	}
	defer t.history.changed()
	return Outcome{}, t.history.kept.mark(ctx, t.change.ID, undoneAt)
}

// isOvertaken tells that the file changed between the look and the write.
func isOvertaken(err error) bool {
	return errors.Is(err, files.ErrChanged) || errors.Is(err, files.ErrExists)
}

// write returns the interference when the file is not the expected version.
func (t turn) write(ctx context.Context) (*Interference, error) {
	now, err := t.history.server.Look(ctx, t.session, t.change.Path)
	switch {
	case err != nil:
		return nil, err
	case now.Version == t.to.Mark:
		return nil, nil
	case now.Version != t.expected():
		return t.interference(now), nil
	default:
		return nil, t.replace(ctx, now)
	}
}

func (t turn) expected() files.Version {
	if t.seen != "" {
		return t.seen
	}
	return t.from.Mark
}

func (t turn) replace(ctx context.Context, now files.Sight) error {
	server, path := t.history.server, t.change.Path
	switch {
	case !t.to.Exists:
		return server.Remove(ctx, t.session, path, now.Version)
	case !now.Exists:
		return server.Recreate(ctx, t.session, path, t.to.Content, t.to.Mode)
	default:
		_, err := server.Save(ctx, t.session, path, string(t.to.Content), now.Version)
		return err
	}
}

func (t turn) interference(now files.Sight) *Interference {
	left := linediff.File{Exists: now.Exists, Size: now.Size, Content: now.Content}
	return &Interference{
		Exists: now.Exists, ModifiedAt: now.ModifiedAt, Version: now.Version,
		Effect: linediff.CompareFiles(left, t.to.file()),
	}
}
