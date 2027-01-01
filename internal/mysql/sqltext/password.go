package sqltext

import (
	"slices"
	"strings"
)

// SetsPassword tells whether a statement of script sets a password, so that the script is
// not to be written down. When in doubt it says yes. It looks at the words and the names
// in backquotes, and not at what is in a string: that a table has a column for passwords
// is no secret, and its definition is not one either.
//
//	sqltext.SetsPassword("ALTER USER app IDENTIFIED BY 'hunter2'") // true
func SetsPassword(script string) bool {
	// A wrong guess about the backslashes ends a string too late or too early, so both count.
	return slices.ContainsFunc(Split(script, BackslashEscapes), Statement.setsPassword) ||
		slices.ContainsFunc(Split(script, PlainBackslashes), Statement.setsPassword)
}

func (s Statement) setsPassword() bool {
	verb := s.Verb()
	isDefinition := verb == "CREATE" || verb == "ALTER"
	if isDefinition && s.has("USER") {
		return true
	}
	if s.Reads() || isDefinition && s.has("TABLE") && !hasBody(s.tokens) {
		return false
	}
	return slices.ContainsFunc(s.tokens, token.namesPassword)
}

func (t token) namesPassword() bool {
	if t.kind == symbolToken || t.text[0] == '\'' || t.text[0] == '"' {
		return false
	}
	name := strings.ToLower(t.text)
	return name == "identified" || strings.Contains(name, "passw") || strings.Contains(name, "passphrase")
}
