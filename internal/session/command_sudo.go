package session

import "bytes"

// sudoFilter leaves out what a terminal shows after the prompt of sudo, up to the
// end of the line. It stands for the password: sudo can show a sign for each
// letter and wipe them with blanks, and either tells how long it is (issue #20).
//
// It works on the stream and not on the lines read later, so nothing that moves
// the cursor over the prompt gets past it, and a recording that starts in the
// middle of such a line has nothing of it either.
type sudoFilter struct {
	prompt []byte
	// recent is the end of the output so far, where a prompt may have started.
	recent []byte
	// isAsking is set from a prompt to the next line end.
	isAsking bool
}

// readable returns the part of raw that an agent may read, in memory of its own.
func (s *sudoFilter) readable(raw []byte) []byte {
	kept := []byte(nil)
	for len(raw) > 0 {
		if s.isAsking {
			end := bytes.IndexByte(raw, '\n')
			if end < 0 {
				return kept
			}
			raw, s.isAsking = raw[end:], false
		}
		length := s.untilPrompt(raw)
		kept, raw = append(kept, raw[:length]...), raw[length:]
	}
	return kept
}

// untilPrompt returns how much of raw comes up to the end of the first prompt, or
// all of it.
func (s *sudoFilter) untilPrompt(raw []byte) int {
	seen := append(s.recent, raw...)
	if at := bytes.Index(seen, s.prompt); at >= 0 {
		length := at + len(s.prompt) - len(s.recent)
		s.isAsking, s.recent = true, nil
		return length
	}
	s.recent = bytes.Clone(seen[max(0, len(seen)-len(s.prompt)+1):])
	return len(raw)
}
