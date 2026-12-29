package sshconfig

import (
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// condition is one Host line: its patterns. A nil one applies to no host.
type condition []string

// scope holds the conditions a directive stands under. There are several when a
// file is included below a Host line, and all of them have to apply.
type scope []condition

// under returns the scope with one more condition, without touching s, which
// the directives before keep.
func (s scope) under(added condition) scope { return append(slices.Clip(s), added) }

func (s scope) appliesTo(alias string) bool {
	return !slices.ContainsFunc(s, func(c condition) bool { return !c.appliesTo(alias) })
}

// appliesTo follows ssh_config(5): a pattern excluded with "!" wins over the
// others, and does not match anything by itself.
func (c condition) appliesTo(alias string) bool {
	applies := false
	for _, pattern := range c {
		pattern, excluded := strings.CutPrefix(pattern, "!")
		if !ssh.MatchesHostPattern(pattern, alias) {
			continue
		}
		if excluded {
			return false
		}
		applies = true
	}
	return applies
}

// aliases returns the names a user can type after "ssh": the patterns that stand
// for one host.
func (c condition) aliases() []string {
	return slices.DeleteFunc(slices.Clone(c), func(pattern string) bool {
		return pattern == "" || strings.ContainsAny(pattern, "*?!")
	})
}
