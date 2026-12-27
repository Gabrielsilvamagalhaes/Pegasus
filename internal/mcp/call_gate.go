package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
)

// CallDecision is who let a call through or stopped it, for the tools that need
// a decision. It travels with the call, so that gates which do not know each
// other work together: a policy decides, the approval gate asks only when
// nobody decided, and an audit reads the decision after next returned.
//
//	call.Decide(mcp.AllowedByPolicy)
type CallDecision string

// The decisions about a call.
const (
	// Undecided is also how a gate takes a decision back: the user is asked.
	Undecided       CallDecision = ""
	AllowedByPolicy CallDecision = "allowed_by_policy"
	ApprovedByUser  CallDecision = "approved"
	DeniedByUser    CallDecision = "denied"
	ApprovalExpired CallDecision = "approval_timed_out"
	// BlockedByUser is the panic button. No later decision replaces it.
	BlockedByUser = CallDecision(audit.DecisionBlockedByUser)
)

// callRecord is shared by every copy of one ToolCall.
type callRecord struct {
	mutex    sync.Mutex
	decision CallDecision
	input    ToolInput
	// sealed is set by the block, which a call still on its way must not undo.
	sealed bool
}

// Decide records the decision about this call with this exact input. The last
// one counts.
//
//	if policy.Allows(input.Command) { call.Decide(mcp.AllowedByPolicy) }
func (c ToolCall) Decide(decision CallDecision) {
	c.record.mutex.Lock()
	defer c.record.mutex.Unlock()
	if c.record.sealed {
		return
	}
	c.record.decision, c.record.input = decision, c.Input
}

// noteBlocked records that the block ended the call. Who allowed a command
// stays, because it may have run.
func (c ToolCall) noteBlocked() {
	c.record.mutex.Lock()
	defer c.record.mutex.Unlock()
	if c.record.decision == AllowedByPolicy || c.record.decision == ApprovedByUser {
		return
	}
	c.record.decision, c.record.sealed = BlockedByUser, true
}

// Decision returns the last decision about the call.
//
//	output, err := next(ctx, call)
//	record(call.Decision())
func (c ToolCall) Decision() CallDecision {
	c.record.mutex.Lock()
	defer c.record.mutex.Unlock()
	return c.record.decision
}

// isAllowed is what a tool that needs a decision checks. An input that is not
// the one decided about is not allowed. Its type must be comparable.
func (c ToolCall) isAllowed() bool {
	decision := c.Decision()
	c.record.mutex.Lock()
	defer c.record.mutex.Unlock()
	return (decision == AllowedByPolicy || decision == ApprovedByUser) && c.record.input == c.Input
}

// RefusedInput is the input of a call that reaches no tool, because there is
// none with that name or the arguments do not fit its schema. The agent chose
// every byte of it.
//
//	refused, isRefused := call.Input.(mcp.RefusedInput)
type RefusedInput struct {
	Arguments json.RawMessage
}

func (RefusedInput) toolInput() {}

// maxRefusedName is as long as the name of a tool can be.
const maxRefusedName = 128

type reachedToolKey struct{}

// noteToolReached tells passRefusedCalls that the call is in the hands of
// dispatch.
func noteToolReached(ctx context.Context) {
	if reached, ok := ctx.Value(reachedToolKey{}).(*bool); ok {
		*reached = true
	}
}

// passRefusedCalls sends the calls that the SDK refuses by itself through the
// gates too, with a RefusedInput. The agent reads what the SDK says, unless a
// gate says something else.
func (s *Server) passRefusedCalls(client ClientID) mcpsdk.Middleware {
	return func(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
		return func(ctx context.Context, method string, request mcpsdk.Request) (mcpsdk.Result, error) {
			called, isCall := request.(*mcpsdk.CallToolRequest)
			if !isCall || called.Params == nil {
				return next(ctx, method, request)
			}
			reached := false
			result, err := next(context.WithValue(ctx, reachedToolKey{}, &reached), method, request)
			if reached {
				return result, err
			}
			if replaced := s.passRefused(ctx, client, called.Params); replaced != nil {
				return replaced, nil
			}
			return result, err
		}
	}
}

// passRefused returns what a gate answered in place of the refusal, or nil.
func (s *Server) passRefused(ctx context.Context, client ClientID, params *mcpsdk.CallToolParamsRaw) mcpsdk.Result {
	name := ToolName(params.Name[:min(len(params.Name), maxRefusedName)])
	slog.Warn("agent_call_refused", "client_id", client, "tool", name)
	refusal := &AgentError{Message: "the call does not fit any tool"}
	_, err := s.dispatch(ctx, ToolCall{Client: client, Tool: name, Input: RefusedInput{Arguments: params.Arguments}},
		func(context.Context, ToolCall) (ToolOutput, error) { return nil, refusal })
	if err == nil || errors.Is(err, refusal) {
		return nil
	}
	replaced := &mcpsdk.CallToolResult{}
	replaced.SetError(err)
	return replaced
}
