package session

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// maxSecretColumns is how much of a line can hide. A password is never that long
// and terminals are not wider, while a program that prints the prompt of sudo by
// itself must not get more than its line past the agent (issue #22, f87).
const maxSecretColumns = maxBlankColumns

const (
	// stayingControls end the control sequences that leave the cursor on its line,
	// among them the switches of a mode.
	stayingControls = "@CDGJKPX`cghlmnqs"
	// leavingEscapes follow ESC in the sequences that move it off its line.
	leavingEscapes = "DEM8c"
)

// secretLine follows the cursor of the terminal through output that is hidden, to
// tell when it left the line that the output started on. The zero value is at the
// start of the hidden part.
type secretLine struct {
	state escapeState
	// parameters are those of the control sequence in progress.
	parameters []byte
	column     int
	previous   byte
}

// skip returns the output after the hidden line, or false while that goes on.
func (l *secretLine) skip(raw []byte) (rest []byte, isOver bool) {
	for index, char := range raw {
		if l.isLeftBy(char) {
			return raw[index+1:], true
		}
		if l.column > maxSecretColumns {
			return raw[index:], true
		}
	}
	return nil, false
}

// isLeftBy reads sequences as escapeFilter does: a line end ends them all.
func (l *secretLine) isLeftBy(char byte) bool {
	switch {
	case char == '\n' || char == '\v' || char == '\f':
		return true
	case char == escapeByte && l.state == inString:
		l.state = afterStringEscape
	case char == escapeByte:
		l.state = afterEscape
	case char == bellByte || char == 0x18 || char == 0x1a:
		l.state = inText
	case char == '\r':
		l.column = 0
	case char == '\b':
		l.column = max(0, l.column-1)
	case char >= ' ' && char != 0x7f:
		return l.isLeftByVisible(char)
	}
	return false
}

func (l *secretLine) isLeftByVisible(char byte) bool {
	switch l.state {
	case inText:
		return l.draws(char)
	case afterStringEscape:
		l.state = inText
		return char != '\\' && l.isLeftByEscape(char)
	case afterEscape:
		return l.isLeftByEscape(char)
	case inControl:
		return l.isLeftByControl(char)
	default:
		return false
	}
}

// draws holds for the controls that two bytes of UTF-8 stand for, such as "next
// line".
func (l *secretLine) draws(char byte) bool {
	isControl := l.previous == 0xc2 && char < 0xa0
	l.previous = char
	if utf8.RuneStart(char) {
		l.column++
	}
	return isControl
}

func (l *secretLine) isLeftByEscape(char byte) bool {
	switch {
	case char == '[':
		l.state, l.parameters = inControl, l.parameters[:0]
	case strings.IndexByte("]PX^_", char) >= 0:
		l.state = inString
	case char <= '/': // an intermediate byte: another follows
		l.state = afterEscape
	default:
		l.state = inText
		return strings.IndexByte(leavingEscapes, char) >= 0
	}
	return false
}

func (l *secretLine) isLeftByControl(char byte) bool {
	if char < '@' {
		if len(l.parameters) < maxParameters {
			l.parameters = append(l.parameters, char)
		}
		return false
	}
	l.state = inText
	isSwitch := char == 'h' || char == 'l'
	isOtherScreen := isSwitch && (bytes.HasPrefix(l.parameters, []byte("?47")) || bytes.Contains(l.parameters, []byte("104")))
	return isOtherScreen || strings.IndexByte(stayingControls, char) < 0
}
