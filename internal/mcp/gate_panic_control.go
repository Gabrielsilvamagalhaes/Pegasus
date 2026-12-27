package mcp

import (
	"context"
	"log/slog"
	"sync"
)

// BlockStore remembers the block across restarts. *AgentBlockStore implements
// it.
//
//	var store mcp.BlockStore = mcp.NewAgentBlockStore(database)
type BlockStore interface {
	ReadBlocked(ctx context.Context) (bool, error)
	SaveBlocked(ctx context.Context, blocked bool) error
}

// PendingDenier denies what waits for the user. *approval.Queue implements it.
//
//	var denier mcp.PendingDenier = approval.NewQueue()
type PendingDenier interface {
	DenyAll() int
}

// PanicStatus says whether the agent is blocked, and whether that survives a
// restart.
//
//	if status.Blocked && !status.Saved { warnThatARestartForgets() }
type PanicStatus struct {
	Blocked bool `json:"blocked"`
	// Saved is false when the database could not be read or written.
	Saved bool `json:"saved"`
}

type runningCall struct {
	cancel context.CancelCauseFunc
}

// PanicGate is the panic button of the user (issue #17): while blocked no call
// gets past it. It is safe for concurrent use.
//
//	gate := mcp.NewPanicGate(ctx, store, approvals)
//	err := gate.Block(ctx)
type PanicGate struct {
	store     BlockStore
	approvals PendingDenier

	// saving keeps the writes to the store in order. It is taken before mutex.
	saving sync.Mutex
	mutex  sync.Mutex
	// presses counts Block, so that an Unblock never undoes a later press.
	presses int
	// unsaved counts the presses whose block is not written yet.
	unsaved int
	blocked bool
	saved   bool
	closed  bool
	running map[*runningCall]struct{}
	calls   sync.WaitGroup
}

// NewPanicGate returns the gate in the state saved last. It starts blocked when
// that cannot be read.
//
//	gate := mcp.NewPanicGate(ctx, mcp.NewAgentBlockStore(database), approvals)
func NewPanicGate(ctx context.Context, store BlockStore, approvals PendingDenier) *PanicGate {
	gate := &PanicGate{store: store, approvals: approvals, running: map[*runningCall]struct{}{}}
	blocked, err := store.ReadBlocked(ctx)
	if err != nil {
		slog.Error("agent_block_unreadable", "error", err.Error())
	}
	gate.blocked, gate.saved = blocked || err != nil, err == nil
	return gate
}

// Status returns the state of the block.
//
//	status := gate.Status()
func (g *PanicGate) Status() PanicStatus {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return PanicStatus{Blocked: g.blocked, Saved: g.saved}
}

// Block stops the agent everywhere: it blocks, cancels the calls in progress,
// denies what waits for the user and then saves. The agent stays blocked when
// saving fails, until the application quits.
//
//	err := gate.Block(ctx)
func (g *PanicGate) Block(ctx context.Context) error {
	g.stopCalls()
	denied := g.approvals.DenyAll()
	slog.Info("agent_blocked", "denied_requests", denied)
	g.saving.Lock()
	defer g.saving.Unlock()
	defer g.noteWritten()
	// A caller that stopped waiting must not leave the block unsaved.
	err := g.store.SaveBlocked(context.WithoutCancel(ctx), true)
	g.noteSaved(err == nil)
	return err
}

// Unblock lets the agent in again, once that is saved. It does nothing while a
// press is still being saved, so that a Block never loses to it. It is for a
// gesture of the user only: no tool may reach it.
//
//	err := gate.Unblock(ctx)
func (g *PanicGate) Unblock(ctx context.Context) error {
	g.saving.Lock()
	defer g.saving.Unlock()
	seen, isPressing := g.pressState()
	if isPressing {
		return nil
	}
	if err := g.store.SaveBlocked(ctx, false); err != nil {
		return err
	}
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.presses == seen {
		g.blocked, g.saved = false, true
		slog.Info("agent_unblocked")
	}
	return nil
}

func (g *PanicGate) pressState() (presses int, isPressing bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.presses, g.unsaved > 0
}

func (g *PanicGate) noteWritten() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.unsaved--
}

// Close cancels the calls in progress and waits for them. Call it when the
// application quits.
//
//	defer gate.Close()
func (g *PanicGate) Close() {
	g.mutex.Lock()
	g.closed = true
	for running := range g.running {
		running.cancel(nil)
	}
	g.mutex.Unlock()
	g.calls.Wait()
}

func (g *PanicGate) stopCalls() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.presses++
	g.unsaved++
	g.blocked, g.saved = true, false
	for running := range g.running {
		running.cancel(ErrAgentBlocked)
	}
}

func (g *PanicGate) noteSaved(saved bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.saved = saved
}
