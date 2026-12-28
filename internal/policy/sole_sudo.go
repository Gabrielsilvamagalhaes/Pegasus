package policy

import (
	"slices"
	"strings"
)

// soleSudoNames are the ways to write sudo in a line that IsSoleSudo takes.
var soleSudoNames = []string{"sudo", "/usr/bin/sudo"}

// soleSudoOptions are the options that leave alone where sudo reads the password, how
// it asks for it and how long it lives. -s is not one: it runs $SHELL, which the
// account sets.
var soleSudoOptions = starter{flags: "EHPik", valued: "gu"}

// IsSoleSudo reports whether the line is one plain call of sudo and nothing else: sudo,
// options that do not change where it reads the password, a program, and arguments that
// say what they are. Only then does nothing but that sudo, or the shell once it is gone,
// read what is typed at its prompt. In "sudo id; read x" the second command could
// (issue #21).
//
// Everything parsePipeline does not know makes it false, also what is harmless, such as
// an "=" in an argument without quotes.
//
//	policy.IsSoleSudo("sudo -u www-data ls '/srv/my app'") // true
//	policy.IsSoleSudo("sudo apt update && sudo apt upgrade") // false
func IsSoleSudo(command string) bool {
	stages, isPlain := parsePipeline(command)
	if !isPlain || len(stages) != 1 {
		return false
	}
	name, arguments := stages[0][0], stages[0][1:]
	if !name.isName() || !slices.Contains(soleSudoNames, name.text) {
		return false
	}
	run, isKnown := soleSudoOptions.skipOptions(arguments)
	// A word with an "=" in front of the program is a variable to sudo.
	return isKnown && len(run) > 0 && run[0].text != "" && !strings.Contains(run[0].text, "=")
}
