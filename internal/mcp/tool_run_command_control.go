package mcp

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// The ways run_command_output answers after the user handed the terminal back,
// when there is a screen to read and no command to tell about.
const (
	StatusNoCommand      CommandStatus = "no_command"
	StatusOutcomeUnknown CommandStatus = "outcome_unknown"
)

// StatusPasswordMisdirected is all there is to know about a command whose sudo ended
// before it read the password that Pegasus typed.
const StatusPasswordMisdirected CommandStatus = "sudo_password_misdirected"

// What the agent reads about a terminal that changed hands.
const (
	takenOverNotice = "The user is in control of this terminal. If a command of yours was running, they took over during " +
		"it: output ends there, and it may still be running. Do not run it again. Ask the user, and wait until they hand " +
		"the terminal back. Then use run_command_output to learn how it ended and what the terminal showed meanwhile."
	misdirectedNotice = "The sudo of this command ended before it read the password that Pegasus typed for it, so the shell got the " +
		"password. The user has the terminal, and nothing that this command printed is given out, now or later. Do not run it " +
		"again and do not look for the password. Tell the user, and wait until they hand the terminal back."
	screenNotice = "The user took control of this terminal and handed it back. screen holds what it showed since they took " +
		"it, with what they typed. If your command was still running then, output lacks that part. Once you run another " +
		"command, this screen is gone."
	screenBeforeNotice = "The user had control of this terminal before the command ran. screen holds what it showed then, " +
		"which you had not read. The directory, the variables and the files may have changed: check that this result still " +
		"means what you expected."
	screenCutFormat = "Only the last %d of %d lines of screen are shown."
)

// withControl completes the answer about a command with what the user did, which
// notice explains.
func withControl(output RunCommandOutput, report session.CommandReport, notice string) RunCommandOutput {
	switch report.State {
	case session.CommandTakenOver:
		output.Status, output.Notice = StatusUserInControl, joinNotices(takenOverNotice, truncationNotice(report.Output, RunCommandOutputName))
		output.isTakenOver = true
	case session.CommandWithheld:
		output = RunCommandOutput{Status: StatusPasswordMisdirected, Notice: misdirectedNotice, isTakenOver: true}
	case session.CommandNone:
		output.Status, output.Notice = StatusNoCommand, ""
	case session.CommandLost:
		output.Status, output.Notice = StatusOutcomeUnknown, commandOutcomeUnknownText
	}
	if report.Screen.TotalLines == 0 {
		return output
	}
	return withScreen(output, report.Screen, notice)
}

func withScreen(output RunCommandOutput, screen session.OutputPage, notice string) RunCommandOutput {
	output.Screen, output.Notice = screen.Text, joinNotices(notice, output.Notice)
	if shown := screen.LastLine - screen.FirstLine + 1; screen.TotalLines > 0 && shown < screen.TotalLines {
		output.Notice = joinNotices(output.Notice, fmt.Sprintf(screenCutFormat, shown, screen.TotalLines))
	}
	return output
}
