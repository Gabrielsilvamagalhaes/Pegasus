package policy

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// argumentRule is what a command may be called with and still only read. An
// option that is not listed is not allowed, and neither is any long option.
type argumentRule struct {
	// flags are the one-letter options without a value. Digits stand for a
	// count, as in head -5.
	flags string
	// numbers are the one-letter options with a number as value.
	numbers string
	// operands judges what comes after the options. Nil allows none.
	operands func(operands []string) bool
	// isFilter marks a command that reads what is piped into it. It only runs
	// behind a pipe: without one it would take the keys of the user.
	isFilter bool
}

// readOnlyCommands is the default list with the arguments of each command.
// Nothing here writes, runs another program, opens a pager or reads the content
// of a file. Therefore no cat, no grep on a file and no arguments of processes
// (ps -f, ps aux), where secrets are. A command whose options cannot be fenced
// in is left out: find, sed, awk, less, git, ip, journalctl and echo, which in
// zsh prints escape sequences.
//
//   - date sets the clock with -s or an operand without "+".
//   - hostname has no options at all, because some systems take one for the new
//     name.
//   - ss closes connections with -K and writes with -D.
//   - sort writes with -o and runs a program with --compress-program.
//   - systemctl reaches other machines with -H, and most of its verbs page.
//   - uniq writes to its second operand.
var readOnlyCommands = map[Entry]argumentRule{
	"date":      {flags: "uRI", operands: isDateFormat},
	"df":        {flags: "ahHiklPT", operands: anyOperands},
	"du":        {flags: "achkmsSx", numbers: "d", operands: anyOperands},
	"free":      {flags: "bghkmtw"},
	"grep":      {flags: "cEFhHinovwx", numbers: "ABCm", operands: isOnePattern, isFilter: true},
	"head":      {flags: "0123456789", numbers: "cn", isFilter: true},
	"hostname":  {},
	"id":        {flags: "Ggnru", operands: anyOperands},
	"ls":        {flags: "1aAcCdFghHiklLmnopqrRsStuUvxX", operands: anyOperands},
	"ps":        {flags: "Ae"},
	"pwd":       {flags: "LP"},
	"sort":      {flags: "bfghnruV", numbers: "k", isFilter: true},
	"ss":        {flags: "46alnpstux"},
	"systemctl": {operands: isUnitQuestion},
	"tail":      {flags: "0123456789", numbers: "cn", isFilter: true},
	"uname":     {flags: "aimnoprsv"},
	"uniq":      {flags: "cdiu", isFilter: true},
	"uptime":    {flags: "ps"},
	"wc":        {flags: "clLmw", isFilter: true},
	"whoami":    {},
}

// DefaultAllowlist returns the list a host has until the user edits it, sorted.
//
//	chosen := policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
func DefaultAllowlist() []Entry {
	return slices.Sorted(maps.Keys(readOnlyCommands))
}

var (
	optionNumber = regexp.MustCompile(`^[+-]?[0-9]{1,9}$`)
	// dateFormat has no digits, which would ask for padding of any size.
	dateFormat = regexp.MustCompile(`^\+[A-Za-z%:/ .,_-]*$`)
)

// allows judges the arguments of a command, without its name.
func (r argumentRule) allows(arguments []string, isPiped bool) bool {
	if r.isFilter && !isPiped {
		return false
	}
	operands, isKnown := r.skipOptions(arguments)
	if !isKnown || slices.ContainsFunc(operands, isOption) {
		return false
	}
	if r.operands == nil {
		return len(operands) == 0
	}
	return r.operands(operands)
}

// skipOptions returns what comes after the options. An option after an operand
// is left there: programs do not agree on what it is.
func (r argumentRule) skipOptions(arguments []string) (operands []string, isKnown bool) {
	for len(arguments) > 0 && isOption(arguments[0]) {
		takesNext, isKnown := r.readsOptions(arguments[0][1:])
		if !isKnown {
			return nil, false
		}
		arguments = arguments[1:]
		if !takesNext {
			continue
		}
		if len(arguments) == 0 || !optionNumber.MatchString(arguments[0]) {
			return nil, false
		}
		arguments = arguments[1:]
	}
	return arguments, true
}

// readsOptions goes through letters written together, as in -hd1. The value of
// an option is the rest of them, or the next argument when nothing is left.
func (r argumentRule) readsOptions(letters string) (takesNext, isKnown bool) {
	for index, letter := range letters {
		if strings.ContainsRune(r.numbers, letter) {
			value := letters[index+1:]
			return value == "", value == "" || optionNumber.MatchString(value)
		}
		if !strings.ContainsRune(r.flags, letter) {
			return false, false
		}
	}
	return false, letters != ""
}

func isOption(argument string) bool { return strings.HasPrefix(argument, "-") }

func anyOperands([]string) bool { return true }

// isOnePattern refuses a second operand, which is a file.
func isOnePattern(operands []string) bool { return len(operands) == 1 }

func isDateFormat(operands []string) bool {
	return len(operands) == 0 || len(operands) == 1 && dateFormat.MatchString(operands[0])
}

// isUnitQuestion holds for the verbs that answer with one word for each unit.
func isUnitQuestion(operands []string) bool {
	return len(operands) > 1 && (operands[0] == "is-active" || operands[0] == "is-failed")
}
