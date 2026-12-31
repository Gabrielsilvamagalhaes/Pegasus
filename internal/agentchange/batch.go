package agentchange

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// BatchID names the changes of one copy of a folder. It is random, and empty for a change
// that belongs to none.
//
//	outcome, err := history.UndoBatch(ctx, change.Batch.ID, sessionID)
type BatchID string

// Batch is the copy of a folder that a change belongs to (issue #36).
//
//	agentchange.Attempt{Batch: agentchange.Batch{ID: id, Folder: "/srv/app/public"}}
type Batch struct {
	ID BatchID
	// Folder is where the folder really is on the server.
	Folder string
}

// BatchOutcome is what became of the files of a batch. The paths are sorted.
//
//	if len(outcome.Changed) > 0 { tellThatTheyStay(outcome.Changed) }
type BatchOutcome struct {
	// Turned counts those that are at the other version now.
	Turned int
	// Changed are those that somebody changed since. Nothing was done to them: each can be
	// undone by itself, which shows what would be lost.
	Changed []string
	// Failed are those that could not be written.
	Failed []string
}

// turnsAtOnce is how many files are written together. One after the other takes many
// round trips each.
const turnsAtOnce = 8

// turner is Undo or Redo.
type turner func(ctx context.Context, id ID, through session.ID, seen files.Version) (Outcome, error)

// UndoBatch undoes every change of a batch that can be, and leaves alone the files that
// somebody changed since. The folders that the copy created stay.
//
//	outcome, err := history.UndoBatch(ctx, change.Batch.ID, sessionID)
func (h *History) UndoBatch(ctx context.Context, batch BatchID, through session.ID) (BatchOutcome, error) {
	return h.turnBatch(ctx, batch, through, false, h.Undo)
}

// RedoBatch makes the changes of a batch again that were undone. It minds later changes as
// UndoBatch does.
//
//	outcome, err := history.RedoBatch(ctx, change.Batch.ID, sessionID)
func (h *History) RedoBatch(ctx context.Context, batch BatchID, through session.ID) (BatchOutcome, error) {
	return h.turnBatch(ctx, batch, through, true, h.Redo)
}

func (h *History) turnBatch(ctx context.Context, batch BatchID, through session.ID, isUndone bool, turn turner) (BatchOutcome, error) {
	changes, err := h.kept.listBatch(ctx, batch)
	if err != nil {
		return BatchOutcome{}, err
	}
	if len(changes) == 0 {
		return BatchOutcome{}, failed("expired", ErrUnknownChange)
	}
	toTurn := slices.DeleteFunc(changes, func(change Change) bool {
		return change.IsUndone() != isUndone || !change.CanTurn()
	})
	turning := &batchTurn{through: through, turn: turn}
	turning.runAll(ctx, toTurn)
	return turning.outcome, turning.end
}

// batchTurn gathers what became of the files.
type batchTurn struct {
	through session.ID
	turn    turner

	mutex   sync.Mutex
	outcome BatchOutcome
	// end is why no more files are tried.
	end error
}

func (b *batchTurn) runAll(ctx context.Context, changes []Change) {
	places := make(chan struct{}, turnsAtOnce)
	var running sync.WaitGroup
	for _, change := range changes {
		places <- struct{}{}
		running.Go(func() {
			defer func() { <-places }()
			b.run(ctx, change)
		})
	}
	running.Wait()
	slices.Sort(b.outcome.Changed)
	slices.Sort(b.outcome.Failed)
}

func (b *batchTurn) run(ctx context.Context, change Change) {
	if b.isOver() {
		return
	}
	outcome, err := b.turn(ctx, change.ID, b.through, "")
	b.mutex.Lock()
	defer b.mutex.Unlock()
	switch {
	case errors.Is(err, session.ErrUnknownSession), ctx.Err() != nil:
		b.end = cmp.Or(b.end, err, context.Cause(ctx))
	case err != nil:
		b.outcome.Failed = append(b.outcome.Failed, change.Path)
	case outcome.Changed != nil:
		b.outcome.Changed = append(b.outcome.Changed, change.Path)
	default:
		b.outcome.Turned++
	}
}

func (b *batchTurn) isOver() bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.end != nil
}

// BatchLogin returns the account that the files of a batch were copied with.
//
//	login, err := history.BatchLogin(ctx, change.Batch.ID)
func (h *History) BatchLogin(ctx context.Context, batch BatchID) (Login, error) {
	changes, err := h.kept.listBatch(ctx, batch)
	if err == nil && len(changes) == 0 {
		err = failed("expired", ErrUnknownChange)
	}
	if err != nil {
		return Login{}, err
	}
	return changes[0].Login, nil
}
