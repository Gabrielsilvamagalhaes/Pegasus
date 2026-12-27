package policy

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Limits of a list, which is read again for every command.
const (
	MaxEntries     = 100
	maxEntryLength = 200
)

const entryFormat = "a command name without a path, or a whole command, without quotes or shell syntax, of at most 200 characters"

// ErrInvalidPolicy means that a policy cannot be saved.
//
//	if errors.Is(err, policy.ErrInvalidPolicy) { keepTheOldOne() }
var ErrInvalidPolicy = errors.New("invalid host policy")

// commandName leaves out paths, assignments and the names zsh or bash treat as
// syntax, such as "-" and ".".
var commandName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.+-]*$`)

// Entry is one line of an allowlist. The name of a command on the default list
// stands for the arguments that only read. Anything else stands for exactly
// itself, byte for byte, and for no pipeline with it: what feeds a command can be
// a script, and a filter that ends early, such as head, kills what writes to it
// (issue #15).
//
//	entries := []policy.Entry{"ls", "docker ps"}
type Entry string

// isOnDefaultList reports whether the entry stands for more than itself.
func (e Entry) isOnDefaultList() bool {
	_, isKnown := readOnlyCommands[e]
	return isKnown
}

// allows reports whether an entry of the default list covers one stage of a
// pipeline.
func (e Entry) allows(called stage, isPiped bool) bool {
	rule, isKnown := readOnlyCommands[e]
	if !isKnown || called[0].isQuoted || called[0].text != string(e) {
		return false
	}
	return rule.allows(called.texts()[1:], isPiped)
}

// isPlain reports whether the entry is one command without quotes or syntax.
func (e Entry) isPlain() bool {
	stages, isPlain := parsePipeline(string(e))
	if !isPlain || len(stages) != 1 || len(e) > maxEntryLength {
		return false
	}
	isQuoted := func(written word) bool { return written.isQuoted }
	return !slices.ContainsFunc(stages[0], isQuoted) && commandName.MatchString(stages[0][0].text)
}

// Normalized returns the policy as it is stored: without the spaces around an
// entry, and without empty and repeated ones.
//
//	saved := typed.Normalized()
func (p Policy) Normalized() Policy {
	entries := []Entry{}
	for _, typed := range p.Allowlist {
		entry := Entry(strings.TrimSpace(string(typed)))
		if entry != "" && !slices.Contains(entries, entry) {
			entries = append(entries, entry)
		}
	}
	p.Allowlist = entries
	return p
}

// Validate reports the first thing that cannot be saved, as a *Refusal.
//
//	if err := chosen.Validate(); err != nil { return err }
func (p Policy) Validate() error {
	if p.Level != ApproveAll && p.Level != Allowlist && p.Level != Automatic {
		return &Refusal{"policy.invalid_level", string(p.Level), `"approve_all", "allowlist" or "automatic"`}
	}
	if len(p.Allowlist) > MaxEntries {
		return &Refusal{"policy.too_many_entries", strconv.Itoa(len(p.Allowlist)), fmt.Sprintf("at most %d entries", MaxEntries)}
	}
	for _, entry := range p.Allowlist {
		if !entry.isPlain() {
			return &Refusal{"policy.invalid_entry", string(entry), entryFormat}
		}
	}
	return nil
}

// ValidateFor also refuses Automatic for a login that cannot have it.
//
//	err := policy.Policy{Level: policy.Automatic}.ValidateFor("root") // policy.automatic_unavailable
func (p Policy) ValidateFor(loginUser string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.Level == Automatic && !CanBeAutomatic(loginUser) {
		return &Refusal{"policy.automatic_unavailable", string(p.Level), "another level unless the login user is a common account name other than root"}
	}
	return nil
}

// Refusal is a policy that cannot be saved. It carries a code the interface
// translates and the value that was received.
//
//	var refusal *policy.Refusal
//	if errors.As(err, &refusal) { code := refusal.FailureCode() }
type Refusal struct {
	code     string
	value    string
	expected string
}

// Error names the received value and the expected format. An entry is the text
// of a command, so the message is for the user and not for a log.
//
//	message := refusal.Error()
func (r *Refusal) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", ErrInvalidPolicy, r.value, r.expected)
}

// Unwrap returns ErrInvalidPolicy.
//
//	errors.Is(refusal, policy.ErrInvalidPolicy)
func (r *Refusal) Unwrap() error { return ErrInvalidPolicy }

// FailureCode returns "policy.<code>".
//
//	refusal.FailureCode() // "policy.invalid_entry"
func (r *Refusal) FailureCode() string { return r.code }

// FailureParams returns the received value for the translation.
//
//	refusal.FailureParams() // {"value": "ls; rm"}
func (r *Refusal) FailureParams() map[string]string {
	return map[string]string{"value": r.value}
}
