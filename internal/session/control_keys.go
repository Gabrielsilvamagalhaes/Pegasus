package session

import (
	"bytes"
	"regexp"
)

// terminalReply matches what a terminal emulator sends by itself, which is not
// the user typing: answers to a program (what it is, how it is, its colours,
// modes and sizes), that it got or lost the focus, and that the pointer passed
// over it. A click and the wheel are the user acting on the program.
var terminalReply = regexp.MustCompile(`(?s)^(?:` +
	`\x1b\[[?>=]?[0-9;]*\$?[cnRyIO]` +
	`|\x1b\[[468];[0-9]+;[0-9]+t` +
	`|\x1b[\]P][^\x07\x1b]*(?:\x07|\x1b\\)` +
	`|\x1b\[<(?:35|39|43|47|51|55|59|63);[0-9]+;[0-9]+[Mm]` +
	`|\x1b\[M[CGKOSW\[_]..` +
	`)+$`)

// cursorQuery makes the terminal emulator report where the cursor is, with a
// cursorReport. In the first row the report can be, byte for byte, the key F3
// held with Shift, Alt or Ctrl.
const cursorQuery = "\x1b[6n"

var (
	cursorReport = regexp.MustCompile(`\x1b\[[0-9]+;[0-9]+R`)
	modifiedF3   = regexp.MustCompile(`\x1b\[1;(?:[2-9]|1[0-6])R`)
)

// cursorQueries counts the reports the terminal emulator owes, which is what
// tells them from F3.
type cursorQueries struct {
	owed int
	// cut is the end of the output so far, for a query in two chunks.
	cut []byte
}

func (q *cursorQueries) note(output []byte) {
	joined := append(q.cut, output...)
	q.owed += bytes.Count(joined, []byte(cursorQuery))
	q.cut = bytes.Clone(joined[max(0, len(joined)-len(cursorQuery)+1):])
}

func (q *cursorQueries) isTyped(keys []byte) bool {
	reports := len(cursorReport.FindAll(keys, -1))
	isF3 := reports > q.owed && modifiedF3.Match(keys)
	q.owed = max(0, q.owed-reports)
	return len(keys) > 0 && (isF3 || !terminalReply.Match(keys))
}
