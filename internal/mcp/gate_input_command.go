package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What the agent reads when its input could be a command that the sudo gate would ask
// about.
const (
	inputCommandText = notTyped + " and the user was not asked: as a command, this can run something as another user, such as " +
		"with sudo, and a shell may read it. Once your command has ended, use run_command, where the user is asked about " +
		"sudo. If the program is no shell and needs exactly this answer, ask the user to type it in the tab."
	unseenLineText = notTyped + " and the user was not asked: keys such as up, tab or backspace change the line, so nobody could " +
		"read what enter would run. Send them without enter, look at the line with read_screen, and then send enter alone."
)

// commandRefusal judges the input as a shell would read it, whatever program it is for:
// nothing tells which one reads it (issue #21). The approval of an input says nothing
// about sudo, and after "sudo true; sh" sudo asks for no password.
func (a inputAttempt) commandRefusal(ctx context.Context, view session.InputView) error {
	if isRootLogin(ctx, a.gate.sessions, a.gate.logins, a.call.Client, a.input.SessionID) {
		return nil
	}
	if view.IsEditing && a.input.typed().EntersEdited(view.Line) {
		return &AgentError{Message: unseenLineText}
	}
	if canEscalate(view, a.input.Text) {
		return &AgentError{Message: inputCommandText}
	}
	return nil
}

// rootWarning returns why the user has to know that the input can run as root, or nothing.
// What the agent typed is no sign of that once sudo asks for no password: a script does as
// well (issue #21).
func (a inputAttempt) rootWarning(ctx context.Context, view session.InputView) approval.Reason {
	switch {
	case view.IsSudoUnlocked:
		return approval.InputSudoUnlocked
	case isRootLogin(ctx, a.gate.sessions, a.gate.logins, a.call.Client, a.input.SessionID):
		return ""
	case a.input.typed().HandsOverEdited(view.Line):
		return approval.InputLineEdited
	case mayHideCommand(view, a.input.Text):
		return approval.InputHiddenCommand
	default:
		return ""
	}
}

// mayHideCommand is about a text that a shell could make sudo of without a name in it. The
// screen is left out: a prompt such as "$ " looks like that too.
func mayHideCommand(view session.InputView, text string) bool {
	return policy.MayHideCommand(view.Line.Text+text) || view.Line.IsEdited && policy.MayHideCommand(text)
}

// canEscalate also puts the text behind what the agent typed before. Once there is
// something of that on the line, it reads the line on the screen too, with the prompt in
// front: that has what Tab or the history made of it. Keys can also have emptied the line,
// so that only the text is left.
func canEscalate(view session.InputView, text string) bool {
	if policy.InvokesOtherUser(view.Line.Text + text) {
		return true
	}
	if view.Line.IsEdited && policy.InvokesOtherUser(text) {
		return true
	}
	return view.Line != session.AgentLine{} && policy.InvokesOtherUser(view.LastLine()+text)
}
