package policy

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of a list, which is read again for every command.
const (
	MaxEntries = 100
	// maxCommandLength is session.MaxCommandBytes, which a test of package mcp compares:
	// every command that can run can be an entry.
	maxCommandLength = 8 * 1024
)

const entryFormat = "a whole command on one line, or one that starts with a double quote as Pegasus writes it"

// ErrInvalidPolicy means that a policy cannot be saved.
//
//	if errors.Is(err, policy.ErrInvalidPolicy) { keepTheOldOne() }
var ErrInvalidPolicy = errors.New("invalid host policy")

// Entry is one line of an allowlist. The name of a command on the default list
// stands for the arguments that only read. Anything else stands for exactly
// itself, byte for byte, and for no pipeline with it: what feeds a command can be
// a script, and a filter that ends early, such as head, kills what writes to it
// (issue #15). Shell syntax in it is text as any other, and no "*" matches anything.
//
// An entry is one line that can be read. A command that is not, or that would be taken
// for another entry, is written in double quotes with escapes, see entryFor.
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

// entryFor returns the one entry that stands for exactly this command. No two commands
// share one.
func entryFor(command string) Entry {
	entry := Entry(command)
	isLine := command != "" && strings.TrimSpace(command) == command && !strings.HasPrefix(command, `"`) &&
		utf8.ValidString(command) && !strings.ContainsFunc(command, isUnprintable)
	if isLine && !entry.isOnDefaultList() {
		return entry
	}
	return Entry(strconv.Quote(command))
}

// isUnprintable also holds for signs that change the order of reading and for spaces
// that look like others.
func isUnprintable(char rune) bool { return !unicode.IsPrint(char) }

// isValid reports whether the entry is on the default list or the one entryFor returns
// for a command.
func (e Entry) isValid() bool {
	if e.isOnDefaultList() {
		return true
	}
	command := string(e)
	if strings.HasPrefix(command, `"`) {
		unquoted, err := strconv.Unquote(command)
		if err != nil {
			return false
		}
		command = unquoted
	}
	return command != "" && len(command) <= maxCommandLength && entryFor(command) == e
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
		if !entry.isValid() {
			return &Refusal{"policy.invalid_entry", string(entry), entryFormat}
		}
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
//	refusal.FailureParams() // {"value": "\"ls"}
func (r *Refusal) FailureParams() map[string]string {
	return map[string]string{"value": r.value}
}
