package app

import (
	"context"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// sudoSecrets is the part of vault.HostSecrets the sudo passwords need.
type sudoSecrets interface {
	savedPasswords
	Read(ctx context.Context, id host.ID, kind host.SecretKind) (vault.Secret, error)
}

// loginChecker is the part of host.Repository the sudo passwords need.
type loginChecker interface {
	CheckLogin(ctx context.Context, id host.ID, login ssh.Target) error
}

// savedSudoPasswords is the session.SudoPasswords over the keyring. It is no
// service of Wails, because the frontend must have no way to a password.
//
// A password that sudo refused is not given out again until the user saves one:
// trying it for each command could lock the account.
type savedSudoPasswords struct {
	secrets sudoSecrets
	hosts   loginChecker

	mutex   sync.Mutex
	refused map[host.ID]bool
}

func newSavedSudoPasswords(secrets sudoSecrets, hosts loginChecker) *savedSudoPasswords {
	return &savedSudoPasswords{secrets: secrets, hosts: hosts, refused: map[host.ID]bool{}}
}

// SudoPassword implements session.SudoPasswords. It looks at the login of the host
// after it read the password, so that one saved for a new login meanwhile does not
// go to a session of the old one.
func (s *savedSudoPasswords) SudoPassword(ctx context.Context, id host.ID, login ssh.Target) (vault.Secret, error) {
	isSaved, err := s.secrets.Has(ctx, id, host.SudoSecret)
	if err != nil {
		return "", err
	}
	if !isSaved {
		return "", vault.ErrNotFound
	}
	if s.wasRefused(id) {
		return "", session.ErrSudoPasswordRefused
	}
	password, err := s.secrets.Read(ctx, id, host.SudoSecret)
	if err != nil {
		return "", err
	}
	if err := s.hosts.CheckLogin(ctx, id, login); err != nil {
		return "", err
	}
	return password, nil
}

// NoteRefused implements session.SudoPasswords.
func (s *savedSudoPasswords) NoteRefused(id host.ID) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.refused[id] = true
}

func (s *savedSudoPasswords) wasRefused(id host.ID) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.refused[id]
}

func (s *savedSudoPasswords) save(ctx context.Context, id host.ID, password vault.Secret) error {
	if err := s.secrets.Save(ctx, id, host.SudoSecret, password); err != nil {
		return err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.refused, id)
	return nil
}
