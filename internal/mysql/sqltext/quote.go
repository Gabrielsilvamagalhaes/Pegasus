package sqltext

import "strings"

// Quote returns text as a string of SQL, for a server with that rule about backslashes.
//
//	sqltext.Quote("it's", sqltext.BackslashEscapes) // 'it''s'
func Quote(text string, backslashes Backslashes) string {
	if backslashes == BackslashEscapes {
		text = strings.ReplaceAll(text, `\`, `\\`)
	}
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

// QuoteName returns the name of a database, table or column as SQL.
//
//	sqltext.QuoteName("order") // `order`
func QuoteName(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }
