package session

import (
	"bytes"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// escapeState is where in an escape sequence the stream is.
type escapeState int

const (
	inText escapeState = iota
	// afterEscape follows ESC, and any intermediate bytes after it.
	afterEscape
	// inControl is between "ESC [" and the letter that ends it.
	inControl
	// inString is inside a title, a link or another string sequence.
	inString
	// afterStringEscape follows an ESC that may end the string.
	afterStringEscape
)

const (
	escapeByte = 0x1b
	bellByte   = 0x07
	// maxParameters is more than any sequence that is not simply skipped has.
	maxParameters = 64
	// maxStringCommand is more than the number of any string sequence has.
	maxStringCommand = 8
)

// escapeFilter draws the text of a terminal stream in an outputBuffer and
// leaves the escape sequences out. It carries its state between reads.
type escapeFilter struct {
	state      escapeState
	parameters []byte
	// command is the start of a string sequence, which says what it is for.
	command []byte
	// partial is the start of a UTF-8 sequence that the read cut.
	partial []byte
}

func (f *escapeFilter) feed(raw []byte, line *outputBuffer) {
	for _, char := range raw {
		if char < ' ' || char == 0x7f {
			f.flushPartial(line)
			f.control(char, line)
			continue
		}
		f.printable(char, line)
	}
}

// control handles the characters that act inside a sequence too. A line end
// also ends any sequence: one that a program left open must hide no output.
func (f *escapeFilter) control(char byte, line *outputBuffer) {
	switch char {
	case escapeByte:
		f.startEscape()
	case '\n':
		f.state = inText
		line.endLine()
	case bellByte, 0x18, 0x1a: // CAN and SUB abort a sequence
		f.state = inText
	case '\r':
		line.moveTo(0)
	case '\b':
		line.moveTo(line.column - 1)
	case '\t':
		if f.state == inText {
			line.put('\t')
		}
	}
}

func (f *escapeFilter) startEscape() {
	if f.state == inString {
		f.state = afterStringEscape
		return
	}
	f.state = afterEscape
}

func (f *escapeFilter) printable(char byte, line *outputBuffer) {
	switch f.state {
	case inText:
		f.text(char, line)
	case inString:
		f.stringSequence(char, line)
	case afterStringEscape:
		if f.state = inText; char != '\\' {
			f.escaped(char, line)
		}
	case afterEscape:
		f.escaped(char, line)
	case inControl:
		f.controlSequence(char, line)
	}
}

// escaped reads the byte after ESC.
func (f *escapeFilter) escaped(char byte, line *outputBuffer) {
	switch {
	case char == '[':
		f.state, f.parameters = inControl, f.parameters[:0]
	case char == ']' || char == 'P' || char == 'X' || char == '^' || char == '_':
		f.state, f.command = inString, append(f.command[:0], char)
	case char <= '/': // an intermediate byte: another follows
		f.state = afterEscape
	default:
		f.state = inText
		line.styles.noteEscape(char)
	}
}

// stringSequence looks at the start alone: "]4;" changes a colour, "]0;" the title.
func (f *escapeFilter) stringSequence(char byte, line *outputBuffer) {
	if len(f.command) >= maxStringCommand || bytes.IndexByte(f.command, ';') >= 0 {
		return
	}
	f.command = append(f.command, char)
	if char == ';' {
		line.styles.noteString(string(f.command))
	}
}

func (f *escapeFilter) controlSequence(char byte, line *outputBuffer) {
	if char < '@' {
		if len(f.parameters) < maxParameters {
			f.parameters = append(f.parameters, char)
		}
		return
	}
	f.state = inText
	line.styles.noteControl(char, string(f.parameters))
	switch char {
	case 'K':
		line.erase(f.parameter(0))
	case 'G':
		line.moveTo(f.parameter(1) - 1)
	case 'C':
		line.moveTo(line.column + f.parameter(1))
	case 'D':
		line.moveTo(line.column - f.parameter(1))
	}
}

func (f *escapeFilter) parameter(missing int) int {
	value, err := strconv.Atoi(string(f.parameters))
	if err != nil {
		return missing
	}
	return value
}

func (f *escapeFilter) text(char byte, line *outputBuffer) {
	if len(f.partial) == 0 && char < utf8.RuneSelf {
		line.put(rune(char))
		return
	}
	f.partial = append(f.partial, char)
	for len(f.partial) > 0 && utf8.FullRune(f.partial) {
		decoded, size := utf8.DecodeRune(f.partial)
		f.partial = f.partial[size:]
		if !unicode.IsControl(decoded) {
			line.put(decoded)
		}
	}
}

func (f *escapeFilter) flushPartial(line *outputBuffer) {
	if len(f.partial) > 0 {
		f.partial = f.partial[:0]
		line.put(utf8.RuneError)
	}
}
