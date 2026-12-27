package mcp

import (
	"context"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// notRunPrefix starts every text about a command that was not typed.
const notRunPrefix = "The command did not run"

// runningEntry is the entry of a command whose end was not seen yet.
type runningEntry struct {
	id       audit.EntryID
	client   ClientID
	decision audit.Decision
}

// auditResult reads what happened from the decision about the call and from
// what came back.
func auditResult(call ToolCall, output ToolOutput, err error) audit.Result {
	// A call that reaches no tool ran nothing, whoever decided about it.
	if _, isRefused := call.Input.(RefusedInput); isRefused {
		return audit.Result{Outcome: audit.OutcomeNotRun}
	}
	decision := call.Decision()
	result := audit.Result{Decision: audit.Decision(decision), Outcome: audit.OutcomeNotRun}
	if err != nil {
		// Without a decision that allows it, the tool never runs.
		allowed := decision == AllowedByPolicy || decision == ApprovedByUser
		if allowed && !saysNotRun(err) {
			result.Outcome = audit.OutcomeUnknown
		}
		return result
	}
	answer, isCommand := output.(RunCommandOutput)
	switch {
	case isCommand && answer.Status == StatusCompleted:
		result.Outcome, result.ExitCode = audit.OutcomeCompleted, answer.ExitCode
	case isCommand && (answer.Status == StatusRunning || answer.isTakenOver):
		result.Outcome = audit.OutcomeRunning
	}
	return result
}

func saysNotRun(err error) bool {
	visible := readableError(err)
	return visible != nil && (visible.Message == unknownSessionText || strings.HasPrefix(visible.Message, notRunPrefix))
}

func (g *auditGate) enter(id session.ID) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.inFlight[id]++
}

func (g *auditGate) leave(id session.ID) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.inFlight[id]--; g.inFlight[id] == 0 {
		delete(g.inFlight, id)
	}
}

// follow remembers the command that runs on. Once a later one reached the
// shell, the end of an earlier one can no longer be seen.
func (g *auditGate) follow(id session.ID, entry runningEntry, outcome audit.Outcome) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	switch outcome {
	case audit.OutcomeRunning:
		g.running[id] = entry
	case audit.OutcomeCompleted, audit.OutcomeUnknown:
		delete(g.running, id)
	}
}

// watchEnd completes the entry of a long command when run_command_output tells
// its exit code. That tool speaks of the last command of the session, so
// nothing is written when another one may have taken its place meanwhile.
func (g *auditGate) watchEnd(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isRead := call.Input.(ReadCommandInput)
	if !isRead {
		return next(ctx, call)
	}
	g.mutex.Lock()
	held, isHeld := g.running[input.SessionID]
	g.mutex.Unlock()
	output, err := next(ctx, call)
	answer, isCommand := output.(RunCommandOutput)
	if err != nil || !isHeld || !isCommand || answer.Status != StatusCompleted || held.client != call.Client {
		return output, err
	}
	if g.release(input.SessionID, held) {
		g.finish(ctx, call.Client, held.id,
			audit.Result{Decision: held.decision, Outcome: audit.OutcomeCompleted, ExitCode: answer.ExitCode})
	}
	return output, err
}

func (g *auditGate) release(id session.ID, held runningEntry) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.inFlight[id] > 0 || g.running[id] != held {
		return false
	}
	delete(g.running, id)
	return true
}
