package session

import (
	"regexp"
	"strings"
)

// frameSigns are what a dialog draws around a field.
const frameSigns = " |\u2502\u2503\u2551"

// endsAsQuestion matches a text with the sign of a question right before the cursor.
var endsAsQuestion = regexp.MustCompile(`[:?>]\s*$`)

// asksForSecretAtCursor judges what a full-screen program has at its cursor (issue #35). The
// rest of its screen is the text of a file or a list of processes, which can have any word in
// it. A question stands left of the cursor, or above an empty field. Keys and one letter can
// spell no secret, and pass where the screen does not look like such a question for certain.
func (s inputScreen) asksForSecretAtCursor(input AgentInput) bool {
	left := strings.Trim(s.picture.BeforeCursor(), frameSigns)
	isField := left == "" && s.picture.IsCursorShown
	isSpelled := input.Text != "" && !input.isOneCharacter()
	switch {
	case s.isEditing && s.picture.CursorRow < s.picture.Rows:
		// The text of a file. The last row of vim has its questions.
		return isSpelled && endsAsQuestion.MatchString(left) && secretWords.MatchString(left)
	case hasLetter.MatchString(left):
		return (isSpelled || s.picture.IsCursorShown) && secretWords.MatchString(left)
	default:
		return (isSpelled || isField) && secretWords.MatchString(s.textAboveCursor())
	}
}

// textAboveCursor returns the nearest row above the cursor that says something.
func (s inputScreen) textAboveCursor() string {
	for row := s.picture.CursorRow - 1; row > 0; row-- {
		if text := s.picture.RowText(row); hasLetter.MatchString(text) {
			return text
		}
	}
	return ""
}
