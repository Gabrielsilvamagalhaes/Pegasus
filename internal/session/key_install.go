package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const (
	codeInstallFailed = "keyauth.install_failed"
	installTimeout    = 20 * time.Second
	installedMark     = "pegasus-key-added"
	// installScript appends $1 to authorized_keys unless it is there, on a line of its
	// own. It is one line without single quotes, for the login shells that are not sh.
	// restorecon is for SELinux, where sshd reads no file with another label.
	installScript = `umask 077; cd || exit; f=.ssh/authorized_keys; mkdir -p .ssh && touch "$f" || exit; ` +
		`if ! grep -qxF -- "$1" "$f"; then ` +
		`if [ -n "$(tail -c 1 "$f")" ]; then echo >> "$f" || exit; fi; printf "%s\n" "$1" >> "$f" || exit; fi; ` +
		`if command -v restorecon > /dev/null; then restorecon -F .ssh "$f"; fi; echo ` + installedMark
)

// KeyInstallError is why a new key does not open the server yet.
//
//	var failure *session.KeyInstallError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type KeyInstallError struct {
	code  string
	cause error
}

// Error says what went wrong.
//
//	message := failure.Error()
func (e *KeyInstallError) Error() string {
	return "the key was not put on the server: " + e.cause.Error()
}

// Unwrap returns the underlying problem.
//
//	errors.Is(failure, ssh.ErrAuthRejected)
func (e *KeyInstallError) Unwrap() error { return e.cause }

// FailureCode returns "keyauth.<code>".
//
//	failure.FailureCode() // "keyauth.install_failed"
func (e *KeyInstallError) FailureCode() string { return e.code }

// FailureParams returns none: the detail has what the server said.
//
//	failure.FailureParams() // nil
func (e *KeyInstallError) FailureParams() map[string]string { return nil }

// KeyInstalls puts new keys on servers, as ssh-copy-id does.
//
//	installs := session.NewKeyInstalls(hosts, trials)
type KeyInstalls struct {
	methods HostAuthentications
	trials  *HostTrials
}

// NewKeyInstalls returns the KeyInstalls that log in as trials do.
//
//	installs := session.NewKeyInstalls(hosts, trials)
func NewKeyInstalls(methods HostAuthentications, trials *HostTrials) *KeyInstalls {
	return &KeyInstalls{methods: methods, trials: trials}
}

// Install adds the public half of the key at path, one that a KeyMaker made, to the
// authorized_keys of the candidate, and then logs in with the key. Until then the
// server is entered with the typed password, or as the host was saved. It fails with
// ErrNoTrialPassword or ErrNoTrialPassphrase when neither is enough.
//
//	err := installs.Install(ctx, "~/.ssh/id_ed25519_web", candidate)
func (k *KeyInstalls) Install(ctx context.Context, path string, candidate HostCandidate) error {
	key, isNew := k.trials.keys.Made.remembered(path)
	if !isNew {
		return &KeyInstallError{codeInstallFailed, fmt.Errorf("%q: expected a key made since Pegasus started", path)}
	}
	if err := k.append(ctx, key.line, candidate); err != nil {
		return err
	}
	candidate.Authentication = host.Authentication{Method: host.KeyAuth, KeyPath: path}
	err := k.trials.Try(ctx, candidate)
	if errors.Is(err, ssh.ErrAuthRejected) {
		return &KeyInstallError{"keyauth.install_refused", err}
	}
	if err == nil {
		slog.Info("key_installed", "host_id", candidate.ID, "path", path)
	}
	return err
}

func (k *KeyInstalls) append(ctx context.Context, line string, candidate HostCandidate) error {
	connection, err := k.enter(ctx, candidate)
	if err != nil {
		return err
	}
	defer func() { _ = connection.Close() }()
	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	output, err := connection.Exec(ctx, fmt.Sprintf("exec sh -c 'exec 2>&1; %s' sh '%s'", installScript, line))
	if err != nil {
		return &KeyInstallError{codeInstallFailed, err}
	}
	// The lines before it may be a greeting of the server.
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if said := lines[len(lines)-1]; said != installedMark {
		return &KeyInstallError{codeInstallFailed, fmt.Errorf("the server said %q", said)}
	}
	return nil
}

// enter logs in without the new key.
func (k *KeyInstalls) enter(ctx context.Context, candidate HostCandidate) (ssh.Connection, error) {
	login := host.Authentication{Method: host.PasswordAuth}
	if candidate.ID != "" && candidate.Password == "" {
		saved, err := k.methods.Authentication(ctx, candidate.ID)
		if err != nil {
			return nil, err
		}
		login = saved
	}
	candidate.Authentication = login
	connection, err := k.trials.logIn(ctx, candidate)
	if errors.Is(err, ssh.ErrAuthRejected) {
		return nil, &KeyInstallError{"keyauth.install_login", err}
	}
	return connection, err
}
