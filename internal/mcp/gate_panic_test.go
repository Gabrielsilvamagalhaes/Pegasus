package mcp

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

// FakeBlockStore keeps the block in memory and fails with Err.
type FakeBlockStore struct {
	Err error
	// BeforeSave runs before each write.
	BeforeSave func(blocked bool)

	mutex   sync.Mutex
	blocked bool
}

func (f *FakeBlockStore) ReadBlocked(context.Context) (bool, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.blocked, f.Err
}

func (f *FakeBlockStore) SaveBlocked(_ context.Context, blocked bool) error {
	if f.BeforeSave != nil {
		f.BeforeSave(blocked)
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.Err == nil {
		f.blocked = blocked
	}
	return f.Err
}

// FakePendingDenier counts the calls of DenyAll and passes them on to Queue.
type FakePendingDenier struct {
	Calls int
	Queue *approval.Queue
	// OnDeny runs inside DenyAll, between the press and its saving.
	OnDeny func()
}

func (f *FakePendingDenier) DenyAll() int {
	f.Calls++
	if f.OnDeny != nil {
		f.OnDeny()
	}
	if f.Queue == nil {
		return 0
	}
	return f.Queue.DenyAll()
}

// FakeHoldingGate keeps a call that passed the panic gate until Release is
// closed, whatever happens to its context.
type FakeHoldingGate struct {
	Held     chan context.Context
	Release  chan struct{}
	Returned chan error
}

func newFakeHoldingGate() FakeHoldingGate {
	return FakeHoldingGate{
		Held: make(chan context.Context, 4), Release: make(chan struct{}), Returned: make(chan error, 4),
	}
}

func (f FakeHoldingGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	f.Held <- ctx
	<-f.Release
	output, err := next(ctx, call)
	f.Returned <- err
	return output, err
}

func newPanicGate(t *testing.T, store BlockStore) (*PanicGate, *FakePendingDenier) {
	t.Helper()
	denier := &FakePendingDenier{}
	gate := NewPanicGate(t.Context(), store, denier)
	t.Cleanup(gate.Close)
	return gate, denier
}

func block(t *testing.T, gate *PanicGate) {
	t.Helper()
	if err := gate.Block(t.Context()); err != nil {
		t.Fatalf("Block() error = %v", err)
	}
}

func TestABlockedAgentReachesNoTool(t *testing.T) {
	gate, denier := newPanicGate(t, &FakeBlockStore{})
	desk := newCommandDesk(t, repeating, gate).open(t)
	block(t, gate)
	calls := map[ToolName]any{
		OpenSessionName:      OpenSessionInput{HostID: desk.hostID},
		CloseSessionName:     CloseSessionInput{SessionID: desk.id},
		RunCommandName:       RunCommandInput{SessionID: desk.id, Command: "ls"},
		RunCommandOutputName: ReadCommandInput{SessionID: desk.id},
		"list_hosts":         map[string]any{},
		"list_sessions":      map[string]any{},
		"no_such_tool":       map[string]any{},
		"open_session ":      map[string]any{"wrong": 1},
	}
	for name, input := range calls {
		expectRefusal(t, call(t, desk.agent, ToolName(strings.TrimSpace(string(name))), input), AgentBlockedText)
	}
	expectRefusal(t, call(t, desk.agent, RunCommandName, map[string]any{"command": 3}), AgentBlockedText)
	desk.expectNothingTyped(t)
	if denier.Calls != 1 || len(desk.asked) != 0 || len(desk.registry.List()) != 1 {
		t.Errorf("denied %d times, %d requests, %d sessions", denier.Calls, len(desk.asked), len(desk.registry.List()))
	}
}

func TestTheAgentIsBackOnlyAfterUnblock(t *testing.T) {
	gate, _ := newPanicGate(t, &FakeBlockStore{})
	desk := newCommandDesk(t, repeating, gate).open(t)
	block(t, gate)
	if err := gate.Unblock(t.Context()); err != nil {
		t.Fatalf("Unblock() error = %v", err)
	}
	if output := desk.approved(t, "ls"); output.Status != StatusCompleted {
		t.Errorf("run_command = %+v, want it completed", output)
	}
}

func TestBlockingDeniesTheRequestThatWaits(t *testing.T) {
	denier := &FakePendingDenier{}
	gate := NewPanicGate(t.Context(), &FakeBlockStore{}, denier)
	t.Cleanup(gate.Close)
	desk := newCommandDesk(t, repeating, gate).open(t)
	denier.Queue = desk.approvals
	results := desk.start(t.Context(), "rm x")
	receive(t, desk.asked)
	block(t, gate)
	expectRefusal(t, receive(t, results), AgentBlockedText)
	receive(t, desk.settled)
	desk.expectNothingTyped(t)
}

func TestACallThatPassedTheGateBeforeThePressTypesNothing(t *testing.T) {
	gate, _ := newPanicGate(t, &FakeBlockStore{})
	held := newFakeHoldingGate()
	desk := newCommandDesk(t, repeating, gate, passOnly(RunCommandName, held), FakePolicyGate{Decision: AllowedByPolicy}).open(t)
	results := desk.start(t.Context(), "ls")
	guarded := receive(t, held.Held)
	block(t, gate)
	expectRefusal(t, receive(t, results), AgentBlockedText)
	if guarded.Err() == nil {
		t.Error("the context of the call was not cancelled")
	}
	close(held.Release)
	if err := receive(t, held.Returned); err == nil {
		t.Error("run_command ran after the press")
	}
	desk.expectNothingTyped(t)
}

// FakeOneToolGate applies Gate to the calls of one tool.
type FakeOneToolGate struct {
	Tool ToolName
	Gate Gate
}

func passOnly(tool ToolName, gate Gate) Gate { return FakeOneToolGate{Tool: tool, Gate: gate} }

func (f FakeOneToolGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	if call.Tool != f.Tool {
		return next(ctx, call)
	}
	return f.Gate.Pass(ctx, call, next)
}

func TestARunningCommandCallReturnsAtThePress(t *testing.T) {
	gate, _ := newPanicGate(t, &FakeBlockStore{})
	started, finish := make(chan struct{}), make(chan struct{})
	desk := newCommandDesk(t, func(string, func(string)) int {
		close(started)
		<-finish
		return 0
	}, gate, FakePolicyGate{Decision: AllowedByPolicy}).open(t)
	defer close(finish)
	results := desk.start(t.Context(), "sleep 100")
	receive(t, started)
	block(t, gate)
	expectRefusal(t, receive(t, results), AgentBlockedText)
}

func TestAnUnsavedBlockStillBlocks(t *testing.T) {
	store := &FakeBlockStore{}
	gate, _ := newPanicGate(t, store)
	store.Err = errors.New("disk full")
	if err := gate.Block(t.Context()); err == nil {
		t.Error("Block() = nil, want the failure to save")
	}
	if got := gate.Status(); got != (PanicStatus{Blocked: true}) {
		t.Errorf("Status() = %+v, want blocked and unsaved", got)
	}
	agent := serve(t, Setup{Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{gate}}).connect(t)
	expectRefusal(t, callListHosts(t, agent), AgentBlockedText)
}

func TestTheBlockIsSavedBeforeBlockReturns(t *testing.T) {
	store := &FakeBlockStore{}
	gate, _ := newPanicGate(t, store)
	block(t, gate)
	restarted, _ := newPanicGate(t, store)
	if got := restarted.Status(); got != (PanicStatus{Blocked: true, Saved: true}) {
		t.Errorf("Status() after a restart = %+v, want blocked", got)
	}
}

func TestAnUnblockNeverUndoesALaterPress(t *testing.T) {
	store := &FakeBlockStore{}
	gate, _ := newPanicGate(t, store)
	block(t, gate)
	writing, finish := make(chan struct{}), make(chan struct{})
	store.BeforeSave = func(blocked bool) {
		if !blocked {
			close(writing)
			<-finish
		}
	}
	var changes sync.WaitGroup
	changes.Go(func() { _ = gate.Unblock(context.Background()) })
	receive(t, writing)
	changes.Go(func() { _ = gate.Block(context.Background()) })
	for gate.pressCount() < 2 {
		runtime.Gosched()
	}
	close(finish)
	changes.Wait()
	if saved, _ := store.ReadBlocked(t.Context()); !saved || !gate.Status().Blocked {
		t.Errorf("saved %t, status %+v; want the press to win", saved, gate.Status())
	}
}

func (g *PanicGate) pressCount() int {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.presses
}

func TestAToolThatIgnoresItsContextDoesNotHoldTheAgent(t *testing.T) {
	gate, _ := newPanicGate(t, &FakeBlockStore{})
	held := newFakeHoldingGate()
	setup := Setup{Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{gate, held}}
	agent := serve(t, setup).connect(t)
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := agent.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "list_hosts"})
		results <- result
	}()
	receive(t, held.Held)
	block(t, gate)
	expectRefusal(t, receive(t, results), AgentBlockedText)
	close(held.Release)
}

func TestAnUnblockDuringAPressDoesNotSplitMemoryAndDisk(t *testing.T) {
	store := &FakeBlockStore{}
	gate, denier := newPanicGate(t, store)
	denier.OnDeny = func() {
		if err := gate.Unblock(context.Background()); err != nil {
			t.Errorf("Unblock() error = %v", err)
		}
	}
	block(t, gate)
	if saved, _ := store.ReadBlocked(t.Context()); !saved || gate.Status() != (PanicStatus{Blocked: true, Saved: true}) {
		t.Errorf("saved %t, status %+v; want both blocked", saved, gate.Status())
	}
}
