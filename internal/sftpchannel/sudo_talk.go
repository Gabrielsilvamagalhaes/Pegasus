package sftpchannel

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// maxSudoText is how much is read while sudo starts. Some servers greet with a long text.
const maxSudoText = 16 << 10

// maxSudoReason is how much of it an error repeats.
const maxSudoReason = 300

// Conditions that callers of OpenAsRoot and RunAsRoot branch on with errors.Is.
var (
	// ErrSudoPasswordNeeded means that sudo asks for a password, and none was given.
	ErrSudoPasswordNeeded = errors.New("sudo asks for a password")
	// ErrSudoRefused means that sudo did not take the password.
	ErrSudoRefused = errors.New("sudo refused the password")
	// ErrSudoNotAllowed means that the user of the session may not run a shell as root.
	ErrSudoNotAllowed = errors.New("the user may not use sudo for this")
)

// SudoFailure means that sudo did not run for another reason, such as not being there.
//
//	if failure, is := errors.AsType[*sftpchannel.SudoFailure](err); is { show(failure.Reason) }
type SudoFailure struct {
	// Reason is the end of what the server said. It never holds the password.
	Reason string
}

// Error names the reason.
//
//	message := failure.Error() // `sudo did not run: "sh: sudo: not found"`
func (f *SudoFailure) Error() string { return fmt.Sprintf("sudo did not run: %q", f.Reason) }

// sudoAnswers are what sudo says no with, in the C locale. sudo-rs has words of its own.
// The first one that matches counts.
var sudoAnswers = []struct {
	words   string
	meaning error
}{
	{"not in the sudoers", ErrSudoNotAllowed},
	{"not allowed to", ErrSudoNotAllowed},
	{"may not run sudo", ErrSudoNotAllowed},
	{"I'm sorry", ErrSudoNotAllowed},
	{"password is required", ErrSudoPasswordNeeded},
	{"authentication is required", ErrSudoPasswordNeeded},
	{"Sorry, try again", ErrSudoRefused},
	{"incorrect password", ErrSudoRefused},
	{"incorrect authentication", ErrSudoRefused},
	{"Authentication failed", ErrSudoRefused},
	{"authentication failure", ErrSudoRefused},
}

// sudoTalk is what is said with sudo until the script it runs is ready.
type sudoTalk struct {
	stream        io.ReadWriteCloser
	ready, prompt rootMark
	missing       []rootMark
}

// become answers sudo once at most: a second question means that it refused the password,
// and each wrong one brings a server closer to locking the account.
func (s sudoTalk) become(password vault.Secret) error {
	isReady, err := s.hearMark()
	if err != nil || isReady {
		return err
	}
	if _, err := io.WriteString(s.stream, string(password)+"\n"); err != nil {
		return fmt.Errorf("answer sudo: %w", err)
	}
	isReady, err = s.hearMark()
	if err == nil && !isReady {
		return ErrSudoRefused
	}
	return err
}

// hearMark reads up to the ready mark or the question of sudo. It reads byte by byte, as
// what follows the ready mark belongs to somebody else.
func (s sudoTalk) hearMark() (isReady bool, err error) {
	heard, next := []byte{}, make([]byte, 1)
	for len(heard) < maxSudoText {
		if _, err := io.ReadFull(s.stream, next); err != nil {
			return false, explainSudoText(string(heard))
		}
		heard = append(heard, next[0])
		switch {
		case bytes.HasSuffix(heard, []byte(s.ready.text())):
			return true, nil
		case bytes.HasSuffix(heard, []byte(s.prompt.text())):
			return false, nil
		case s.isMissing(heard):
			return false, ErrNoSFTP
		}
	}
	return false, explainSudoText(string(heard))
}

func (s sudoTalk) isMissing(heard []byte) bool {
	for _, mark := range s.missing {
		if bytes.HasSuffix(heard, []byte(mark.text())) {
			return true
		}
	}
	return false
}

func explainSudoText(text string) error {
	for _, answer := range sudoAnswers {
		if strings.Contains(text, answer.words) {
			return answer.meaning
		}
	}
	reason := strings.TrimSpace(strings.ToValidUTF8(text, "?"))
	if excess := len(reason) - maxSudoReason; excess > 0 {
		reason = strings.ToValidUTF8(reason[excess:], "")
	}
	return &SudoFailure{Reason: reason}
}
