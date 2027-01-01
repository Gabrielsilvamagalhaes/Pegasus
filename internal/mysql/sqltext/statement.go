package sqltext

import (
	"slices"
	"strings"
)

// readingVerbs start the statements that change nothing. SET is not one of them: it can
// end the read only mode of a connection.
var readingVerbs = []string{
	"SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "TABLE", "VALUES", "USE", "HELP", "ROLLBACK",
}

// Statement is one statement of a script.
//
//	statement := sqltext.Parse("DELETE FROM orders", sqltext.BackslashEscapes)
type Statement struct {
	Text string
	// tokens start at the verb: a WITH before it is left out.
	tokens []token
	// whole are all of them.
	whole []token
}

// Split returns the statements of script, without those that are empty. The body of a
// procedure, function, trigger or event is not split, so nothing can follow it.
//
//	for _, statement := range sqltext.Split(script, sqltext.BackslashEscapes) { run(statement.Text) }
func Split(script string, backslashes Backslashes) []Statement {
	var statements []Statement
	var current []token
	start := 0
	for _, next := range scan(script, backslashes) {
		if !next.isSymbol(";") || hasBody(current) {
			current = append(current, next)
			continue
		}
		statements = appendStatement(statements, script[start:next.start], current)
		current, start = nil, next.end
	}
	return appendStatement(statements, script[start:], current)
}

func appendStatement(statements []Statement, text string, tokens []token) []Statement {
	if len(tokens) == 0 {
		return statements
	}
	return append(statements, Statement{Text: strings.TrimSpace(text), tokens: fromVerb(tokens), whole: tokens})
}

// Parse reads script as one statement.
//
//	reads := sqltext.Parse(typed, sqltext.BackslashEscapes).Reads()
func Parse(script string, backslashes Backslashes) Statement {
	whole := scan(script, backslashes)
	return Statement{Text: script, tokens: fromVerb(whole), whole: whole}
}

// Verb is the word that says what the statement does, in capitals, or empty.
//
//	sqltext.Parse("with a as (select 1) delete from t", sqltext.BackslashEscapes).Verb() // "DELETE"
func (s Statement) Verb() string {
	for _, one := range s.tokens {
		if !one.isSymbol("(") {
			return strings.ToUpper(one.text)
		}
	}
	return ""
}

// Reads tells whether the statement can run on a read only connection. When in doubt it
// says no.
//
//	if isReadOnly && !statement.Reads() { refuse() }
func (s Statement) Reads() bool {
	if !slices.Contains(readingVerbs, s.Verb()) {
		return false
	}
	if s.Verb() == "EXPLAIN" && s.has("ANALYZE") {
		return !slices.ContainsFunc(s.tokens, isChangingVerb)
	}
	return !s.has("OUTFILE") && !s.has("DUMPFILE")
}

// ReadsServerFile tells whether the statement reads a file of the computer that MySQL runs
// on, which is no row of a table.
//
//	sqltext.Parse("SELECT LOAD_FILE('/etc/passwd')", sqltext.BackslashEscapes).ReadsServerFile() // true
func (s Statement) ReadsServerFile() bool {
	return slices.ContainsFunc(s.whole, func(one token) bool {
		return one.is("LOAD_FILE") || strings.EqualFold(one.text, "`LOAD_FILE`")
	})
}

func isChangingVerb(one token) bool {
	return one.is("DELETE") || one.is("UPDATE") || one.is("INSERT") || one.is("REPLACE")
}

func (s Statement) has(word string) bool {
	return slices.ContainsFunc(s.tokens, func(one token) bool { return one.is(word) })
}

// ReachesEveryRow tells whether this is an UPDATE or a DELETE with neither WHERE nor LIMIT.
//
//	if statement.ReachesEveryRow() { askTheUser(statement.Table()) }
func (s Statement) ReachesEveryRow() bool {
	if verb := s.Verb(); verb != "DELETE" && verb != "UPDATE" {
		return false
	}
	return !slices.ContainsFunc(outermost(s.tokens), func(one token) bool { return one.is("WHERE") || one.is("LIMIT") })
}

// Table is the only table that an UPDATE or a DELETE changes, as it was written. It is
// empty when there are several.
//
//	sqltext.Parse("DELETE FROM shop.orders", sqltext.BackslashEscapes).Table() // "shop.orders"
func (s Statement) Table() string {
	outer := outermost(s.tokens)
	from := slices.IndexFunc(outer, func(one token) bool { return one.is("FROM") })
	if s.Verb() == "UPDATE" {
		from = 0
	}
	if from < 0 {
		return ""
	}
	name, rest := tableName(skipModifiers(outer[from+1:]))
	isAlone := len(rest) == 0 || rest[0].is("SET") || rest[0].is("ORDER") || rest[0].is("WHERE")
	if !isAlone || s.namesTablesFirst(outer, from) {
		return ""
	}
	return name
}

// namesTablesFirst tells DELETE a FROM a JOIN b from DELETE FROM a.
func (s Statement) namesTablesFirst(outer []token, from int) bool {
	return s.Verb() == "DELETE" && len(skipModifiers(outer[1:from])) > 0
}

func skipModifiers(tokens []token) []token {
	for len(tokens) > 0 && (tokens[0].is("LOW_PRIORITY") || tokens[0].is("QUICK") || tokens[0].is("IGNORE")) {
		tokens = tokens[1:]
	}
	return tokens
}

// tableName reads name or database.name, and returns what follows it.
func tableName(tokens []token) (string, []token) {
	if len(tokens) == 0 {
		return "", nil
	}
	if len(tokens) > 2 && tokens[1].isSymbol(".") {
		return tokens[0].text + "." + tokens[2].text, tokens[3:]
	}
	return tokens[0].text, tokens[1:]
}

// outermost leaves out what is between parentheses, and the parentheses.
func outermost(tokens []token) []token {
	var outer []token
	depth := 0
	for _, one := range tokens {
		switch {
		case one.isSymbol("("):
			depth++
		case one.isSymbol(")"):
			depth--
		case depth == 0:
			outer = append(outer, one)
		}
	}
	return outer
}

// fromVerb leaves out WITH a AS (...), b AS (...), which comes before the verb.
func fromVerb(tokens []token) []token {
	if len(tokens) == 0 || !tokens[0].is("WITH") {
		return tokens
	}
	depth := 0
	for index, one := range tokens {
		switch {
		case one.isSymbol("("):
			depth++
		case one.isSymbol(")"):
			depth--
		case depth == 0 && index > 0 && tokens[index-1].isSymbol(")") && !one.isSymbol(",") && !one.is("AS"):
			return tokens[index:]
		}
	}
	return tokens
}

// hasBody tells whether tokens start a statement whose body holds statements. What is
// created comes before its name, so CREATE TABLE event has none.
func hasBody(tokens []token) bool {
	if len(tokens) == 0 || !tokens[0].is("CREATE") {
		return false
	}
	for _, one := range tokens[1:] {
		switch {
		case one.is("PROCEDURE"), one.is("FUNCTION"), one.is("TRIGGER"), one.is("EVENT"):
			return true
		case one.is("TABLE"), one.is("VIEW"), one.is("INDEX"), one.is("DATABASE"), one.is("USER"):
			return false
		}
	}
	return false
}
