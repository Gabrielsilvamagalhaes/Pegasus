package policy

import (
	"path"
	"slices"
	"strings"
)

// starter tells where the command is in the arguments of a program that starts
// one. An option that is not listed can be anything.
type starter struct {
	// flags are the one-letter options without a value, and valued those with one.
	flags, valued string
	// operands is how many words come before the command.
	operands int
	// before cuts off what else can be in front of the command.
	before func(stage) stage
}

// starters are the common ones of argumentRunners, and the words of the shell that
// do the same: their other arguments may be built by the shell.
var starters = map[string]starter{
	"-":         {},
	"builtin":   {},
	"chronic":   {},
	"command":   {flags: "pvV"},
	"env":       {flags: "i0", valued: "uC", before: stage.withoutAssignments},
	"exec":      {flags: "cl", valued: "a"},
	"ionice":    {flags: "t", valued: "cn"},
	"nice":      {valued: "n"},
	"nocorrect": {},
	"noglob":    {},
	"nohup":     {},
	"setsid":    {flags: "cfw"},
	"stdbuf":    {valued: "ioe"},
	// It is a word of the shell too, which takes a list then.
	"time":    {flags: "pv", valued: "fo", before: stage.called},
	"timeout": {flags: "fpv", valued: "ks", operands: 1},
	"xargs":   {flags: "0prtx", valued: "adEILnPs"},
}

func (r starter) isReadable(name string, arguments stage, depth int) bool {
	run, isKnown := r.skipOptions(arguments)
	if !isKnown || slices.ContainsFunc(arguments[:len(arguments)-len(run)], word.isBuiltWord) {
		return false
	}
	if r.before != nil {
		run = r.before(run)
	}
	options := arguments[:len(arguments)-len(run)]
	switch {
	case len(run) == 0:
		return true
	case name == "xargs" && run.takesCommandFrom(options):
		return false
	case name == "command" && slices.ContainsFunc(options, word.asksForName):
		return true
	default:
		return run.namesCommand(depth)
	}
}

// asksForName holds for the options that make "command" tell what a name is.
func (w word) asksForName() bool { return strings.ContainsAny(w.text, "vV") }

func (r starter) skipOptions(arguments stage) (run stage, isKnown bool) {
	for len(arguments) > 0 && isOption(arguments[0].text) {
		if arguments[0].text == "--" {
			arguments = arguments[1:]
			break
		}
		taken, isKnown := r.wordsOf(arguments[0].text[1:])
		if !isKnown || taken > len(arguments) {
			return nil, false
		}
		arguments = arguments[taken:]
	}
	skipped := min(r.operands, len(arguments))
	return arguments[skipped:], true
}

// wordsOf returns how many words options written together take, with their value.
func (r starter) wordsOf(letters string) (count int, isKnown bool) {
	for index, letter := range letters {
		if strings.ContainsRune(r.valued, letter) {
			if index == len(letters)-1 {
				return 2, true
			}
			return 1, true
		}
		if !strings.ContainsRune(r.flags, letter) {
			return 0, false
		}
	}
	return 1, letters != ""
}

// withoutAssignments stops at a value that bash may cut into more words.
func (s stage) withoutAssignments() stage {
	for len(s) > 0 && assignment.MatchString(s[0].text) && (s[0].isQuoted || !s[0].isBuilt) {
		s = s[1:]
	}
	return s
}

// takesCommandFrom holds when what xargs reads can end up as a command: the program
// runs its arguments, or has the text in it that xargs replaces. Every value of an
// option is taken for that text.
func (s stage) takesCommandFrom(options stage) bool {
	name := strings.ToLower(path.Base(s[0].text))
	if _, isStarter := starters[name]; isStarter || name == "find" || slices.Contains(argumentRunners, name) {
		return true
	}
	return slices.ContainsFunc(options, func(option word) bool {
		replaced := strings.TrimPrefix(option.text, "-I")
		isIn := func(argument word) bool { return replaced != "" && strings.Contains(argument.text, replaced) }
		return isIn(s[0]) || isShell(name) && slices.ContainsFunc(s, isIn)
	})
}
