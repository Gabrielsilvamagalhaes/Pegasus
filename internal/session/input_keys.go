package session

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of one input of an agent. It answers a question, and the user reads all of
// it first. Longer text has other ways to a server.
const (
	MaxInputTextBytes = 1000
	MaxInputKeys      = 16
)

// InputKeyNames are the only keys an agent can press, as it writes them in
// AgentInput.Keys. Ctrl+Z and Ctrl+\ are not among them: the first would leave the
// command stopped behind the prompt, and nothing would follow it anymore.
//
//	text := fmt.Sprintf("expected names out of: %s", session.InputKeyNames)
const InputKeyNames = "enter, tab, escape, backspace, delete, up, down, left, right, home, end, page_up, page_down, " +
	"f1, f2, f3, f4, f5, f6, f7, f8, f9, f10, ctrl+c, ctrl+d"

const (
	enterName     = "enter"
	interruptName = "ctrl+c"
	escapeName    = "escape"
)

// ErrInvalidInput means that the input cannot be typed as it is.
//
//	if errors.Is(err, session.ErrInvalidInput) { explainLimits() }
var ErrInvalidInput = errors.New("invalid input")

// inputKeyBytes are what a terminal sends for the keys that are always the same.
var inputKeyBytes = map[string]string{
	enterName: "\r", "tab": "\t", escapeName: "\x1b", "backspace": "\x7f", interruptName: interruptKey, "ctrl+d": "\x04",
	"delete": "\x1b[3~", "page_up": "\x1b[5~", "page_down": "\x1b[6~",
	"f1": "\x1bOP", "f2": "\x1bOQ", "f3": "\x1bOR", "f4": "\x1bOS", "f5": "\x1b[15~",
	"f6": "\x1b[17~", "f7": "\x1b[18~", "f8": "\x1b[19~", "f9": "\x1b[20~", "f10": "\x1b[21~",
}

// cursorLetters end the sequence of an arrow, of Home and of End, whose start the program
// chooses.
var cursorLetters = map[string]string{"up": "A", "down": "B", "right": "C", "left": "D", "home": "H", "end": "F"}

// AgentInput is what an agent wants typed into its running command: Text, and then
// Keys, which are names out of InputKeyNames with spaces in between.
//
//	session.AgentInput{Text: "y", Keys: "enter"}
type AgentInput struct {
	Text string
	Keys string
}

// IsInterrupt holds for Ctrl+C and nothing else, which needs no approval.
//
//	session.AgentInput{Keys: "ctrl+c"}.IsInterrupt() // true
func (i AgentInput) IsInterrupt() bool {
	names := i.KeyNames()
	return i.Text == "" && len(names) == 1 && names[0] == interruptName
}

// KeyNames returns the keys one by one, as they are compared with InputKeyNames.
//
//	session.AgentInput{Keys: "Down  Enter"}.KeyNames() // "down", "enter"
func (i AgentInput) KeyNames() []string { return strings.Fields(strings.ToLower(i.Keys)) }

// HasKnownKeys tells whether all of Keys can be pressed, so that none of it is text.
//
//	session.AgentInput{Keys: "hunter2"}.HasKnownKeys() // false
func (i AgentInput) HasKnownKeys() bool { return validateKeys(i.KeyNames()) == nil }

// isOneCharacter holds for a letter or a digit alone, which is a key to a full-screen program,
// such as the q that ends htop.
func (i AgentInput) isOneCharacter() bool { return i.Keys == "" && oneCharacter.MatchString(i.Text) }

var oneCharacter = regexp.MustCompile(`^[a-zA-Z0-9]$`)

// validate does not quote the text, which belongs in no log. Control characters
// have to come as keys: the user reads their names, and no text can spell an escape
// sequence.
func (i AgentInput) validate() error {
	switch {
	case i.Text == "" && len(i.KeyNames()) == 0:
		return fmt.Errorf("%w: empty: expected text or keys", ErrInvalidInput)
	case len(i.Text) > MaxInputTextBytes:
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrInvalidInput, len(i.Text), MaxInputTextBytes)
	case !utf8.ValidString(i.Text) || strings.ContainsFunc(i.Text, unicode.IsControl):
		return fmt.Errorf("%w: control characters or invalid UTF-8: expected text of one line", ErrInvalidInput)
	default:
		return validateKeys(i.KeyNames())
	}
}

// validateKeys does not quote a name it does not know either. It wants Escape last: with
// another key behind it a program reads both as one, such as Alt+Enter, which has no name
// the user could approve.
func validateKeys(names []string) error {
	if len(names) > MaxInputKeys {
		return fmt.Errorf("%w: %d keys: expected at most %d", ErrInvalidInput, len(names), MaxInputKeys)
	}
	for index, name := range names {
		if inputKeyBytes[name] == "" && cursorLetters[name] == "" {
			return fmt.Errorf("%w: unknown name of key %d: expected one of %s", ErrInvalidInput, index+1, InputKeyNames)
		}
		if name == escapeName && index < len(names)-1 {
			return fmt.Errorf("%w: %s before another key: expected it last", ErrInvalidInput, escapeName)
		}
	}
	return nil
}

// typed returns the bytes a terminal sends for a valid input. hasCursorKeys is
// whether the program switched the arrows, Home and End to their other form.
func (i AgentInput) typed(hasCursorKeys bool) string {
	cursorStart := "\x1b["
	if hasCursorKeys {
		cursorStart = "\x1bO"
	}
	keys := strings.Builder{}
	keys.WriteString(i.Text)
	for _, name := range i.KeyNames() {
		if letter, isCursorKey := cursorLetters[name]; isCursorKey {
			keys.WriteString(cursorStart + letter)
			continue
		}
		keys.WriteString(inputKeyBytes[name])
	}
	return keys.String()
}
