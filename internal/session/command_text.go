package session

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxCommandBytes is the longest command an agent can run. Nobody reads more
// than that before approving it, and files have better ways to a server.
const MaxCommandBytes = 8 * 1024

// ErrInvalidCommand means that the command cannot be run as it is.
//
//	if errors.Is(err, session.ErrInvalidCommand) { explainLimits() }
var ErrInvalidCommand = errors.New("invalid command")

// validateCommand does not quote the command: it may be long, and a log is no
// place for it.
func validateCommand(command string) error {
	switch {
	case len(command) > MaxCommandBytes:
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrInvalidCommand, len(command), MaxCommandBytes)
	case strings.TrimSpace(command) == "":
		return fmt.Errorf("%w: empty: expected a command", ErrInvalidCommand)
	case strings.ContainsRune(command, 0) || !utf8.ValidString(command):
		return fmt.Errorf("%w: NUL or invalid UTF-8: expected text", ErrInvalidCommand)
	default:
		return nil
	}
}

// CommandPart is a stretch of a command as a person sees it. Escaped ones stand
// for characters that would not be seen, or would change how the rest looks.
// They must look different from the text around them, which can hold the same
// letters.
//
//	session.CommandPart{Text: `\u202e`, Escaped: true}
type CommandPart struct {
	Text    string `json:"text"`
	Escaped bool   `json:"escaped"`
}

// VisibleCommand returns the command in parts that are safe to show and hide
// nothing: controls, escape sequences, bidirectional marks, invisible letters
// and spaces other than the common one are escaped. A line end is escaped and
// then also breaks the line.
//
//	for _, part := range session.VisibleCommand(command) { draw(part) }
func VisibleCommand(command string) []CommandPart {
	return visibleParts(command, isVisible)
}

// VisibleQuery is VisibleCommand for SQL, where a line end and a tab are only space: they
// stay as they are.
//
//	for _, part := range session.VisibleQuery(query) { draw(part) }
func VisibleQuery(query string) []CommandPart {
	return visibleParts(query, func(char rune) bool { return char == '\n' || char == '\t' || isVisible(char) })
}

func visibleParts(text string, isPlain func(char rune) bool) []CommandPart {
	parts := commandParts{}
	for index := 0; index < len(text); {
		char, size := utf8.DecodeRuneInString(text[index:])
		raw := text[index : index+size]
		index += size
		if isPlain(char) && (size > 1 || char != utf8.RuneError) {
			parts.add(raw, false)
			continue
		}
		parts.add(escapedRune(char, raw), true)
		if char == '\n' {
			parts.add("\n", false)
		}
	}
	return parts
}

type commandParts []CommandPart

func (p *commandParts) add(text string, escaped bool) {
	if last := len(*p) - 1; last >= 0 && (*p)[last].Escaped == escaped {
		(*p)[last].Text += text
		return
	}
	*p = append(*p, CommandPart{Text: text, Escaped: escaped})
}

// brailleBlank is a symbol to Unicode and looks like a space.
const brailleBlank = '\u2800'

func isVisible(char rune) bool {
	return unicode.IsPrint(char) && char != brailleBlank &&
		!unicode.In(char, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

func escapedRune(char rune, raw string) string {
	switch {
	case char == '\n':
		return `\n`
	case char == '\r':
		return `\r`
	case char == '\t':
		return `\t`
	case len(raw) == 1:
		return fmt.Sprintf(`\x%02x`, raw[0])
	case char > 0xffff:
		return fmt.Sprintf(`\U%08x`, char)
	default:
		return fmt.Sprintf(`\u%04x`, char)
	}
}

// drawCommand returns the bytes that show a command at the prompt it runs from,
// with the escaped parts in reverse video.
func drawCommand(command string) string {
	drawn := strings.Builder{}
	for _, part := range VisibleCommand(command) {
		if part.Escaped {
			drawn.WriteString("\x1b[7m" + part.Text + "\x1b[27m")
			continue
		}
		drawn.WriteString(strings.ReplaceAll(part.Text, "\n", "\r\n> "))
	}
	return drawn.String() + "\r\n"
}
