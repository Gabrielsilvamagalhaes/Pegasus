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

// secretWords name a secret, in the languages that programs ask for one in. Those of one
// word that is also common in others are whole words. It is a guess, and only refuses:
// "Delete the token?" is for the user too. What it misses is for them all the same, who
// read the line before they approve anything.
var secretWords = regexp.MustCompile(`(?i)` + strings.Join([]string{
	`passw`, `pass[ -]?phrase`, `pass[ -]?(?:code|key)`, `\bpass\b`, `\bpwd\b`, `\bpin(?:s|\d*)\b`, `\bpuk\b`, `\bcvv\b`, `token`, `secret`, `credential`,
	`\bt?otp\b`, `one[- ]?time`, `\b[2m]fa\b`, `authenticator`, `\bcode\b`, `\[sudo`,
	`(?:api|access|private|encryption|decryption|recovery|security|master|unlock|licen[cs]e|signing)[ _-]?key`,
	// Portuguese, Spanish, Italian, French, German and Dutch.
	`senha`, `palavra[- ]passe`, `contrase`, `\bclave\b`, `c[oó]digo`, `codice`, `parola`, `mot de passe`, `mdp`, `passwort`, `kennwort`, `geheim`, `wachtwoord`,
	// The languages of the north and the east of Europe, and Turkish.
	`l[oö]senord`, `passord`, `adgangskode`, `salasana`, `has[lł]o`, `heslo`, `jelsz`, `lozinka`, `geslo`, `parol`, `[sş]ifre`, `парол`, `код`, `κωδικ`,
	// Hebrew, Arabic, Persian, Hindi, Thai, Vietnamese and Indonesian.
	`סיסמ`, `كلمة (?:ال)?(?:مرور|سر)`, `رمز`, `पासवर्ड`, `รหัส`, `m[aậ]t kh[aẩ]u`, `kata sandi`,
	// Chinese, Japanese and Korean.
	`密[码碼]`, `口令`, `验证码`, `驗證碼`, `暗証`, `パス(?:ワード|フレーズ|コード)`, `認証コード`, `비밀번호`, `암호`, `인증`,
}, "|"))

// hasLetter tells a line that asks from one with a sign such as "> " alone.
var hasLetter = regexp.MustCompile(`\pL`)

// asksForSecret judges the last line that says something, and what is below it. The
// cursor can be below it.
func (s inputScreen) asksForSecret(input AgentInput) bool {
	if s.picture != nil {
		return s.asksForSecretAtCursor(input)
	}
	lines := strings.Split(s.lines, "\n")
	for _, line := range slices.Backward(lines) {
		if hasLetter.MatchString(line) {
			return secretWords.MatchString(line)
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
	if seen.asksForSecret(input) {
		return echoRefused, ErrSecretAsked
	}
	echo := t.askEcho(ctx)
	if ctx.Err() != nil {
		return echoRefused, ctx.Err()
	}
	if seen.picture != nil && input.isOneCharacter() {
		input.Text = "" // it is a key to such a program, and spells no secret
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
