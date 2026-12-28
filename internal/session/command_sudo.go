package session

import "bytes"

// sudoFilter leaves out what a terminal shows after the prompt of sudo, up to the
// end of the line. It stands for the password: sudo can show a sign for each
// letter and wipe them with blanks, and either tells how long it is (issue #20).
// typed does that for whatever else asks the user, such as "sudo -p".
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
	typed    typedLines
}

// noteKeys is told what the user typed, before the terminal answers.
func (s *sudoFilter) noteKeys(keys []byte) { s.typed.noteKeys(keys) }

// readable returns the part of raw that an agent may read, in memory of its own. Some
// of it can come with a later part, or with pass.
func (s *sudoFilter) readable(raw []byte) []byte { return s.withoutAnswers(s.typed.readable(raw)) }

// pass is a prompt of the shell that comes after every key of the user.
func (s *sudoFilter) pass() []byte { return s.withoutAnswers(s.typed.pass()) }

// withoutAnswers leaves out what follows the prompt of sudo.
func (s *sudoFilter) withoutAnswers(raw []byte) []byte {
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
