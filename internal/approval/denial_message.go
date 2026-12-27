package approval

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxDenialMessage is how many characters of a message reach the agent.
const MaxDenialMessage = 500

// cleanMessage returns what the agent gets of a message that the user typed. It
// repairs instead of refusing, because a denial must always work: controls and
// line ends become spaces, what nobody sees is dropped, and the rest is cut.
func cleanMessage(typed string) string {
	visible := strings.Map(func(char rune) rune {
		switch {
		case unicode.IsControl(char) || unicode.In(char, unicode.Zl, unicode.Zp):
			return ' '
		case char == utf8.RuneError || unicode.In(char, unicode.Cf, unicode.Co, unicode.Cs):
			return -1
		default:
			return char
		}
	}, typed)
	characters := []rune(strings.TrimSpace(visible))
	return strings.TrimSpace(string(characters[:min(len(characters), MaxDenialMessage)]))
}
