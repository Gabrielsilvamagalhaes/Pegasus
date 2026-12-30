package dictation

import (
	"regexp"
	"strings"
	"unicode"
)

const (
	// longestName is how many words a name or a command is looked for in.
	longestName = 5
	// shortestName keeps a host called "a" from taking over a word of the sentence.
	shortestName = 3
)

// writtenCommands are commands, and what a model may write in place of one besides other
// capitals and spaces.
var writtenCommands = map[string][]string{
	"docker compose": nil, "docker compose up -d": nil,
	"git pull": nil, "git push": nil, "git status": nil,
	"kubectl": {"cubctl", "cube ctl", "kube ctl"}, "systemctl": nil, "journalctl": nil,
}

var (
	// spokenPath is a path whose first folder is one of every Linux. So "slash the prices"
	// stays as it is.
	spokenPath = regexp.MustCompile(`(?i)\b(?:slash|barra) (?:var|etc|home|opt|srv|tmp|usr|root|dev|proc|mnt|boot|run)\b(?: (?:slash|barra) [\w.-]*\w)*`)
	spokenBar  = regexp.MustCompile(`(?i) ?\b(?:slash|barra) `)
	// spokenFlag only counts behind a command: "mais ou menos a" is no flag.
	spokenFlag = regexp.MustCompile(`(?i)\b(tail|ls|up|rm|cp|df|du|ps|grep|ssh|curl|chmod|chown|mkdir|journalctl|tar|run|exec|logs) (?:menos|minus|dash|traço) ([a-z]{1,3})\b`)
)

// inWriting spells the names of the servers, the commands and the paths of text as they
// are typed: a model writes "Prod 01" and "slash var slash log" as it hears them.
//
//	inWriting("Reinicia o Nginx no Prod 01.", []string{"prod-01"}) // "Reinicia o Nginx no prod-01."
func inWriting(text string, names []string) string {
	text = spokenPath.ReplaceAllStringFunc(text, func(path string) string {
		// A model may shout a folder, as in "slash VAR".
		return strings.ToLower(spokenBar.ReplaceAllString(path, "/"))
	})
	text = spokenFlag.ReplaceAllString(text, "$1 -$2")
	return withNames(text, spellings(names))
}

// spellings finds how a name is written by its letters and digits.
func spellings(names []string) map[string]string {
	known := make(map[string]string, len(names)+len(writtenCommands))
	for command, others := range writtenCommands {
		for _, heard := range append(others, command) {
			known[lettersOf(heard)] = command
		}
	}
	for _, name := range names {
		// An address has only digits, and "port 10005" is no 10.0.0.5.
		if letters := lettersOf(name); len(letters) >= shortestName && strings.ContainsFunc(letters, unicode.IsLetter) {
			known[letters] = name
		}
	}
	return known
}

// withNames writes the longest known name at each place of text.
func withNames(text string, known map[string]string) string {
	words, written := strings.Split(text, " "), []string{}
	for at := 0; at < len(words); {
		name, count := nameAt(words[at:], known)
		written = append(written, name)
		at += count
	}
	return strings.Join(written, " ")
}

// nameAt returns the name that words begin with and how many of them it takes, or else
// the first word.
func nameAt(words []string, known map[string]string) (name string, count int) {
	for count := min(longestName, len(words)); count > 0; count-- {
		phrase := strings.Join(words[:count], " ")
		bare := strings.TrimRight(phrase, ".,;:?!")
		// A mark inside ends a part of the sentence, and a name does not go across it.
		if lettersOf(words[0]) == "" || strings.ContainsAny(bare, ",;?!") || strings.Contains(bare, ". ") {
			continue
		}
		if spelled, isKnown := known[lettersOf(bare)]; isKnown {
			return spelled + phrase[len(bare):], count
		}
	}
	return words[0], 1
}

func lettersOf(text string) string {
	return strings.Map(func(letter rune) rune {
		if isWordRune(letter) {
			return unicode.ToLower(letter)
		}
		return -1
	}, text)
}
