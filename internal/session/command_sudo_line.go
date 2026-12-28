package session

import (
	"bytes"
	"cmp"
	"strconv"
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
	// movingControls are those of stayingControls that move it along the line.
	movingControls = "CDG`"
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

	// drawn is the end of the text of the line, in the order it was drawn: more than one
	// character, however often that is drawn again. isMoved is whether the cursor went
	// elsewhere in the line than behind it.
	drawn   []byte
	isMoved bool
	// Once the line was left, rows is how many further down the cursor is. isAdrift
	// means that nothing tells, and isScreenOver that the terminal went back to the
	// screen from before a program.
	rows                   int
	isAdrift, isScreenOver bool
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
		return l.leave(1)
	case char == escapeByte && l.state == inString:
		l.state = afterStringEscape
	case char == escapeByte:
		l.state = afterEscape
	case char == bellByte || char == 0x18 || char == 0x1a:
		l.state = inText
	case char == '\r':
		l.column, l.isMoved = 0, true
	case char == '\b':
		l.column, l.isMoved = max(0, l.column-1), true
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

// leave notes that the cursor left the line for one that is so many rows further down.
func (l *secretLine) leave(rows int) bool {
	l.rows = rows
	return true
}

// leaveAdrift is leave for wherever else the cursor can go.
func (l *secretLine) leaveAdrift() bool {
	l.isAdrift = true
	return true
}

// draws holds for the controls that two bytes of UTF-8 stand for, such as "next
// line".
func (l *secretLine) draws(char byte) bool {
	isControl := l.previous == 0xc2 && char < 0xa0
	l.previous = char
	l.drawn = append(l.drawn[max(0, len(l.drawn)-utf8.UTFMax):], char)
	if utf8.RuneStart(char) {
		l.column++
	}
	return isControl && l.leaveBy(char-'@')
}

// leaveBy takes the character after ESC, which these controls have too.
func (l *secretLine) leaveBy(char byte) bool {
	switch char {
	case 'D', 'E':
		return l.leave(1)
	case 'M':
		return l.leave(-1)
	default:
		return l.leaveAdrift()
	}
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
		return strings.IndexByte(leavingEscapes, char) >= 0 && l.leaveBy(char)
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
	if l.switchesScreen(char) {
		l.isScreenOver = char == 'l'
		return l.leaveAdrift()
	}
	l.isMoved = l.isMoved || strings.IndexByte(movingControls, char) >= 0
	return strings.IndexByte(stayingControls, char) < 0 && l.leaveByControl(char)
}

func (l *secretLine) switchesScreen(char byte) bool {
	isSwitch := char == 'h' || char == 'l'
	return isSwitch && (bytes.HasPrefix(l.parameters, []byte("?47")) || bytes.Contains(l.parameters, []byte("104")))
}

func (l *secretLine) leaveByControl(char byte) bool {
	count, _ := strconv.Atoi(string(l.parameters)) // 0 without one, which stands for 1
	switch char {
	case 'A', 'F':
		return l.leave(-cmp.Or(count, 1))
	case 'B', 'E', 'e':
		return l.leave(cmp.Or(count, 1))
	default:
		return l.leaveAdrift()
	}
}
