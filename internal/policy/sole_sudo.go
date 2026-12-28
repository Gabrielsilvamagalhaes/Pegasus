package policy

import (
	"regexp"
	"slices"
)

// soleSudoNames are the ways to write sudo in a line that IsSoleSudo takes.
var soleSudoNames = []string{"sudo", "/usr/bin/sudo"}

// soleSudoOptions are the options that leave alone where sudo reads the password, how
// it asks for it and how long it lives. -s is not one: it runs $SHELL, which the
// account sets.
var soleSudoOptions = starter{flags: "EHPik", valued: "gu"}

// plainProgram matches a name or a path that says by itself which file it is. Others mean
// something to a shell or to sudo, such as the job "%1" and the variable "A=1".
var plainProgram = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

// IsSoleSudo reports whether the line is one plain call of sudo and nothing else: sudo,
// options that do not change where it reads the password, a program that plainProgram
// matches, and arguments that say what they are. Only then does nothing but that sudo, or the shell once it is gone,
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
	return isKnown && len(run) > 0 && plainProgram.MatchString(run[0].text)
}
