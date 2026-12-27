// Package policy decides which commands of an agent run without asking the
// user. It is pure logic: it sees the text of the command and nothing of the
// host.
//
// The text is what bash or zsh evaluates, and only what is certain to mean the
// same to both is allowed. Everything else is for the user to decide.
//
// Two things about a host cannot be seen from here. An alias, a function or a
// PATH of its shell can give another meaning to an allowed name, and a program
// can differ from the one this package has in mind. The default list keeps to
// names that people alias, if at all, only to change how the output looks. An
// agent can only define such a name with a command the user approved, or while
// the host was automatic, and it lasts until the session ends.
package policy

import (
	"slices"
	"strings"
)

// Level is how much an agent may do on a host without asking.
//
//	level := policy.Allowlist
type Level string

// The levels of a host.
const (
	// ApproveAll asks the user about every command.
	ApproveAll Level = "approve_all"
	// Allowlist asks about every command that is not on the list. It is the
	// default.
	Allowlist Level = "allowlist"
	// Automatic asks about nothing. A root login cannot have it.
	Automatic Level = "automatic"
)

// Policy is what the user chose for a host. The zero value allows nothing.
//
//	chosen := policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
type Policy struct {
	Level Level `json:"level"`
	// Allowlist is kept at every level, and also counts for a root login that is
	// found with the level Automatic.
	Allowlist []Entry `json:"allowlist"`
}

// Allows reports whether the command may run in a session of loginUser without
// asking the user. It is about this exact text. A policy that is not valid
// allows nothing.
//
//	if chosen.Allows("deploy", "ls -la") { call.Decide(mcp.AllowedByPolicy) }
func (p Policy) Allows(loginUser, command string) bool {
	switch {
	case p.Validate() != nil || p.Level == ApproveAll:
		return false
	case p.Level == Automatic && !IsRoot(loginUser):
		return true
	default:
		return p.lists(command)
	}
}

// lists reports whether every stage of the pipeline is on the list.
func (p Policy) lists(command string) bool {
	stages, isPlain := parsePipeline(command)
	if !isPlain {
		return false
	}
	for index, stage := range stages {
		allows := func(entry Entry) bool { return entry.allows(stage, index > 0) }
		if !slices.ContainsFunc(p.Allowlist, allows) {
			return false
		}
	}
	return true
}

// IsRoot reports whether a login name is the one of root. Other accounts with
// the rights of root cannot be told from here.
//
//	policy.IsRoot("root") // true
func IsRoot(loginUser string) bool {
	return strings.EqualFold(strings.TrimSpace(loginUser), "root")
}
