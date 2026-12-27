package mcp

import (
	"context"
	"errors"
)

// AgentBlockedText is all the agent reads while the user has it blocked. It is
// fixed and names nothing of the user or a host.
//
//	text == mcp.AgentBlockedText
const AgentBlockedText = "agent blocked by user: the user stopped the agent in Pegasus. Do not retry or work around it. " +
	"A call that was in progress may have taken effect: check before you repeat it. Ask the user how to go on."

// ErrAgentBlocked answers every call while the agent is blocked.
//
//	if errors.Is(err, mcp.ErrAgentBlocked) { stop() }
var ErrAgentBlocked = &AgentError{Message: AgentBlockedText}

type gatedAnswer struct {
	output ToolOutput
	err    error
}

// unlessBlocked withholds the result of a call that the block interrupted.
func (a gatedAnswer) unlessBlocked(ctx context.Context) (ToolOutput, error) {
	if wasBlocked(ctx) {
		return nil, ErrAgentBlocked
	}
	return a.output, a.err
}

func wasBlocked(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), ErrAgentBlocked)
}

// Pass implements Gate. A blocked call returns at once, also when what it waits
// for does not look at its context. The abandoned step has a cancelled context
// and Close waits for it. The decision about the call says that it was blocked,
// for the audit.
func (g *PanicGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	output, err := g.answer(ctx, call, next)
	if errors.Is(err, ErrAgentBlocked) {
		call.noteBlocked()
	}
	return output, err
}

func (g *PanicGate) answer(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	guarded, answered, admitted := g.start(ctx, call, next)
	if !admitted {
		return nil, ErrAgentBlocked
	}
	select {
	case answer := <-answered:
		return answer.unlessBlocked(guarded)
	case <-guarded.Done():
	}
	if wasBlocked(guarded) {
		return nil, ErrAgentBlocked
	}
	// The agent left or cancelled: that waits for the tool, as without this gate.
	return (<-answered).unlessBlocked(guarded)
}

// start runs next with a context that Block cancels. Admission and the
// registration of that context are one step, so no call slips between them.
func (g *PanicGate) start(
	ctx context.Context, call ToolCall, next ToolHandler,
) (context.Context, <-chan gatedAnswer, bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.blocked || g.closed {
		return nil, nil, false
	}
	guarded, cancel := context.WithCancelCause(ctx)
	running := &runningCall{cancel: cancel}
	g.running[running] = struct{}{}
	answered := make(chan gatedAnswer, 1)
	g.calls.Go(func() {
		defer g.finish(running)
		output, err := next(guarded, call)
		answered <- gatedAnswer{output: output, err: err}
	})
	return guarded, answered, true
}

func (g *PanicGate) finish(running *runningCall) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	delete(g.running, running)
	running.cancel(nil)
}
