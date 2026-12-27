package session

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// feedbackSigns are what programs show in place of the letters of a password.
const feedbackSigns = "*\u2022\u25cf"

// sudoFilter leaves out what a terminal shows after the prompt of sudo, up to the
// end of the line. It stands for the password: sudo can show a sign for each
// letter and wipe them with blanks, and either tells how long it is (issue #20).
//
// It does the same from the first sign that answers a key of the user, whatever
// asked for the password: "sudo -p" and other programs have a prompt of their own.
// A terminal with the echo on shows the key itself (issue #22, f87).
//
// It works on the stream and not on the lines read later, so nothing that moves
// the cursor over the prompt gets past it, and a recording that starts in the
// middle of such a line has nothing of it either.
type sudoFilter struct {
	prompt []byte
	// recent is the end of the output so far, where a prompt may have started.
	recent []byte
	// isAsking is set from a prompt to where the terminal leaves its line, which
	// line follows.
	isAsking bool
	line     secretLine
	// isUnanswered is set by a key of the user until the terminal shows something.
	isUnanswered bool
}

// noteKeys is told what the user typed, before the terminal answers. Enter can
// come before the answer to the letters in front of it.
func (s *sudoFilter) noteKeys(keys []byte) {
	first := bytes.IndexFunc(keys, func(key rune) bool { return key > ' ' && unicode.IsPrint(key) })
	if first >= 0 {
		s.isUnanswered = !startsWithSign(keys[first:])
	}
}

func startsWithSign(shown []byte) bool {
	sign, _ := utf8.DecodeRune(shown)
	return strings.ContainsRune(feedbackSigns, sign)
}

// readable returns the part of raw that an agent may read, in memory of its own.
func (s *sudoFilter) readable(raw []byte) []byte {
	if s.isUnanswered && len(raw) > 0 {
		s.isUnanswered = false
		if !s.isAsking && startsWithSign(raw) {
			s.hide()
		}
	}
	kept := []byte(nil)
	for len(raw) > 0 {
		if s.isAsking {
			rest, isOver := s.line.skip(raw)
			if !isOver {
				return kept
			}
			// Whatever moved the cursor, the rest is on another line.
			kept, raw, s.isAsking = append(kept, '\n'), rest, false
		}
		length := s.untilPrompt(raw)
		kept, raw = append(kept, raw[:length]...), raw[length:]
	}
	return kept
}

func (s *sudoFilter) hide() { s.isAsking, s.line, s.recent = true, secretLine{}, nil }

// untilPrompt returns how much of raw comes up to the end of the first prompt, or
// all of it.
func (s *sudoFilter) untilPrompt(raw []byte) int {
	seen := append(s.recent, raw...)
	if at := bytes.Index(seen, s.prompt); at >= 0 {
		length := at + len(s.prompt) - len(s.recent)
		s.hide()
		return length
	}
	s.recent = bytes.Clone(seen[max(0, len(seen)-len(s.prompt)+1):])
	return len(raw)
}
