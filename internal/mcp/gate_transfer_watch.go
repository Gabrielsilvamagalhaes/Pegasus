package mcp

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// transferTimes bounds a transfer. The wait for the user has a limit of its own.
type transferTimes struct {
	// open is for starting SFTP and looking at both ends.
	open time.Duration
	// openFolder is for looking at everything in a folder on both ends.
	openFolder time.Duration
	// copy is generous: the largest file at 30 KB a second fits.
	copy time.Duration
	// watch is how often the session is looked at during the copy.
	watch time.Duration
}

var defaultTransferTimes = transferTimes{
	open: time.Minute, openFolder: 5 * time.Minute, copy: time.Hour, watch: 500 * time.Millisecond,
}

// Why a transfer was stopped, as the cause of the end of its context.
var (
	errTransferTaken  = errors.New("the user took control of the terminal")
	errTransferCutOff = errors.New("the session ended, the user stopped sharing it, or its host was switched off for agents")
	errTransferSlow   = errors.New("it took longer than Pegasus allows")
	errFolderStopped  = errors.New("the user stopped it")
)

func (a *transferAttempt) stopAfter(limit time.Duration) *time.Timer {
	return time.AfterFunc(limit, func() { a.stop(errTransferSlow) })
}

// copy has the tool copy the file.
func (a *transferAttempt) copy(ctx context.Context, plan *transfer.Plan) (ToolOutput, error) {
	plan.Confirm = a.confirmed(plan)
	return a.runWatched(ctx, plannedTransfer{plan: plan, settle: a.settle})
}

// confirmed is asked right before a file is put in place. A small file is there before
// anybody looks again, so the session is also looked at then (issue #22).
func (a *transferAttempt) confirmed(plan *transfer.Plan) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		a.stopIfChanged(ctx)
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		return a.keepChange(ctx, plan)
	}
}

// runWatched has the tool run planned, for as long as the user lets the agent use the
// session.
func (a *transferAttempt) runWatched(ctx context.Context, planned plannedTransfer) (ToolOutput, error) {
	defer a.stopAfter(a.gate.limits.copy).Stop()
	watching, done := context.WithCancel(ctx)
	var watcher sync.WaitGroup
	defer watcher.Wait()
	defer done()
	watcher.Go(func() { a.watch(watching) })
	planned.input, planned.session = a.call.Input, a.found.ID
	return a.next(context.WithValue(ctx, plannedKey{}, planned), a.call)
}

// watch stops the copy when the session ends, the host is switched off, or the
// user takes the terminal or stops sharing it.
func (a *transferAttempt) watch(ctx context.Context) {
	end := a.gate.sessions.SessionEnd(a.found.ID)
	ticker := time.NewTicker(a.gate.limits.watch)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-end:
			a.stop(errTransferCutOff)
			return
		case <-a.lost:
			a.stop(errTransferCutOff)
			return
		case <-ticker.C:
			a.stopIfChanged(ctx)
		}
	}
}

func (a *transferAttempt) stopIfChanged(ctx context.Context) {
	refusal, err := a.changedSince(ctx)
	switch {
	case ctx.Err() != nil:
		return
	case err != nil, a.isLost():
		a.stop(errTransferCutOff)
	case refusal != nil:
		a.stop(errTransferTaken)
	}
}

// isLost also holds once the user shared the session with the same client again.
func (a *transferAttempt) isLost() bool {
	select {
	case <-a.lost:
		return true
	default:
		return false
	}
}
