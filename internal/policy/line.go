package policy

import (
	"fmt"
	"slices"
)

// WithLine returns the policy with one more entry, which allows exactly this
// command, byte for byte, and nothing else. It returns the policy as it is when
// that allows the command already. Any command that can run can be one, also one that
// MayVary: the user decides, and is told. A refusal is a *Refusal that does not repeat
// the command: an agent chose every byte.
//
//	extended, err := chosen.WithLine("systemctl restart nginx")
func (p Policy) WithLine(command string) (Policy, error) {
	if p.Level == ApproveAll {
		return Policy{}, lineRefusal("policy.line_without_effect", command, "a host that does not ask about every command")
	}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	if p.Allows(command) {
		return p, nil
	}
	if command == "" || len(command) > maxCommandLength {
		return Policy{}, lineRefusal("policy.line_too_long", command, fmt.Sprintf("1 to %d bytes", maxCommandLength))
	}
	p.Allowlist = append(slices.Clone(p.Allowlist), entryFor(command))
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// MayVary reports whether a command can do something else each time it runs, without a
// file having changed, or change what a later one means. The user should know before
// they allow it for good. When in doubt it does.
//
//	policy.MayVary("bash -c \"$NEXT\"") // true
//	policy.MayVary("docker ps -a; df -h /") // false
func MayVary(command string) bool {
	if MayHideCommand(command) || InvokesOtherUser(command) {
		return true
	}
	stages, isRead := readShellLine(command)
	return !isRead || slices.ContainsFunc(stages, func(written stage) bool {
		called := written.called()
		return len(called) == 0 || runsOtherText(called.texts())
	})
}

func lineRefusal(code, command, expected string) *Refusal {
	return &Refusal{code: code, value: fmt.Sprintf("a command of %d bytes", len(command)), expected: expected}
}
