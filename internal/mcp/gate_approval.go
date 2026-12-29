package mcp

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What the agent reads when the user is not even asked.
const (
	approvalPendingText = "The command did not run and the user was not asked: another request is waiting for the user. " +
		"Wait for that call to return."
	askedAgainFormat = "The command did not run and the user was not asked: a request in this session was denied, " +
		"left unanswered or cancelled a moment ago. Wait up to %.0f seconds, and ask the user how to go on."
	quittingText = "The command did not run: Pegasus is closing."
)

// CommandChecker tells whether a command could run, before the user is asked.
// *session.AgentSessions implements it.
//
//	var sessions mcp.CommandChecker = session.NewAgentSessions(hosts, hostSessions, registry)
type CommandChecker interface {
	CheckCommand(ctx context.Context, owner session.OwnerID, id session.ID, command string) (session.AgentSession, error)
	// CheckReturn is CheckCommand while the user has the terminal, and ReturnTo gives it
	// back for the command they approved.
	CheckReturn(ctx context.Context, owner session.OwnerID, id session.ID, command string) (session.AgentSession, error)
	ReturnTo(ctx context.Context, owner session.OwnerID, id session.ID) (context.Context, error)
	// SessionEnd is closed when the session ends.
	SessionEnd(id session.ID) <-chan struct{}
}

// Approver asks the user. *approval.Queue implements it.
//
//	var approver mcp.Approver = approval.NewQueue()
type Approver interface {
	Ask(ctx context.Context, request approval.Request) (approval.Decision, error)
}

type approvalGate struct {
	sessions CommandChecker
	approver Approver
}

// NewApprovalGate returns the gate that asks the user about every command no
// outer gate allowed with ToolCall.Decide. It belongs last in the list, next to
// the tools: what waits for the user has passed every other gate. The approval
// is for that call only. The tool looks at the session again when it runs. What
// the user says with a denial is in the field user_message of the result.
//
//	gates := []mcp.Gate{mcp.NewApprovalGate(agentSessions, approvals)}
func NewApprovalGate(sessions CommandChecker, approver Approver) Gate {
	return approvalGate{sessions: sessions, approver: approver}
}

// Pass implements Gate.
func (g approvalGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isCommand := call.Input.(RunCommandInput)
	if !isCommand || call.isAllowed() {
		return next(ctx, call)
	}
	decision, err := g.ask(ctx, call.Client, input)
	if err != nil {
		return nil, err
	}
	if decision.Verdict == approval.Approved {
		call.Decide(approvedBy(decision))
		return g.runApproved(ctx, call, decision, next)
	}
	return notApproved(call, decision)
}

// runApproved concludes the decision with what the audit will say, so that a
// command is allowed for good only if it ran.
func (g approvalGate) runApproved(
	ctx context.Context, call ToolCall, decision approval.Decision, next ToolHandler,
) (ToolOutput, error) {
	hasRun := false
	defer func() { decision.Conclude(ctx, hasRun) }()
	running, err := g.returned(ctx, call)
	if err != nil {
		return nil, commandFailure(err)
	}
	output, err := next(running, call)
	outcome := auditResult(call, output, err).Outcome
	hasRun = outcome == audit.OutcomeCompleted || outcome == audit.OutcomeRunning
	return output, err
}

// returned gives the terminal back first when the user had it as they were asked.
func (g approvalGate) returned(ctx context.Context, call ToolCall) (context.Context, error) {
	input, isCommand := call.Input.(RunCommandInput)
	if !isCommand || !needsReturn(ctx) {
		return ctx, nil
	}
	return g.sessions.ReturnTo(ctx, session.OwnerID(call.Client), input.SessionID)
}

func notApproved(call ToolCall, decision approval.Decision) (ToolOutput, error) {
	switch decision.Verdict {
	case approval.Expired:
		call.Decide(ApprovalExpired)
		return RunCommandOutput{Status: StatusApprovalTimedOut, Notice: approvalTimedOutNotice}, nil
	case approval.Withdrawn:
		return nil, errUserInControl
	default:
		call.Decide(DeniedByUser)
		return withUserMessage(RunCommandOutput{Status: StatusDenied, Notice: deniedNotice}, decision.Message), nil
	}
}

func (g approvalGate) ask(ctx context.Context, client ClientID, input RunCommandInput) (approval.Decision, error) {
	check := g.sessions.CheckCommand
	if needsReturn(ctx) {
		check = g.sessions.CheckReturn
	}
	found, err := check(ctx, session.OwnerID(client), input.SessionID, input.Command)
	if err != nil {
		return approval.Decision{}, commandFailure(err)
	}
	decision, err := g.askWhileOpen(ctx, approval.Request{
		Kind: approval.CommandKind, SessionID: found.ID, HostID: found.HostID, Text: input.Command, Reason: askReasonOf(ctx),
		ReturnsTerminal: needsReturn(ctx),
	})
	if err != nil {
		return approval.Decision{}, approvalFailure(err)
	}
	return decision, nil
}

// askWhileOpen drops the request when its session ends, instead of having the
// agent wait for an answer that changes nothing.
func (g approvalGate) askWhileOpen(ctx context.Context, request approval.Request) (approval.Decision, error) {
	end := g.sessions.SessionEnd(request.SessionID)
	asking, giveUp := context.WithCancel(ctx)
	var watching sync.WaitGroup
	defer watching.Wait()
	defer giveUp()
	watching.Go(func() {
		select {
		case <-end:
			giveUp()
		case <-asking.Done():
		}
	})
	decision, err := g.approver.Ask(asking, request)
	if err != nil && ctx.Err() == nil && asking.Err() != nil {
		return approval.Decision{}, session.ErrUnknownSession
	}
	return decision, err
}

func approvalFailure(err error) error {
	switch {
	case errors.Is(err, approval.ErrTooManyPending):
		return &AgentError{Message: approvalPendingText}
	case errors.Is(err, approval.ErrAskedAgain):
		return &AgentError{Message: fmt.Sprintf(askedAgainFormat, approval.RepeatCooldown.Seconds())}
	case errors.Is(err, approval.ErrClosed):
		return &AgentError{Message: quittingText}
	default:
		return ownedSessionFailure(err)
	}
}
