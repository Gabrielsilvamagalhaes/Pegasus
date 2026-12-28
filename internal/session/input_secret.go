package session

import (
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
	echoQuestion = findTerminalQuestion + `echo "` + settingsMark + `"; command -p stty -a < "/dev/$tty"; ` +
		`echo "` + processesMark + `"; command -p ps -ww -t "$tty" -o pid= -o pgid= -o tpgid= -o uid= -o comm= -o args=; ` +
		`echo "` + terminalsMark + `"; command -p ps -A -o pid= -o ppid= -o tty=`
	terminalsMark = "pegasus-terminals:"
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
			return secretQuestion.MatchString(line)
		}
	}
	return false
}

// terminalEcho is how the terminal of the server treats what is typed.
type terminalEcho struct {
	// isKnown is false when the server could not tell.
	isKnown bool
	isOn    bool
	// hasLines is set while the terminal gathers whole lines for the program. A
	// program that takes every key by itself, such as a menu, turns it off.
	hasLines bool
	// isRelayed is set while sudo runs its command in a terminal of its own, see
	// relaysTerminal. The rest is about the outer one then, and tells nothing.
	isRelayed bool
}

// echoVerdict is whether the text of an input may be typed as it is.
type echoVerdict int

const (
	// echoRefused is for a program that hides what is typed.
	echoRefused echoVerdict = iota
	echoShown
	// echoToProve is for a terminal that nobody but root can look at. The first letter
	// has to appear before the rest is typed, see typeProven.
	echoToProve
)

// judge tells about an input for the program on the screen seen. With the echo off
// nobody sees what is typed, as for a password. A program that takes every key by itself
// also turns it off, and shows what it likes: a menu gets keys, which can spell no
// secret, and the line editor of a shell shows every letter. A server that cannot tell
// gets nothing.
func (e terminalEcho) judge(input AgentInput, isEditing bool) (echoVerdict, error) {
	switch {
	case !e.isKnown:
		return echoRefused, ErrEchoUnknown
	case e.isOn, !e.hasLines && (input.Text == "" || isEditing):
		return echoShown, nil
	case !e.hasLines && e.isRelayed:
		return echoToProve, nil
	default:
		return echoRefused, ErrSecretAsked
	}
}

// judgeSecret returns why the input is for the user to type, if it is.
func (t *commandTerminal) judgeSecret(ctx context.Context, seen inputScreen, input AgentInput) (echoVerdict, error) {
	if seen.asksForSecret() {
		return echoRefused, ErrSecretAsked
	}
	echo := t.askEcho(ctx)
	if ctx.Err() != nil {
		return echoRefused, ctx.Err()
	}
	return echo.judge(input, seen.isEditing)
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
	_, rest, isAnswered := strings.Cut(answer, settingsMark)
	settings, processes, _ := strings.Cut(rest, processesMark)
	words := settingWords(settings)
	isOn, isOff := slices.Contains(words, "echo"), slices.Contains(words, "-echo")
	return terminalEcho{
		isKnown: isAnswered && isOn != isOff, isOn: isOn, hasLines: !slices.Contains(words, "-icanon"),
		isRelayed: relaysTerminal(processes),
	}
}

// relaysTerminal holds while a sudo leads the terminal that did authenticate and has its
// command in another terminal, as sudo does since version 1.9.14 (use_pty). It turns the
// echo of the outer one off for as long as that runs, and only root can open the inner
// one, so nothing here tells how that is set.
func relaysTerminal(answer string) bool {
	processes, terminals, isAnswered := strings.Cut(answer, terminalsMark)
	if !isAnswered {
		return false
	}
	for process := range strings.Lines(processes) {
		if leader := strings.Fields(process); isLeadingSudo(leader) {
			return hasChildElsewhere(terminals, leader[0])
		}
	}
	return false
}

func hasChildElsewhere(terminals, parent string) bool {
	own, ofChildren := "", []string{}
	for process := range strings.Lines(terminals) {
		const atID, atParent, atTerminal = 0, 1, 2
		fields := strings.Fields(process)
		switch {
		case len(fields) <= atTerminal:
		case fields[atID] == parent:
			own = fields[atTerminal]
		case fields[atParent] == parent:
			ofChildren = append(ofChildren, fields[atTerminal])
		}
	}
	return own != "" && slices.ContainsFunc(ofChildren, func(terminal string) bool { return terminal != own && terminal != "?" })
}
