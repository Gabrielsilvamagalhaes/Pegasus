package session

import (
	"cmp"
	"context"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	// echoLimit is far more than the answer takes.
	echoLimit = 5 * time.Second
	// echoQuestion asks, beside the shell, how the terminal of the session is set. It
	// is a constant: nothing of the host or of the agent gets into it.
	echoQuestion = findTerminalQuestion + `echo "` + settingsMark + `"; command -p stty -a < "/dev/$tty"`
)

// secretQuestion matches a line that asks for a secret: one of the words, and a colon
// at the end. It is a guess, and only refuses. What it misses is for the user, who
// reads the line before they approve anything.
var secretQuestion = regexp.MustCompile(`(?i)(?:passw(?:or)?d|passphrase|passcode|passwort|kennwort|senha|contrase|mot de passe|` +
	`\bpin\b|token|secret|credential|\botp\b|one[- ]time|verification code|security code|2fa|(?:api|access|private)[ _-]?key|\[sudo)` +
	`.*[:：]\s*$`)

// asksForSecret judges the last line with text on it. The cursor can be below it.
func (s inputScreen) asksForSecret() bool {
	lines := strings.Split(s.lines, "\n")
	for _, line := range slices.Backward(lines) {
		if strings.TrimSpace(line) != "" {
			return s.isSudo || secretQuestion.MatchString(line)
		}
	}
	return s.isSudo
}

// terminalEcho is how the terminal of the server treats what is typed.
type terminalEcho struct {
	// isKnown is false when the server could not tell.
	isKnown bool
	isOn    bool
	// hasLines is set while the terminal gathers whole lines for the program. A
	// program that takes every key by itself, such as a menu, turns it off.
	hasLines bool
}

// refuses tells why an input must not be typed. With the echo off nobody sees what is
// typed, as for a password. Only a menu gets keys then, which can spell no secret. A
// server that cannot tell gets nothing.
func (e terminalEcho) refuses(input AgentInput) error {
	isMenu := e.isKnown && !e.hasLines && input.Text == ""
	switch {
	case !e.isKnown:
		return ErrEchoUnknown
	case !e.isOn && !isMenu:
		return ErrSecretAsked
	default:
		return nil
	}
}

// secretRefusal returns why the input is for the user to type, if it is.
func (t *commandTerminal) secretRefusal(ctx context.Context, seen inputScreen, input AgentInput) error {
	if seen.asksForSecret() {
		return ErrSecretAsked
	}
	echo := t.askEcho(ctx)
	return cmp.Or(ctx.Err(), echo.refuses(input))
}

// askEcho goes through a second channel, as SSH tells the client nothing about the
// echo. The account the agent works in answers, so changed startup files can forge it
// (docs/adr/0001).
func (t *commandTerminal) askEcho(ctx context.Context) terminalEcho {
	ctx, cancel := context.WithTimeout(ctx, echoLimit)
	defer cancel()
	answer, err := t.server.Exec(ctx, echoQuestion)
	if err != nil {
		slog.Warn("terminal_echo_unknown", "session_id", t.session, "error", err.Error())
		return terminalEcho{}
	}
	return echoInAnswer(answer)
}

func echoInAnswer(answer string) terminalEcho {
	_, settings, isAnswered := strings.Cut(answer, settingsMark)
	words := settingWords(settings)
	isOn, isOff := slices.Contains(words, "echo"), slices.Contains(words, "-echo")
	return terminalEcho{isKnown: isAnswered && isOn != isOff, isOn: isOn, hasLines: !slices.Contains(words, "-icanon")}
}
