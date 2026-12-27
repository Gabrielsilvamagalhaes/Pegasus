package mcp

import (
	"context"
	"slices"
	"sync/atomic"
)

// ToolCall is one call on its way to a tool.
//
//	command, isCommand := call.Input.(mcp.RunCommandInput)
type ToolCall struct {
	Client ClientID
	Tool   ToolName
	// Input is the decoded input the tool will run with, not the JSON the agent
	// sent: a gate that parsed the JSON again could read it differently.
	Input ToolInput

	record *callRecord
}

// ToolHandler answers a call. The agent reads the message of an *AgentError and
// only InternalErrorText for any other error.
//
//	output, err := next(ctx, call)
type ToolHandler func(ctx context.Context, call ToolCall) (ToolOutput, error)

// Gate stands between every call and its tool. It can refuse the call by not
// calling next, and look at the result that next returns. An output of its own
// must have the type the tool returns. An error from next is still the original
// one, with its details. A tool or an inner gate that panics is an error too.
//
// Every call the agent makes passes, also one the server refuses because it
// names no tool or its arguments do not fit: then Input is a RefusedInput. A
// gate that fails after next succeeded cannot undo what the tool did, so the
// agent is told not to repeat the call instead of that it failed.
//
//	func (p *PanicGate) Pass(ctx context.Context, call mcp.ToolCall, next mcp.ToolHandler) (mcp.ToolOutput, error) {
//		if p.blocked() { return nil, ErrAgentBlocked }
//		return next(ctx, call)
//	}
type Gate interface {
	Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error)
}

// dispatch is the one place every tool call goes through. The first gate of
// the setup is the outermost: it sees a call first and its result last. No
// internal error and no panic gets past it.
func (s *Server) dispatch(ctx context.Context, call ToolCall, tool ToolHandler) (ToolOutput, error) {
	call.record = &callRecord{}
	handler := contained(tool)
	for _, gate := range slices.Backward(s.setup.Gates) {
		handler = guardedBy(gate, handler)
	}
	output, err := handler(ctx, call)
	if err != nil {
		return nil, agentFacing(call, err)
	}
	return output, nil
}

// contained wraps every step and not only the whole chain, so a gate that
// records results also hears about a tool that panicked.
func contained(step ToolHandler) ToolHandler {
	return func(ctx context.Context, call ToolCall) (output ToolOutput, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				output, err = nil, panicFailure(call, recovered)
			}
		}()
		return step(ctx, call)
	}
}

// guardedBy notes whether next succeeded: when the gate then fails by accident,
// the agent must learn that the call did take effect (issue #13).
func guardedBy(gate Gate, next ToolHandler) ToolHandler {
	return func(ctx context.Context, call ToolCall) (ToolOutput, error) {
		var carriedOut atomic.Bool
		watched := func(ctx context.Context, call ToolCall) (ToolOutput, error) {
			output, err := next(ctx, call)
			carriedOut.Store(carriedOut.Load() || err == nil)
			return output, err
		}
		output, err := contained(func(ctx context.Context, call ToolCall) (ToolOutput, error) {
			return gate.Pass(ctx, call, watched)
		})(ctx, call)
		if err != nil && carriedOut.Load() {
			return nil, resultLost(call, err)
		}
		return output, err
	}
}
