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
	"regexp"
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
	// Automatic asks about nothing but what MayHideCommand holds for. Only a login
	// that CanBeAutomatic has it.
	Automatic Level = "automatic"
)

// Policy is what the user chose for a host. The zero value allows nothing.
//
//	chosen := policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
type Policy struct {
	Level Level `json:"level"`
	// Allowlist is kept at every level, and also counts for a login that is found
	// with the level Automatic and cannot have it.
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
	case p.isAutomaticFor(loginUser) && !MayHideCommand(command):
		return true
	default:
		return p.lists(command)
	}
}

func (p Policy) isAutomaticFor(loginUser string) bool {
	return p.Level == Automatic && CanBeAutomatic(loginUser)
}

// AsksForHidden reports whether the user is asked about a command although the host
// is automatic, because of MayHideCommand. They should read why.
//
//	if chosen.AsksForHidden("deploy", "$x id") { explainWhy() }
func (p Policy) AsksForHidden(loginUser, command string) bool {
	return p.isAutomaticFor(loginUser) && MayHideCommand(command) && !p.Allows(loginUser, command)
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

// accountName is the form of a common account. SQLite repeats it in
// 0014_policy.sql.
var accountName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// CanBeAutomatic reports whether a login may have the level Automatic: a common
// account name other than root. It takes no other form, because sshd cuts
// "root:x" at the colon and Debian's also "root/x" at the slash, and both log
// in as root. An account with the rights of root and another name (uid 0)
// cannot be told from here.
//
//	policy.CanBeAutomatic("deploy") // true
//	policy.CanBeAutomatic("root:x") // false
func CanBeAutomatic(loginUser string) bool {
	return accountName.MatchString(loginUser) && !strings.EqualFold(loginUser, "root")
}
