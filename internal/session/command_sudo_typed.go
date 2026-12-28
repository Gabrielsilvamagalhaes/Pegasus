package session

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// feedbackSigns are what programs show in place of the letters of a password.
const feedbackSigns = "*\u2022\u25cf"

// keySequence matches what a key that is no character sends, and what surrounds a
// paste.
var keySequence = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|O[ -~]|[ -~])?`)

const (
	// endsTyped are the keys that end what the user types: those that end a line, and
	// the ones that suspend a program or end it.
	endsTyped = endsLine + "\x1a\x1c"
	// maxTypedAhead is how many lines the user can type before the terminal answers.
	maxTypedAhead = 1024
)

// typedLine is a line that the user types. Only its first character is kept: it may
// be a password.
type typedLine struct {
	first     rune
	isEntered bool
}

// typedLines keeps from the agent every line of the screen where the terminal shows
// signs for what the user types, whatever asked for it and however it draws them. SSH
// does not tell whether the echo of the terminal is on, so the terminal does: with the
// echo on, the first thing it draws at the cursor is the key itself (issue #22).
//
// Until it does, a line of the screen is held until the cursor leaves it. From the first
// sign on nothing is read, in any line, until the screen is past the one that the user
// entered: a form that is drawn anew for each key tells how many there were. That also
// hides a program which draws a "*" and does not show the keys, such as a pager.
type typedLines struct {
	// lines are those the terminal is not past yet, oldest first.
	lines []typedLine
	// isEchoed is set once the terminal showed the first key of the oldest, and isAdrift
	// once the cursor went to a row that nothing tells. below counts the rows under it.
	isEchoed, isAdrift bool
	below              int

	// cursor follows the line of the screen that is being drawn, and held is the end of
	// what was drawn in it, see overflow. isSecret is set by the first sign.
	cursor   secretLine
	held     []byte
	isSecret bool
	// touched counts the bytes looked at or moved, which is the work done.
	touched int
}

// noteKeys is told what the user typed, before the terminal answers.
func (l *typedLines) noteKeys(keys []byte) {
	for _, key := range string(keySequence.ReplaceAll(keys, nil)) {
		isTyping := len(l.lines) > 0 && !l.lines[len(l.lines)-1].isEntered
		switch {
		case strings.ContainsRune(endsTyped, key) && isTyping:
			l.lines[len(l.lines)-1].isEntered = true
		case unicode.IsPrint(key) && !isTyping && len(l.lines) < maxTypedAhead:
			l.begin(key)
		}
	}
}

func (l *typedLines) begin(first rune) {
	if len(l.lines) == 0 {
		l.cursor, l.below, l.isEchoed, l.isAdrift = secretLine{}, 0, false, false
	}
	l.lines = append(l.lines, typedLine{first: first})
}

// pass is a prompt of the shell that comes after every key. It returns what an agent may
// read of what was held until then.
func (l *typedLines) pass() []byte {
	held := l.held
	l.held, l.lines = nil, nil
	return append(held, l.endSecret()...)
}

// endSecret returns what stands for all that was left out.
func (l *typedLines) endSecret() []byte {
	if !l.isSecret {
		return nil
	}
	l.isSecret = false
	return []byte{'\n'}
}

// readable returns the part of raw that an agent may read by now, in memory of its own.
func (l *typedLines) readable(raw []byte) []byte {
	kept := []byte(nil)
	for index, char := range raw {
		if len(l.lines) == 0 {
			return append(kept, raw[index:]...)
		}
		kept = append(kept, l.draw(char)...)
	}
	return kept
}

func (l *typedLines) draw(char byte) []byte {
	l.held = append(l.held, char)
	isOver := l.cursor.isLeftBy(char) || l.cursor.column > maxSecretColumns
	readable := l.judge()
	if isOver {
		readable = append(readable, l.held...)
		l.held = nil
		readable = append(readable, l.leaveRow()...)
	}
	return readable
}

// judge looks at what was just drawn, and returns what an agent may read without
// waiting for the end of the line. What came before the first sign is the prompt.
func (l *typedLines) judge() (readable []byte) {
	l.touched++
	drawn, size := utf8.DecodeLastRune(l.cursor.drawn)
	switch {
	case l.isSecret:
	case l.isEchoed:
		readable = l.held
	case strings.ContainsRune(feedbackSigns, drawn):
		l.isSecret, readable = true, l.held[:len(l.held)-size]
	case drawn == l.lines[0].first && l.isFirstDrawn(size):
		l.isEchoed, readable = true, l.held
	default:
		return l.overflow()
	}
	l.held = nil
	return readable
}

// overflow returns what waits beyond the width of a terminal: a program can draw one
// line without end (issue #22). A sign that is not all there yet stays.
func (l *typedLines) overflow() []byte {
	if len(l.held) <= maxSecretColumns {
		return nil
	}
	l.touched += len(l.held)
	cut := len(l.held) - utf8.UTFMax
	readable := l.held[:cut]
	l.held = bytes.Clone(l.held[cut:])
	return readable
}

// isFirstDrawn holds for the first character after the key, right where that was typed.
// A line that is drawn again can start like the password.
func (l *typedLines) isFirstDrawn(size int) bool {
	l.touched += len(l.cursor.drawn)
	return utf8.Valid(l.cursor.drawn) && size == len(l.cursor.drawn) && !l.cursor.isMoved
}

func (l *typedLines) leaveRow() []byte {
	left := l.cursor
	l.cursor = secretLine{isMoved: true}
	if left.isScreenOver {
		return l.pass()
	}
	l.below, l.isAdrift = l.below+left.rows, l.isAdrift || left.isAdrift
	isPast := l.isEchoed && left.rows > 0 || !l.isAdrift && l.below > 0
	if !isPast || !l.lines[0].isEntered {
		return nil
	}
	l.lines, l.below, l.isEchoed, l.isAdrift = l.lines[1:], 0, false, false
	return l.endSecret()
}
