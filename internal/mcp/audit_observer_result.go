package mcp

import (
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
)

// notRunPrefix starts every text about a command that was not typed.
const notRunPrefix = "The command did not run"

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
	case isCommand && (answer.Status == StatusRunning || answer.Status == StatusMaybeWaiting || answer.isTakenOver):
		result.Outcome = audit.OutcomeRunning
	}
	return result
}

func saysNotRun(err error) bool {
	visible := readableError(err)
	return visible != nil && (visible.Message == unknownSessionText || strings.HasPrefix(visible.Message, notRunPrefix))
}
