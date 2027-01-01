package mcp

import (
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// StatusScreenChanged means that nothing was typed, because the screen changed before
// the user decided, or does not stand still.
const StatusScreenChanged CommandStatus = "screen_changed"

// StatusAnsweringSudo means that nothing was typed, not even Ctrl+C, because sudo asks for
// the password in the terminal.
const StatusAnsweringSudo CommandStatus = "answering_sudo"

// StatusFirstKeyTyped means that the first key of the input was typed and the rest was not.
const StatusFirstKeyTyped CommandStatus = "first_key_typed"

const notTyped = "Nothing was typed"

// What the agent reads when an input was not typed.
const (
	nothingRunningText = notTyped + ": no command of yours is running in this session. send_input only answers a program " +
		"that you started with run_command and that has not ended. To run something, use run_command."
	invalidInputFormat = notTyped + ": expected text of one line and up to %d bytes without control characters, or up to %d " +
		"keys as names with spaces in between, or both. The names are %s. For Enter write enter in keys, not a line end in " +
		"text. escape has to be the last key."
	secretAskedText = notTyped + ": the program asks for a password or another secret, or hides " +
		"what is typed. Only the user can answer that, in the tab. Never send a secret. Tell the user what it asks and wait. " +
		"In a full-screen program you can still send keys without text, or one letter or digit alone, unless it asks for a secret."
	firstKeyNotice = "The rest of the input was not typed. Under sudo Pegasus types the first key alone, to see whether the " +
		"program shows it. It did not, as at a question for a password, or something came in between. A program that takes " +
		"single keys may have acted on what it got, so see what happened with read_screen before you send anything. If it asks " +
		"for a secret, only the user can answer, in the tab. Never send one."
	echoUnknownText = notTyped + ": Pegasus cannot tell whether the program hides what is typed, " +
		"as for a password, because the server does not say. Ask the user to answer in the tab."
	interruptedJustNowText = notTyped + ": you sent ctrl+c a moment ago. See what it did with run_command_output first."
	noInputWithoutText     = notTyped + ": Pegasus does not follow the terminal of this session, because shell integration is " +
		"switched off for the host or its login shell is not bash or zsh."
	unrecordedInputText = notTyped + ": Pegasus cannot write its audit log. Ask the user to check Pegasus."
	inputPendingText    = notTyped + " and the user was not asked: another request is waiting for the user. Wait for that call to return."
	inputAskedAgain     = notTyped + " and the user was not asked: a request in this session was denied, left unanswered or " +
		"withdrawn a moment ago. Wait up to %.0f seconds, and ask the user how to go on."
	inputQuittingText = notTyped + ": Pegasus is closing."
	inputFollowText   = "The input was typed, and what the command did with it is unknown: the session ended, or was taken away. " +
		"Check before you repeat it."
	inputLostText = "The input may have been typed: the connection failed at that moment. Check before you repeat it."

	inputDeniedNotice = "The user denied this input and nothing was typed. Do not try it again or work around it. The command " +
		"still waits. Ask the user how to go on."
	inputExpiredNotice = "The user did not answer in time and nothing was typed. The command still waits. Ask the user before " +
		"trying again."
	inputControlNotice = notTyped + ": the user is in control of this terminal and answers the program themselves. Tell them " +
		"what you need and wait until they hand it back."
	inputHandedBackNotice = notTyped + ": the user had control of this terminal since you made this call, and has handed it back. " +
		"Read what it shows with run_command_output, and decide again."
	answeringSudoNotice = notTyped + ": sudo asks for the password in this terminal, and Pegasus or the user is answering it. " +
		"Until that is over nothing of yours is typed, not even ctrl+c. Wait, and follow the command with run_command_output. " +
		"If nobody answers, ask the user. To give the command up, use close_session."
	screenChangedNotice = notTyped + ": the screen changed before the user could decide, or keeps changing, so the program may " +
		"ask something else by now. Read the screen with read_screen, and decide again what to send."
)

// errInputTyped marks a failure after the keys left.
var errInputTyped = errors.New("the input was typed")

// firstKeyText is for the agent and for the audit: a program may have acted on that key.
func firstKeyText(first *session.FirstKeyError) string {
	text := fmt.Sprintf("Only the first key was typed: %q.", first.Key)
	if first.IsErased {
		text += " Ctrl+U followed, to take it back."
	}
	return text
}

// inputAnswer turns what the session layer and the queue said into what the agent
// reads. The ways an input ends without an error have the status they have for a
// command.
func inputAnswer(output ToolOutput, err error) (ToolOutput, error) {
	first := (*session.FirstKeyError)(nil)
	switch {
	case err == nil:
		return output, nil
	case errors.Is(err, errInputTyped):
		return nil, &AgentError{Message: inputFollowText}
	case errors.As(err, &first):
		return RunCommandOutput{Status: StatusFirstKeyTyped, Notice: firstKeyText(first) + " " + firstKeyNotice}, nil
	case errors.Is(err, session.ErrUserInControl):
		return RunCommandOutput{Status: StatusUserInControl, Notice: inputControlNotice}, nil
	case errors.Is(err, session.ErrHandedBack):
		return RunCommandOutput{Status: StatusHandedBack, Notice: inputHandedBackNotice}, nil
	case errors.Is(err, session.ErrAnsweringSudo):
		return RunCommandOutput{Status: StatusAnsweringSudo, Notice: answeringSudoNotice}, nil
	case errors.Is(err, session.ErrScreenChanged):
		return RunCommandOutput{Status: StatusScreenChanged, Notice: screenChangedNotice}, nil
	default:
		return nil, inputFailure(err)
	}
}

func inputFailure(err error) error {
	switch {
	case errors.Is(err, session.ErrNothingRunning):
		return &AgentError{Message: nothingRunningText}
	case errors.Is(err, session.ErrSecretAsked):
		return &AgentError{Message: secretAskedText}
	case errors.Is(err, session.ErrEchoUnknown):
		return &AgentError{Message: echoUnknownText}
	case errors.Is(err, session.ErrInvalidInput):
		return &AgentError{Message: fmt.Sprintf(invalidInputFormat, session.MaxInputTextBytes, session.MaxInputKeys, session.InputKeyNames)}
	case errors.Is(err, session.ErrInterruptedJustNow):
		return &AgentError{Message: interruptedJustNowText}
	case errors.Is(err, session.ErrNoShellIntegration):
		return &AgentError{Message: noInputWithoutText}
	case errors.Is(err, session.ErrCommandOutcomeUnknown):
		return &AgentError{Message: inputLostText}
	default:
		return inputNotAsked(err)
	}
}

func inputNotAsked(err error) error {
	switch {
	case errors.Is(err, approval.ErrTooManyPending):
		return &AgentError{Message: inputPendingText}
	case errors.Is(err, approval.ErrAskedAgain):
		return &AgentError{Message: fmt.Sprintf(inputAskedAgain, approval.RepeatCooldown.Seconds())}
	case errors.Is(err, approval.ErrClosed):
		return &AgentError{Message: inputQuittingText}
	default:
		return ownedSessionFailure(err)
	}
}
