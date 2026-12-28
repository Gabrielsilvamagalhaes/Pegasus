// Package osc133 finds the OSC 133 markers a shell with shell integration
// prints around its prompt and its commands. It is pure logic: bytes in,
// pieces out. Whether a marker is genuine is for the caller to decide, by its
// ID: any program can print one.
package osc133

import (
	"bytes"
	"net/url"
	"strconv"
	"strings"
)

// Kind is what a marker marks.
//
//	if marker.Kind == osc133.CommandEnd { finish(marker.Number) }
type Kind byte

// The markers this package knows. The letters are the ones terminals agree on,
// except InputWanted, PromptLines, LoadRefused and LineStart, which only Pegasus
// uses and terminals ignore.
const (
	PromptStart Kind = 'A'
	PromptEnd   Kind = 'B'
	OutputStart Kind = 'C'
	CommandEnd  Kind = 'D'
	InputWanted Kind = 'R'
	PromptLines Kind = 'L'
	LoadRefused Kind = 'F'
	// LineStart comes before the output of a line that the user entered.
	LineStart Kind = 'S'
)

const (
	escape     = 0x1b
	bell       = 0x07
	prefix     = "\x1b]133;"
	knownKinds = "ABCDRLFS"
	// numberedKinds have a number as their first option.
	numberedKinds = "ADL"
	idOption      = "aid="
	// exitOption and directoryOption are of a PromptStart.
	exitOption      = "exit="
	directoryOption = "dir="
	// maxBody keeps a sequence that never ends from holding output back. A
	// PromptStart may be longer, for a directory of 1024 bytes with each one encoded.
	maxBody       = 256
	maxPromptBody = 4096
)

// Marker is one OSC 133 sequence.
//
//	osc133.Marker{Kind: osc133.CommandEnd, Number: 1, HasNumber: true, ID: "K7Q2"}
type Marker struct {
	Kind Kind
	// Number is the exit code of a CommandEnd, how many line ends the prompt of a
	// PromptLines has, or what Pegasus has a PromptStart say about the prompt. It
	// is only meaningful with HasNumber.
	Number    int
	HasNumber bool
	// ID is the value of the option "aid", or empty.
	ID string
	// ExitCode is how the line before a PromptStart ended. It is only meaningful with
	// HasExitCode.
	ExitCode    int
	HasExitCode bool
	// Directory is where the shell is at a PromptStart, or empty when it is not known.
	// It is the bytes of the name, which can be anything: not text to show as it is.
	Directory string
}

// Piece is a run of output without markers, or one marker. Raw is always the
// exact bytes, so all pieces together are the stream.
//
//	if piece.Marker == nil { show(piece.Raw) }
type Piece struct {
	Raw    []byte
	Marker *Marker
}

// Parser takes a stream apart, however its reads cut it. The zero value is
// ready to use.
//
//	parser := &osc133.Parser{}
//	for _, piece := range parser.Parse(chunk) { handle(piece) }
type Parser struct {
	held []byte
}

// Parse returns the pieces that chunk completes. The start of a possible marker
// at its end is held back until more arrives. The pieces may share memory with
// chunk.
//
//	pieces := parser.Parse(chunk)
func (p *Parser) Parse(chunk []byte) []Piece {
	stream := chunk
	if len(p.held) > 0 {
		stream = append(p.held, chunk...)
		p.held = nil
	}
	pieces := []Piece{}
	for {
		start, length, marker := nextMarker(stream)
		if start > 0 {
			pieces = append(pieces, Piece{Raw: stream[:start]})
		}
		if marker == nil {
			p.held = bytes.Clone(stream[start:])
			return pieces
		}
		pieces = append(pieces, Piece{Raw: stream[start : start+length], Marker: marker})
		stream = stream[start+length:]
	}
}

// Flush returns what is held back, for when nothing more will arrive.
//
//	rest := parser.Flush()
func (p *Parser) Flush() []byte {
	held := p.held
	p.held = nil
	return held
}

// nextMarker returns where the first marker of stream is. Without one, start
// is where a marker that may still be completed begins, or the end.
func nextMarker(stream []byte) (start, length int, marker *Marker) {
	for offset := 0; ; offset++ {
		found := bytes.IndexByte(stream[offset:], escape)
		if found < 0 {
			return len(stream), 0, nil
		}
		offset += found
		length, complete := sequenceLength(stream[offset:])
		if !complete {
			return offset, 0, nil
		}
		if length == 0 {
			continue
		}
		if marker := readMarker(string(stream[offset : offset+length])); marker != nil {
			return offset, length, marker
		}
	}
}

// sequenceLength returns the length of the OSC 133 sequence that candidate
// starts with, and 0 if it starts with something else. It is not complete when
// only more bytes can tell. A control character ends the attempt: a program
// that leaves a sequence open must not swallow the marker that comes after it.
func sequenceLength(candidate []byte) (length int, complete bool) {
	if len(candidate) < len(prefix) {
		return 0, !strings.HasPrefix(prefix, string(candidate))
	}
	if !bytes.HasPrefix(candidate, []byte(prefix)) {
		return 0, true
	}
	body := candidate[len(prefix):]
	end := bytes.IndexFunc(body, func(char rune) bool { return char < ' ' })
	limit := longestBody(body)
	if end > limit || (end < 0 && len(body) > limit) {
		return 0, true
	}
	if end < 0 {
		return 0, false
	}
	return terminatedLength(body[end:], len(prefix)+end)
}

func longestBody(body []byte) int {
	if len(body) > 0 && Kind(body[0]) == PromptStart {
		return maxPromptBody
	}
	return maxBody
}

// terminatedLength accepts BEL and ST (ESC \) as the end of a sequence.
func terminatedLength(rest []byte, before int) (length int, complete bool) {
	switch {
	case rest[0] == bell:
		return before + 1, true
	case rest[0] != escape:
		return 0, true
	case len(rest) == 1:
		return 0, false
	case rest[1] == '\\':
		return before + 2, true
	default:
		return 0, true
	}
}

// readMarker returns nil for a sequence that is no marker this package knows.
func readMarker(sequence string) *Marker {
	body := strings.TrimSuffix(strings.TrimPrefix(sequence, prefix), "\x07")
	body = strings.TrimSuffix(body, "\x1b\\")
	kind, options, _ := strings.Cut(body, ";")
	if len(kind) != 1 || !strings.Contains(knownKinds, kind) {
		return nil
	}
	marker := &Marker{Kind: Kind(kind[0])}
	for position, option := range strings.Split(options, ";") {
		marker.readOption(option)
		if position == 0 && strings.Contains(numberedKinds, kind) {
			marker.Number, marker.HasNumber = readNumber(option)
		}
	}
	return marker
}

// readOption leaves out an option that this package does not know.
func (m *Marker) readOption(option string) {
	if id, isID := strings.CutPrefix(option, idOption); isID {
		m.ID = id
	}
	if m.Kind != PromptStart {
		return
	}
	if code, isExit := strings.CutPrefix(option, exitOption); isExit {
		// zsh has negative ones.
		if parsed, err := strconv.ParseInt(code, 10, 32); err == nil {
			m.ExitCode, m.HasExitCode = int(parsed), true
		}
	}
	if encoded, isDirectory := strings.CutPrefix(option, directoryOption); isDirectory {
		// One that is not encoded as it should be stays unknown.
		m.Directory, _ = url.PathUnescape(encoded)
	}
}

func readNumber(text string) (number int, ok bool) {
	parsed, err := strconv.ParseUint(text, 10, 31)
	return int(parsed), err == nil
}
