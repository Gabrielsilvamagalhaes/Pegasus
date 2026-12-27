package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// ReadScreenName is the name of the read_screen tool.
//
//	call.Tool == mcp.ReadScreenName
const ReadScreenName ToolName = "read_screen"

// What the agent reads beside a screen, or in place of one.
const (
	screenOfUserNotice = "The user is in control of this terminal, so nothing of it can be read. If a command of yours was " +
		"running, it may still be. Tell them what you need and wait until they hand the terminal back."
	noScreenText = "The screen cannot be read: Pegasus does not follow the terminal of this session, because shell " +
		"integration is switched off for the host or its login shell is not bash or zsh."
)

// AgentScreenReader reads what the terminal of a session showed.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentScreenReader = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentScreenReader interface {
	ReadScreen(ctx context.Context, owner session.OwnerID, id session.ID, before int) (session.ScreenReport, error)
}

// ReadScreenInput says which lines to read.
//
//	mcp.ReadScreenInput{SessionID: id, BeforeLine: output.FirstLine}
type ReadScreenInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	BeforeLine int        `json:"before_line,omitempty" jsonschema:"read the lines before this one; leave it out for the last lines"`
}

func (ReadScreenInput) toolInput() {}

// ReadScreenOutput is what a terminal showed.
//
//	mcp.ReadScreenOutput{Status: mcp.StatusRunning, Screen: "Name: "}
type ReadScreenOutput struct {
	Status CommandStatus `json:"status" jsonschema:"how far the last command you ran in the session is: completed, running, running_or_waiting_for_input, outcome_unknown or no_command; or user_in_control"`
	// ExitCode is nil unless the command completed.
	ExitCode  *int   `json:"exit_code,omitempty" jsonschema:"only for a completed command"`
	Screen    string `json:"screen" jsonschema:"lines the terminal showed, without escape sequences"`
	Truncated bool   `json:"truncated" jsonschema:"whether there are lines before those in screen"`
	FirstLine int    `json:"first_line,omitempty" jsonschema:"the number of the first line in screen, counted from 1"`
	Notice    string `json:"notice,omitempty" jsonschema:"what to know or do about this result"`
}

func (ReadScreenOutput) toolOutput() {}

// NewReadScreenTool returns the tool that reads the end of what the terminal of a
// session showed, and further back on request. It gives nothing out while the user
// controls the terminal.
//
//	tools := []mcp.Tool{mcp.NewReadScreenTool(agentSessions)}
func NewReadScreenTool(sessions AgentScreenReader) Tool {
	text := toolText{
		name: ReadScreenName,
		description: "Reads what the terminal of one of your sessions showed, as the user saw it: prompts, commands and their " +
			"output, across commands. It returns the last lines, or the ones before a line. It also tells whether your last command " +
			"ended and its exit code. For the output of that command alone use run_command_output. Full-screen programs do not " +
			"read well. While the user controls the terminal there is nothing to read.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input ReadScreenInput) (ReadScreenOutput, error) {
		if input.BeforeLine < 0 {
			return ReadScreenOutput{}, &AgentError{Message: fmt.Sprintf(invalidBeforeFormat, input.BeforeLine)}
		}
		report, err := sessions.ReadScreen(ctx, session.OwnerID(client), input.SessionID, input.BeforeLine)
		if err != nil {
			return ReadScreenOutput{}, screenFailure(err)
		}
		return screenOutput(report), nil
	})
}

func screenFailure(err error) error {
	if errors.Is(err, session.ErrNoShellIntegration) {
		return &AgentError{Message: noScreenText}
	}
	return commandFailure(err)
}

func screenOutput(report session.ScreenReport) ReadScreenOutput {
	output := ReadScreenOutput{
		Status: statusOf(report.State), Screen: report.Lines.Text, FirstLine: report.Lines.FirstLine,
		Truncated: report.Lines.FirstLine > 1, Notice: truncationNotice(report.Lines, ReadScreenName),
	}
	switch report.State {
	case session.CommandCompleted:
		output.ExitCode = &report.ExitCode
	case session.CommandTakenOver:
		output.Notice = screenOfUserNotice
	case session.CommandMaybeWaiting:
		output.Notice = joinNotices(maybeWaitingNotice, output.Notice)
	}
	return output
}

func statusOf(state session.CommandState) CommandStatus {
	switch state {
	case session.CommandCompleted:
		return StatusCompleted
	case session.CommandMaybeWaiting:
		return StatusMaybeWaiting
	case session.CommandTakenOver:
		return StatusUserInControl
	case session.CommandNone:
		return StatusNoCommand
	case session.CommandLost:
		return StatusOutcomeUnknown
	default:
		return StatusRunning
	}
}
