package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// RunCommandName is the name of the run_command tool.
//
//	call.Tool == mcp.RunCommandName
const RunCommandName ToolName = "run_command"

// CommandStatus is how a call of run_command ended.
//
//	if output.Status == mcp.StatusCompleted { use(*output.ExitCode) }
type CommandStatus string

// The ways a call of run_command ends without being an error.
const (
	StatusCompleted CommandStatus = "completed"
	// StatusRunning means that the command outlasted the call.
	StatusRunning CommandStatus = "running"
	// StatusMaybeWaiting means that the command did not end and has been silent for
	// a while.
	StatusMaybeWaiting CommandStatus = "running_or_waiting_for_input"
	StatusDenied       CommandStatus = "denied"
	// StatusApprovalTimedOut means that the user did not answer.
	StatusApprovalTimedOut CommandStatus = "approval_timed_out"
)

// What the agent reads beside the status, or in place of a result.
const (
	runningNotice = "The command is still running in the terminal, where the user sees it. This session takes no other " +
		"command until it ends. Use run_command_output to follow it and to learn its exit code. If it never ends, " +
		"stop it with ctrl+c through send_input, ask the user to act in the tab, or close the session with close_session."
	maybeWaitingNotice = "The command has not ended and has printed nothing for a while: it may still be working, or it waits " +
		"for input. The last lines it printed tell which. Answer it with send_input, which the user approves outside auto mode, unless it " +
		"asks for a password or another secret: only the user types those. They were notified, and can answer in the tab, " +
		"which gives them control of the terminal. If it only takes long, use " +
		"run_command_output to follow it and to learn its exit code. This session takes no other command until it ends. " +
		"close_session stops it."
	fullScreenNotice = "A program draws on the whole screen of the terminal, so what it printed is left out here. Use read_screen " +
		"to see the screen, and send_input to press its keys, such as q in htop. This session takes no other command until the " +
		"program ends."
	deniedNotice = "The user denied this command and it did not run. Do not try it again or work around it. " +
		"Ask the user how to go on."
	approvalTimedOutNotice = "The user did not answer in time and the command did not run. Ask the user before trying again."

	noShellIntegrationText = "The command did not run: Pegasus cannot follow commands in this session. Either shell " +
		"integration is switched off for the host, or its login shell is not bash or zsh, is older than version 5.1, has " +
		"bracketed paste turned off, is still busy with its startup files or did not let itself be prepared, for " +
		"instance because the user typed first. " +
		"Ask the user to check the shell and the settings of the host in Pegasus, and then open a new session."
	commandRunningText = "The command did not run: an earlier command is still running in this session. " +
		"Use run_command_output to follow it, or open another session."
	terminalBusyText = "The command did not run: the user started something in this terminal that has not ended. " +
		"Wait for it, or open another session."
	commandNotStartedText = "The command did not run: the shell did not take it. " +
		"Something else may be reading the terminal. Ask the user to look at the tab, or open another session."
	commandOutcomeUnknownText = "The command was sent to the shell and its outcome is unknown: the session ended, " +
		"or was taken away, before the shell reported it. It may have taken effect. Check before you repeat it."
	commandTakenAwayText = "The command was given to the shell, and then you lost this session: the user stopped sharing it, " +
		"closed it or disabled its host. The command may still be running or have taken effect, and you cannot follow it " +
		"anymore. Do not repeat it elsewhere. Ask the user."
	invalidCommandFormat = "The command did not run: expected text of 1 to %d bytes without NUL characters."
	noCommandYetText     = "You ran no command in this session yet."
	invalidBeforeFormat  = "Invalid before_line %d: expected a line number from 1, or none for the last lines."
)

// AgentCommandRunner runs commands in the sessions of an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentCommandRunner = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentCommandRunner interface {
	RunCommand(ctx context.Context, owner session.OwnerID, id session.ID, command string) (session.CommandReport, error)
}

// RunCommandInput says what to run and where. A gate can compare two of them
// with ==.
//
//	mcp.RunCommandInput{SessionID: opened.SessionID, Command: "uptime"}
type RunCommandInput struct {
	SessionID session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	Command   string     `json:"command" jsonschema:"the command line, exactly as the user will see and approve it"`
}

func (RunCommandInput) toolInput() {}

// RunCommandOutput is the answer of run_command and run_command_output.
//
//	mcp.RunCommandOutput{Status: mcp.StatusDenied}
type RunCommandOutput struct {
	Status CommandStatus `json:"status" jsonschema:"completed, running, running_or_waiting_for_input, denied, approval_timed_out, user_in_control, handed_back, rules_changed, rules_unreadable or sudo_password_misdirected; run_command_output also has no_command and outcome_unknown, and send_input screen_changed, answering_sudo and first_key_typed"`
	// ExitCode is nil unless the command completed.
	ExitCode  *int   `json:"exit_code,omitempty" jsonschema:"only for a completed command"`
	Output    string `json:"output" jsonschema:"what the command printed, without escape sequences"`
	Truncated bool   `json:"truncated" jsonschema:"whether there are lines before those in output"`
	FirstLine int    `json:"first_line,omitempty" jsonschema:"the number of the first line in output, counted from 1"`
	Screen    string `json:"screen,omitempty" jsonschema:"what the terminal showed since the user took control of it, once they handed it back"`
	// isTakenOver is for the gates: the command ran when the user took over.
	isTakenOver bool
	Notice      string `json:"notice,omitempty" jsonschema:"what to know or do about this result"`
	// AgentsMD is only set by the rules gate.
	AgentsMD *AgentsMD `json:"agents_md,omitempty" jsonschema:"only for rules_changed: the rules of the user for this host, which you follow"`
}

func (RunCommandOutput) toolOutput() {}

// NewRunCommandTool returns the tool that runs a command in a session of the
// agent. It only runs a call that a gate allowed, see ToolCall.Decide.
//
//	tools := []mcp.Tool{mcp.NewRunCommandTool(agentSessions)}
func NewRunCommandTool(sessions AgentCommandRunner) Tool {
	text := toolText{
		name: RunCommandName,
		description: "Runs one command in the shell of one of your sessions, where the user watches it, and returns its " +
			"output and exit code. The shell keeps its directory and variables between commands, and aliases do not apply. The user may have to " +
			"approve the command first, so the call can take minutes. Output is limited to the last lines. A command that " +
			"takes longer than a minute returns the status running, and one that falls silent before it ends returns " +
			"running_or_waiting_for_input. Both keep running in the terminal: follow them with run_command_output, which tells " +
			"the exit code. So does a program that draws on the whole screen, such as htop or vim: see it with read_screen. " +
			"Avoid commands that wait for input, such as editors: every answer through send_input needs the user. " +
			"The user can take control of the terminal at any time. While they have it, every command needs their approval, which lets you back in.",
		needsDecision: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input RunCommandInput) (RunCommandOutput, error) {
		report, err := sessions.RunCommand(ctx, session.OwnerID(client), input.SessionID, input.Command)
		if err != nil {
			slog.Warn("agent_command_failed", "client_id", client, "session_id", input.SessionID, "error", err.Error())
			return RunCommandOutput{}, commandFailure(err)
		}
		return withControl(commandOutput(report), report, screenBeforeNotice), nil
	})
}

func commandOutput(report session.CommandReport) RunCommandOutput {
	output := RunCommandOutput{
		Status: StatusRunning, Output: report.Output.Text, FirstLine: report.Output.FirstLine,
		Truncated: report.Output.FirstLine > 1, Notice: truncationNotice(report.Output, RunCommandOutputName),
	}
	switch report.State {
	case session.CommandCompleted:
		output.Status, output.ExitCode = StatusCompleted, &report.ExitCode
	case session.CommandMaybeWaiting:
		output.Status, output.Notice = StatusMaybeWaiting, joinNotices(maybeWaitingNotice, output.Notice)
	default:
		output.Notice = joinNotices(runningNotice, output.Notice)
	}
	if report.IsFullScreen {
		return withoutDrawing(output)
	}
	return output
}

// withoutDrawing leaves out what a full-screen program printed: without the places it moved the
// cursor to, that reads as nothing.
func withoutDrawing(output RunCommandOutput) RunCommandOutput {
	output.Output, output.Truncated, output.FirstLine, output.Notice = "", false, 0, fullScreenNotice
	return output
}

// truncationNotice names the tool that reads the earlier lines.
func truncationNotice(page session.OutputPage, reader ToolName) string {
	switch {
	case page.FirstLine <= 1:
		return ""
	case page.FirstLine > page.OldestLine:
		return fmt.Sprintf("Only lines %d to %d of %d are shown. Use %s with before_line=%d to read earlier ones.",
			page.FirstLine, page.LastLine, page.TotalLines, reader, page.FirstLine)
	default:
		return fmt.Sprintf("Lines %d to %d of %d are shown. Earlier ones were too many to keep and are lost.",
			page.FirstLine, page.LastLine, page.TotalLines)
	}
}

func joinNotices(first, second string) string {
	if second == "" {
		return first
	}
	return first + " " + second
}

// commandFailure chooses the text for the agent, for the tools and the gate
// about commands.
func commandFailure(err error) error {
	switch {
	case errors.Is(err, session.ErrInvalidCommand):
		return &AgentError{Message: fmt.Sprintf(invalidCommandFormat, session.MaxCommandBytes)}
	case errors.Is(err, session.ErrNoShellIntegration):
		return &AgentError{Message: noShellIntegrationText}
	case errors.Is(err, session.ErrCommandRunning):
		return &AgentError{Message: commandRunningText}
	case errors.Is(err, session.ErrTerminalBusy):
		return &AgentError{Message: terminalBusyText}
	case errors.Is(err, session.ErrCommandNotStarted):
		return &AgentError{Message: commandNotStartedText}
	case errors.Is(err, session.ErrCommandOutcomeUnknown) && errors.Is(err, session.ErrUnknownSession):
		return &AgentError{Message: commandTakenAwayText}
	case errors.Is(err, session.ErrCommandOutcomeUnknown):
		return &AgentError{Message: commandOutcomeUnknownText}
	case errors.Is(err, session.ErrNoCommandYet):
		return &AgentError{Message: noCommandYetText}
	default:
		return controlFailure(err)
	}
}
