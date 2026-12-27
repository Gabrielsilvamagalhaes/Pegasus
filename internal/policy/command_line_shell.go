package policy

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// plainExpansion is a variable, or one with another text in place of it or cut
	// off it. The other forms of bash and zsh can run what is in the variable.
	plainExpansion = regexp.MustCompile(`^\$(?:\w+|[?!@*#$-]|\{(?:[?@*#$-]|#\w+|\w+(?:(?::?[-+]|##?|%%?)[\w./*,-]*)?)\})`)
	redirection    = regexp.MustCompile(`^(?:<>|>>|>\||>&|<&|<|>)`)
	fileNumber     = regexp.MustCompile(`^[0-9]+$`)
)

// readShellLine splits any line into the simple commands in it, with those of its
// substitutions, wherever the shell would run them. It also takes the variables,
// patterns, lists, groups and redirections that parsePipeline refuses, and reports
// false for whatever bash and zsh could read in another way than this.
func readShellLine(line string) (stages []stage, isRead bool) {
	reader := lineReader{rest: line}
	isRead = reader.readShell("")
	return reader.stages, isRead
}

// readShell reads up to end, which closes a substitution or a group, or the whole
// line when there is none.
func (r *lineReader) readShell(end string) bool {
	for r.rest != "" {
		if after, isEnd := strings.CutPrefix(r.rest, end); isEnd && end != "" {
			r.rest = after
			r.closeStage()
			return true
		}
		if !r.stepShell() {
			return false
		}
	}
	r.closeStage()
	return end == ""
}

// closeStage is endStage where nothing between two signs is no mistake.
func (r *lineReader) closeStage() {
	r.endWord()
	r.isTarget = false
	if len(r.words) > 0 {
		r.stages, r.words = append(r.stages, r.words), nil
	}
}

// stepShell reads one character, or what starts with it.
func (r *lineReader) stepShell() bool {
	switch r.rest[0] {
	case '\'':
		return r.readLiteral()
	case '"':
		return r.readText()
	case '$':
		return r.readExpansion()
	case '`':
		return r.readBackquotes()
	case '\\':
		return r.readEscape(false)
	case '&':
		return r.readAmpersand()
	case '<', '>':
		return r.readRedirection()
	case '(':
		return r.readGroup()
	default:
		return r.readPlain()
	}
}

func (r *lineReader) readPlain() bool {
	char, size := utf8.DecodeRuneInString(r.rest)
	if strings.ContainsRune("*?[]{}~^#=", char) {
		return r.readPattern()
	}
	taken := r.rest[:size]
	r.rest = r.rest[size:]
	switch {
	case char == ' ' || char == '\t':
		r.endWord()
	case strings.ContainsRune("\n;|", char):
		r.closeStage()
	case char < utf8.RuneSelf && (isPlainByte(byte(char)) || char == '!'):
		r.word().text += taken
	case char >= utf8.RuneSelf && isShown(char):
		// A name that looks like another one is no name.
		r.word().text += taken
		r.open.isQuoted = true
	default:
		return false
	}
	return true
}

func isShown(char rune) bool { return char != utf8.RuneError && unicode.IsPrint(char) }

// wordOfShell is one that is no pattern where a word can start.
var wordOfShell = regexp.MustCompile(`^(?:\[\[?[ \t]|[{}](?:[ \t\n;|&)<>]|$)|\{\})`)

// readPattern reads the signs that make the shell look for files, or for another
// text, unless they are words of their own, such as the "[" of a test.
func (r *lineReader) readPattern() bool {
	isStart, char := r.open == nil, r.rest[0]
	if own := strings.TrimRight(wordOfShell.FindString(r.rest), " \t\n;|&)<>"); own != "" && (isStart || own == "{}") {
		r.word().text += own
		r.rest = r.rest[len(own):]
		return true
	}
	r.rest = r.rest[1:]
	switch {
	case char == '#' && isStart:
		// A comment to bash and a word to zsh.
		return false
	case char == ']' || char == '#' || char == '=' && !isStart:
		r.word().text += string(rune(char))
	default:
		r.build()
	}
	return true
}

// build adds what only the shell knows to the open word.
func (r *lineReader) build() {
	r.word().text += "*"
	r.open.isBuilt = true
}

// readLiteral refuses a second ' right after the closing one, as readQuoted does.
func (r *lineReader) readLiteral() bool {
	text, rest, isClosed := strings.Cut(r.rest[1:], "'")
	if !isClosed || strings.HasPrefix(rest, "'") || strings.ContainsFunc(text, isHiddenInText) {
		return false
	}
	r.word().text += text
	r.open.isQuoted, r.rest = true, rest
	return true
}

func isHiddenInText(char rune) bool { return char != '\n' && char != '\t' && !isShown(char) }

// readText reads what is in double quotes.
func (r *lineReader) readText() bool {
	r.word().isQuoted = true
	r.rest = r.rest[1:]
	for r.rest != "" {
		if after, isClosed := strings.CutPrefix(r.rest, `"`); isClosed {
			r.rest = after
			return true
		}
		if !r.stepText() {
			return false
		}
	}
	return false
}

func (r *lineReader) stepText() bool {
	switch {
	case r.rest[0] == '$' && !strings.HasPrefix(r.rest, `$"`):
		return r.readExpansion()
	case r.rest[0] == '`':
		return r.readBackquotes()
	case r.rest[0] == '\\':
		return r.readEscape(true)
	}
	char, size := utf8.DecodeRuneInString(r.rest)
	r.word().text += r.rest[:size]
	r.rest = r.rest[size:]
	return !isHiddenInText(char)
}

// readEscape keeps the backslash where double quotes do.
func (r *lineReader) readEscape(isInText bool) bool {
	r.rest = r.rest[1:]
	char, size := utf8.DecodeRuneInString(r.rest)
	escaped := r.rest[:size]
	r.rest = r.rest[size:]
	switch {
	case escaped == "" || isHiddenInText(char):
		return false
	case escaped == "\n":
		return true
	case isInText && !strings.Contains("$`\"\\", escaped):
		escaped = `\` + escaped
	}
	r.word().text += escaped
	r.open.isQuoted = true
	return true
}

func (r *lineReader) readExpansion() bool {
	r.build()
	if strings.HasPrefix(r.rest, "$(") && !strings.HasPrefix(r.rest, "$((") {
		r.rest = r.rest[len("$("):]
		return r.readNested()
	}
	found := plainExpansion.FindString(r.rest)
	r.rest = r.rest[len(found):]
	// A subscript is arithmetic, which can run commands.
	return found != "" && !strings.HasPrefix(r.rest, "[")
}

// readNested reads the commands of a substitution, whose value is a part of the
// open word.
func (r *lineReader) readNested() bool {
	outer := *r
	r.words, r.open, r.isTarget = nil, nil, false
	isRead := r.readShell(")")
	r.words, r.open, r.isTarget = outer.words, outer.open, outer.isTarget
	return isRead
}

// readBackquotes refuses escapes and double quotes in them, which mean something
// else there.
func (r *lineReader) readBackquotes() bool {
	r.build()
	body, rest, isClosed := strings.Cut(r.rest[1:], "`")
	if !isClosed || strings.ContainsAny(body, "\\\"") {
		return false
	}
	nested := lineReader{rest: body}
	if !nested.readShell("") {
		return false
	}
	r.stages, r.rest = append(r.stages, nested.stages...), rest
	return true
}

// readAmpersand ends a command, unless the sign is a part of "&>".
func (r *lineReader) readAmpersand() bool {
	r.rest = r.rest[1:]
	if strings.HasPrefix(r.rest, ">") {
		r.endWord()
		return r.readRedirection()
	}
	r.closeStage()
	return true
}

// readRedirection leaves the file out of the words, and the number in front.
func (r *lineReader) readRedirection() bool {
	if r.open != nil && r.open.isName() && fileNumber.MatchString(r.open.text) {
		r.open = nil
	}
	sign := redirection.FindString(r.rest)
	r.rest = r.rest[len(sign):]
	if len(sign) == 1 && strings.HasPrefix(r.rest, "(") {
		r.build()
		r.rest = r.rest[1:]
		return r.readNested()
	}
	r.endWord()
	r.isTarget = true
	// A text for the input, or a sign that only zsh takes.
	return r.rest == "" || !strings.ContainsAny(r.rest[:1], "<>|&!(")
}

// readGroup takes a group where a command can start. Elsewhere it is a function, an
// array or a pattern.
func (r *lineReader) readGroup() bool {
	if r.open != nil || r.isTarget || len(r.words.called()) > 0 || strings.HasPrefix(r.rest, "((") {
		return false
	}
	r.closeStage()
	r.rest = r.rest[1:]
	return r.readShell(")")
}
