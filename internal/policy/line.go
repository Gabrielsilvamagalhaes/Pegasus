package policy

import (
	"fmt"
	"slices"
	"strings"
)

// WithLine returns the policy with one more entry, which allows exactly this
// command, byte for byte, and nothing else. It returns the policy as it is when
// that allows the command already. A command that no entry can stand for fails
// with a *Refusal that does not repeat it: an agent chose every byte.
//
//	extended, err := chosen.WithLine("deploy", "systemctl restart nginx")
func (p Policy) WithLine(loginUser, command string) (Policy, error) {
	if p.Level == ApproveAll {
		return Policy{}, lineRefusal("policy.line_without_effect", command, "a host that does not ask about every command")
	}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	if p.Allows(loginUser, command) {
		return p, nil
	}
	if err := checkLine(command); err != nil {
		return Policy{}, err
	}
	p.Allowlist = append(slices.Clone(p.Allowlist), Entry(command))
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// checkLine refuses what would be stored as another line, or allow more than
// itself.
func checkLine(command string) error {
	switch line := Entry(command); {
	case len(command) > maxEntryLength:
		return lineRefusal("policy.line_too_long", command, fmt.Sprintf("at most %d characters", maxEntryLength))
	case !line.isPlain() || strings.TrimSpace(command) != command:
		return lineRefusal("policy.line_not_plain", command, entryFormat)
	case line.isOnDefaultList():
		return lineRefusal("policy.line_stands_for_more", command, "a command that is not a name of the default list")
	case line.runsOtherText():
		return lineRefusal("policy.line_runs_other_text", command, "a program, not a word of the shell, a shell without a script or a change of user")
	default:
		return nil
	}
}

func lineRefusal(code, command, expected string) *Refusal {
	return &Refusal{code: code, value: fmt.Sprintf("a command of %d bytes", len(command)), expected: expected}
}
