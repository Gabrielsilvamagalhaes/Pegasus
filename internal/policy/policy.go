// Package policy decides which commands of an agent run without asking the
// user. It is pure logic: it sees the text of the command and nothing of the
// host.
//
// The text is what bash or zsh evaluates, and only what is certain to mean the
// same to both is allowed. Everything else is for the user to decide.
//
// Three things about a host cannot be seen from here. A function or a PATH of
// its shell can give another meaning to an allowed name, a program can differ
// from the one this package has in mind, and an account can have the rights of
// root under another name. The default list keeps to names that people redefine,
// if at all, only to change how the output looks. An agent can only define such
// a name with a command the user approved, or while the host was automatic, and
// it lasts until the session ends. Aliases are up to the shell integration: this
// package takes a word for what it says.
package policy

import (
	"slices"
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
	// Automatic is auto mode, where the user is asked about nothing. Allows still tells
	// what MayHideCommand holds for apart: whoever answers for the user decides that.
	Automatic Level = "automatic"
)

// Policy is what the user chose for a host. The zero value allows nothing.
//
//	chosen := policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
type Policy struct {
	Level Level `json:"level"`
	// Allowlist is kept at every level.
	Allowlist []Entry `json:"allowlist"`
}

// Allows reports whether the command may run without asking the user. It is about this
// exact text. A policy that is not valid allows nothing.
//
//	if chosen.Allows("ls -la") { call.Decide(mcp.AllowedByPolicy) }
func (p Policy) Allows(command string) bool {
	switch {
	case p.Validate() != nil || p.Level == ApproveAll:
		return false
	case p.IsAutomatic() && !MayHideCommand(command):
		return true
	default:
		return p.lists(command)
	}
}

// IsAutomatic reports whether the user wants to be asked about nothing. A policy that is
// not valid is not automatic.
//
//	if chosen.IsAutomatic() { answerForTheUser() }
func (p Policy) IsAutomatic() bool { return p.Level == Automatic && p.Validate() == nil }

// AsksForHidden reports whether the user is asked about a command although the host
// is automatic, because of MayHideCommand. They should read why.
//
//	if chosen.AsksForHidden("$x id") { explainWhy() }
func (p Policy) AsksForHidden(command string) bool {
	return p.IsAutomatic() && MayHideCommand(command) && !p.Allows(command)
}

// lists reports whether the command is a line of the list, or whether every
// stage of the pipeline is on the default list and was not taken off.
func (p Policy) lists(command string) bool {
	if line := Entry(command); !line.isOnDefaultList() && slices.Contains(p.Allowlist, line) {
		return true
	}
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
