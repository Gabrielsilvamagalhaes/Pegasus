package mcp

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
)

// InternalErrorText is all the agent learns about a failure nobody meant it to
// see. The details are in the log.
//
//	text == mcp.InternalErrorText
const InternalErrorText = "Pegasus could not complete this call because of an internal error"

// ResultLostText is what the agent reads when its call was carried out and the
// result could not be returned. Without it the agent would repeat the action.
//
//	text == mcp.ResultLostText
const ResultLostText = "Pegasus carried out this call, but could not return its result because of an internal error. " +
	"Do not repeat the call: check its effect first."

// AgentError is a failure the agent is meant to read. A tool or a gate returns
// one on purpose; any other error is replaced by InternalErrorText, because its
// message may name local paths or other details of the user's machine. Message
// never holds a secret.
//
//	return nil, &mcp.AgentError{Message: "host is not enabled for the agent"}
type AgentError struct {
	Message string
}

// Error returns the message for the agent.
//
//	(&mcp.AgentError{Message: "denied by the user"}).Error() // "denied by the user"
func (e *AgentError) Error() string {
	if e == nil {
		return "nil *AgentError: expected a message for the agent"
	}
	return e.Message
}

// agentFacing returns what the agent may see of err and logs the rest. An
// AgentError is returned without what wraps it: only its own message was
// written for the agent. A nil one, which is a mistake of a tool, says nothing.
func agentFacing(call ToolCall, err error) error {
	if visible := readableError(err); visible != nil {
		return visible
	}
	slog.Error("agent_call_failed", "client_id", call.Client, "tool", call.Tool, "error", err.Error())
	return &AgentError{Message: InternalErrorText}
}

func readableError(err error) *AgentError {
	var visible *AgentError
	if errors.As(err, &visible) {
		return visible
	}
	return nil
}

// resultLost keeps the message of a gate that refuses a result on purpose.
func resultLost(call ToolCall, err error) error {
	if readableError(err) != nil {
		return err
	}
	slog.Error("agent_result_lost", "client_id", call.Client, "tool", call.Tool, "error", err.Error())
	return &AgentError{Message: ResultLostText}
}

// panicFailure turns a recovered panic into an error, so one broken tool or
// gate fails its call instead of the application and every open session.
func panicFailure(call ToolCall, recovered any) error {
	slog.Error("agent_call_panicked", "client_id", call.Client, "tool", call.Tool,
		"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
	return fmt.Errorf("panic while answering %s: %v", call.Tool, recovered)
}
