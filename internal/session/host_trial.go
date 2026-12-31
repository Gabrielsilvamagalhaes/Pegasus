package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// ErrNoTrialPassword means that a trial has no password to log in with: none was
// typed, and none is saved for this login.
//
//	if errors.Is(err, session.ErrNoTrialPassword) { /* ask for one in the form */ }
var ErrNoTrialPassword = errors.New("no password was typed or saved for this login")

// ErrNoTrialPassphrase means that the key of a trial is locked, and no passphrase
// is saved for it.
//
//	if errors.Is(err, session.ErrNoTrialPassphrase) { /* it is asked for on connecting */ }
var ErrNoTrialPassphrase = errors.New("the private key needs a passphrase and none is saved")

// HostCandidate is a host as a form has it, maybe before it was ever saved.
//
//	candidate := session.HostCandidate{Address: "203.0.113.7", Port: 22, User: "deploy", Password: typed}
type HostCandidate struct {
	// ID is empty for a host that was not saved yet.
	ID             host.ID             `json:"id"`
	Address        string              `json:"address"`
	Port           int                 `json:"port"`
	User           string              `json:"user"`
	Authentication host.Authentication `json:"authentication"`
	// Password is what was typed. Empty means the saved one.
	Password vault.Secret `json:"password"`
}

func (c HostCandidate) target() ssh.Target {
	endpoint := ssh.Endpoint{Address: strings.TrimSpace(c.Address), Port: c.Port}
	return ssh.Target{Endpoint: endpoint, User: strings.TrimSpace(c.User)}
}

// HostTrials tells whether a host would let the user in. A trial saves nothing
// about the host and opens no session: it logs in and leaves.
//
//	err := session.NewHostTrials(dialer, hosts, keys, secrets).Try(ctx, candidate)
type HostTrials struct {
	dialer  SSHDialer
	hosts   SavedHosts
	keys    KeySources
	secrets HostSecrets
}

// KeySources is where the keys of a trial come from.
//
//	keys := session.KeySources{Files: session.NewDiskKeyFiles(), Held: held, Made: maker}
type KeySources struct {
	Files KeyFiles
	Held  UserAgent
	// Made knows the passphrases of the keys that no host was saved with yet.
	Made *KeyMaker
}

// NewHostTrials returns the HostTrials that log in through dialer.
//
//	trials := session.NewHostTrials(dialer, hosts, session.KeySources{Files: files, Held: held, Made: maker}, secrets)
func NewHostTrials(dialer SSHDialer, hosts SavedHosts, keys KeySources, secrets HostSecrets) *HostTrials {
	return &HostTrials{dialer: dialer, hosts: hosts, keys: keys, secrets: secrets}
}

// Try logs in as the candidate says and disconnects. It offers one credential and
// asks for none. An unknown host key is still up to the verifier of the dialer.
//
//	if err := trials.Try(ctx, candidate); err == nil { /* the host works */ }
func (h *HostTrials) Try(ctx context.Context, candidate HostCandidate) error {
	connection, err := h.logIn(ctx, candidate)
	if err != nil {
		return err
	}
	if err := connection.Close(); err != nil {
		slog.Warn("host_trial_not_closed", "error", err.Error())
	}
	return nil
}

func (h *HostTrials) logIn(ctx context.Context, candidate HostCandidate) (ssh.Connection, error) {
	target := candidate.target()
	if err := target.Validate(); err != nil {
		return nil, err
	}
	credential, err := h.credentialOf(ctx, candidate)
	if err != nil {
		return nil, err
	}
	connection, err := h.dialer.Dial(ctx, target, credential)
	if errors.Is(err, ssh.ErrAuthRejected) {
		return nil, rejectedLogin(candidate.Authentication, credential, err)
	}
	return connection, err
}

// rejectedLogin names the key that the server refused, if it was one.
func rejectedLogin(login host.Authentication, offered ssh.Credential, rejection error) error {
	if login.Method == host.KeyAuth {
		return &KeyError{code: "keyauth.rejected", path: login.KeyPath, cause: rejection}
	}
	if held, isHeld := offered.(ssh.HeldKeys); isHeld {
		return heldKeysRefused(login, held, rejection)
	}
	return rejection
}

func (h *HostTrials) credentialOf(ctx context.Context, candidate HostCandidate) (ssh.Credential, error) {
	switch candidate.Authentication.Method {
	case host.KeyAuth:
		return h.keyOf(ctx, candidate)
	case host.UserAgentAuth:
		return heldKeysOf(ctx, h.keys.Held, candidate.Authentication)
	}
	if candidate.Password != "" {
		return ssh.Password(candidate.Password), nil
	}
	saved, err := h.savedSecret(ctx, candidate, host.PasswordSecret)
	if errors.Is(err, vault.ErrNotFound) {
		return nil, fmt.Errorf("%w: %s", ErrNoTrialPassword, candidate.target().Endpoint)
	}
	return ssh.Password(saved), err
}

func (h *HostTrials) keyOf(ctx context.Context, candidate HostCandidate) (ssh.Credential, error) {
	if err := candidate.Authentication.Validate(); err != nil {
		return nil, err
	}
	path := candidate.Authentication.KeyPath
	content, err := h.keys.Files.ReadKey(path)
	if err != nil {
		return nil, readFailure(path, err)
	}
	key, err := ssh.ParsePrivateKey(content, nil)
	if errors.Is(err, ssh.ErrPassphraseRequired) {
		return h.unlockedKey(ctx, candidate, content)
	}
	if err != nil {
		return nil, parseFailure(path, err)
	}
	return key, nil
}

func (h *HostTrials) unlockedKey(ctx context.Context, candidate HostCandidate, content []byte) (ssh.Credential, error) {
	path := candidate.Authentication.KeyPath
	passphrase, err := h.passphraseOf(ctx, candidate)
	if errors.Is(err, vault.ErrNotFound) {
		return nil, fmt.Errorf("%w: %q", ErrNoTrialPassphrase, path)
	}
	if err != nil {
		return nil, err
	}
	key, err := ssh.ParsePrivateKey(content, []byte(passphrase))
	if err != nil {
		return nil, parseFailure(path, err)
	}
	return key, nil
}

// passphraseOf prefers the one of a key that was just made.
func (h *HostTrials) passphraseOf(ctx context.Context, candidate HostCandidate) (vault.Secret, error) {
	if made, isNew := h.keys.Made.remembered(candidate.Authentication.KeyPath); isNew {
		return made.passphrase, nil
	}
	return h.savedSecret(ctx, candidate, host.PassphraseSecret)
}

// savedSecret reads a secret of the saved host, but only for the login it was
// saved for. A form that points the host elsewhere must not send it there.
func (h *HostTrials) savedSecret(
	ctx context.Context, candidate HostCandidate, kind host.SecretKind,
) (vault.Secret, error) {
	saved, err := h.hosts.List(ctx)
	if err != nil {
		return "", fmt.Errorf("find host %q: %w", candidate.ID, err)
	}
	target := candidate.target()
	isSameLogin := slices.ContainsFunc(saved, func(known host.Host) bool {
		login := HostCandidate{Address: known.Address, Port: known.Port, User: known.User}
		return known.ID == candidate.ID && login.target() == target
	})
	if !isSameLogin {
		return "", vault.ErrNotFound
	}
	return h.secrets.Read(ctx, candidate.ID, kind)
}
