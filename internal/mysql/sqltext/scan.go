// Package sqltext reads the text of MySQL statements: where each one ends, whether it
// only reads, and whether it reaches every row of a table. It is pure logic, and no
// parser of SQL: the server has the last word on what a statement means.
package sqltext

import "strings"

// Backslashes says what a backslash in a string means to the server, which depends on
// its NO_BACKSLASH_ESCAPES mode.
//
//	statements := sqltext.Split(script, sqltext.BackslashEscapes)
type Backslashes bool

// The two rules of a server.
const (
	// BackslashEscapes is the default: \' does not end a string.
	BackslashEscapes Backslashes = true
	// PlainBackslashes is NO_BACKSLASH_ESCAPES: a backslash is a character like others.
	PlainBackslashes Backslashes = false
)

type tokenKind int

const (
	wordToken tokenKind = iota
	symbolToken
	textToken // a string or a quoted name
)

type token struct {
	kind  tokenKind
	text  string
	start int
	end   int
}

// is compares a word without regard to case.
func (t token) is(word string) bool { return t.kind == wordToken && strings.EqualFold(t.text, word) }

func (t token) isSymbol(symbol string) bool { return t.kind == symbolToken && t.text == symbol }

type scanner struct {
	script      string
	backslashes Backslashes
	at          int
	tokens      []token
}

// scan returns the tokens of script without its comments. What is in a comment that the
// server runs, as /*!50000 ... */, counts as part of the script.
func scan(script string, backslashes Backslashes) []token {
	s := &scanner{script: script, backslashes: backslashes}
	for s.at < len(script) {
		if !s.skipBlank() {
			s.next()
		}
	}
	return s.tokens
}

func (s *scanner) rest() string { return s.script[s.at:] }

// skipBlank moves over one space or comment, and tells whether there was one.
func (s *scanner) skipBlank() bool {
	rest := s.rest()
	switch {
	case rest[0] <= ' ':
		s.at++
	case rest[0] == '#', strings.HasPrefix(rest, "--") && (len(rest) == 2 || rest[2] <= ' '):
		s.skipPast("\n", 1)
	case strings.HasPrefix(rest, "/*!"), strings.HasPrefix(rest, "/*M!"):
		s.at += strings.IndexByte(rest, '!') + 1
		for s.at < len(s.script) && isDigit(s.script[s.at]) {
			s.at++
		}
	case strings.HasPrefix(rest, "/*"):
		s.skipPast("*/", 2)
	case strings.HasPrefix(rest, "*/"):
		s.at += 2
	default:
		return false
	}
	return true
}

// skipPast moves behind the next end, looking from offset on, or to the end of the script.
func (s *scanner) skipPast(end string, offset int) {
	found := strings.Index(s.script[s.at+offset:], end)
	if found < 0 {
		s.at = len(s.script)
		return
	}
	s.at += offset + found + len(end)
}

func (s *scanner) next() {
	start, kind := s.at, symbolToken
	switch first := s.script[s.at]; {
	case first == '\'' || first == '"' || first == '`':
		kind = textToken
		s.skipQuoted(first)
	case isWordByte(first):
		kind = wordToken
		for s.at < len(s.script) && isWordByte(s.script[s.at]) {
			s.at++
		}
	default:
		s.at++
	}
	s.tokens = append(s.tokens, token{kind: kind, text: s.script[start:s.at], start: start, end: s.at})
}

// skipQuoted moves behind the closing quote. A doubled quote does not close.
func (s *scanner) skipQuoted(quote byte) {
	for s.at++; s.at < len(s.script); s.at++ {
		switch s.script[s.at] {
		case '\\':
			if quote != '`' && s.backslashes == BackslashEscapes {
				s.at++
			}
		case quote:
			if s.at+1 == len(s.script) || s.script[s.at+1] != quote {
				s.at++
				return
			}
			s.at++
		}
	}
	s.at = len(s.script)
}

func isDigit(char byte) bool { return '0' <= char && char <= '9' }

// isWordByte takes any byte outside ASCII as a letter, as MySQL does in names.
func isWordByte(char byte) bool {
	return isDigit(char) || 'a' <= char && char <= 'z' || 'A' <= char && char <= 'Z' ||
		char == '_' || char == '$' || char >= 0x80
}
