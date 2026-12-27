package policy

import "strings"

// word is one word of a command as the program will receive it.
type word struct {
	text string
	// isQuoted tells that a part of it was in quotes, even an empty one.
	isQuoted bool
	// isBuilt tells that the shell computes a part of it, which is a "*" in text.
	// Only readShellLine finds such words.
	isBuilt bool
}

// isName holds for a word that says by itself what it is.
func (w word) isName() bool { return !w.isQuoted && !w.isBuilt }

// stage is one command of a pipeline. It has at least one word.
type stage []word

// texts returns the words without how they were written.
func (s stage) texts() []string {
	texts := make([]string, len(s))
	for index, written := range s {
		texts[index] = written.text
	}
	return texts
}

// parsePipeline splits a line into its stages, or reports that the line is
// more than plain words, quoted text and "|". It lists what it knows instead of
// what is dangerous, so a syntax that nobody thought of is not plain.
func parsePipeline(line string) (stages []stage, isPlain bool) {
	reader := lineReader{rest: line}
	for reader.rest != "" {
		if !reader.step() {
			return nil, false
		}
	}
	if !reader.endStage() {
		return nil, false
	}
	return reader.stages, true
}

type lineReader struct {
	rest   string
	stages []stage
	words  stage
	// open is the word being read, nil between words.
	open *word
	// isTarget is set while the next word is the file of a redirection.
	isTarget bool
}

// step reads one character or one quoted text.
func (r *lineReader) step() bool {
	char := r.rest[0]
	if char == '\'' || char == '"' {
		return r.readQuoted(char)
	}
	r.rest = r.rest[1:]
	switch {
	case char == ' ':
		r.endWord()
		return true
	case char == '|':
		return r.endStage()
	case isPlainByte(char) || char == '=' && r.takesEqualSign():
		r.word().text += string(rune(char))
		return true
	default:
		return false
	}
}

func (r *lineReader) word() *word {
	if r.open == nil {
		r.open = &word{}
	}
	return r.open
}

func (r *lineReader) endWord() {
	if r.open != nil && !r.isTarget {
		r.words = append(r.words, *r.open)
	}
	r.isTarget, r.open = r.isTarget && r.open == nil, nil
}

// endStage refuses an empty one, which also refuses "||".
func (r *lineReader) endStage() bool {
	r.endWord()
	if len(r.words) == 0 {
		return false
	}
	r.stages, r.words = append(r.stages, r.words), nil
	return true
}

// readQuoted refuses a second ' right after the closing one: with the option
// RC_QUOTES, zsh reads both as a quote inside the text.
func (r *lineReader) readQuoted(quote byte) bool {
	text, rest, isClosed := strings.Cut(r.rest[1:], string(rune(quote)))
	if !isClosed || strings.ContainsFunc(text, isControlOrForeign) {
		return false
	}
	if quote == '"' && strings.ContainsAny(text, "$`\\!") {
		return false
	}
	if quote == '\'' && strings.HasPrefix(rest, "'") {
		return false
	}
	open := r.word()
	open.text, open.isQuoted, r.rest = open.text+text, true, rest
	return true
}

// isPlainByte holds for what stands for itself in bash and in zsh, wherever it
// is in a word and whatever options are set.
func isPlainByte(char byte) bool {
	return isLetterOrDigit(char) || strings.IndexByte("_-./:,+@%", char) >= 0
}

// takesEqualSign holds inside an option, as in --since=today. In any other word
// the sign can make an assignment, and at the start of a word or a value zsh
// replaces =name by the path of a program.
func (r *lineReader) takesEqualSign() bool {
	if r.open == nil || !strings.HasPrefix(r.open.text, "-") {
		return false
	}
	return isLetterOrDigit(r.open.text[len(r.open.text)-1])
}

func isLetterOrDigit(char byte) bool {
	return 'a' <= char && char <= 'z' || 'A' <= char && char <= 'Z' || '0' <= char && char <= '9'
}

// isControlOrForeign holds for everything but printable ASCII. In some locales
// a shell reads other bytes together with the ones that follow.
func isControlOrForeign(char rune) bool {
	return char < ' ' || char > '~'
}
