package app

import (
	"context"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Failures of the sudo passwords, translated under errors in
// locales/en/sudo.json. The keyring codes come from package vault.
const (
	codeSudoInvalidPassword ErrorCode = "sudo.invalid_password"
	codeSudoStorage         ErrorCode = "sudo.storage"
)

// maxSudoPassword is as long as a terminal line can be on any system, with room
// for Enter.
const maxSudoPassword = 250

// sudoPrompts is the part of session.AgentSessions this service uses.
type sudoPrompts interface {
	SudoPrompts() []session.SudoPrompt
}

// SudoService is the frontend's access to the saved sudo passwords and to the
// terminals where the user has to type one. No method returns a password: they
// only go in, and savedSudoPasswords is what reads them.
//
//	service := newSudoService(deps, emit)
type SudoService struct {
	passwords *savedSudoPasswords
	prompts   sudoPrompts
	notices   *sudoNotices
}

// HasSudoPassword reports whether a sudo password is saved for the host.
//
//	saved, err := service.HasSudoPassword(ctx, id)
func (s *SudoService) HasSudoPassword(ctx context.Context, id host.ID) (bool, error) {
	saved, err := s.passwords.secrets.Has(ctx, id, host.SudoSecret)
	if err != nil {
		return false, codeError(err, sudoFailureCode)
	}
	return saved, nil
}

// SaveSudoPassword keeps the sudo password of a host in the keyring, replacing the
// one it had. Without a keyring it fails and nothing is written.
//
//	err := service.SaveSudoPassword(ctx, id, typed)
func (s *SudoService) SaveSudoPassword(ctx context.Context, id host.ID, password vault.Secret) error {
	if err := checkSudoPassword(password); err != nil {
		return err
	}
	if err := s.passwords.save(ctx, id, password); err != nil {
		return codeError(err, sudoFailureCode)
	}
	slog.Info("sudo_password_saved", "host_id", id)
	return nil
}

// ForgetSudoPassword removes the saved sudo password of a host.
//
//	err := service.ForgetSudoPassword(ctx, id)
func (s *SudoService) ForgetSudoPassword(ctx context.Context, id host.ID) error {
	if err := s.passwords.secrets.Forget(ctx, id, host.SudoSecret); err != nil {
		return codeError(err, sudoFailureCode)
	}
	slog.Info("sudo_password_forgotten", "host_id", id)
	return nil
}

// ListSudoPrompts returns the terminals where the user has to type the password.
// Changes arrive as "sudo:prompt-changed" events.
//
//	prompts := service.ListSudoPrompts()
func (s *SudoService) ListSudoPrompts() []session.SudoPrompt { return s.prompts.SudoPrompts() }

// ServiceShutdown waits for the notification on its way. Wails calls it.
//
//	err := service.ServiceShutdown()
func (s *SudoService) ServiceShutdown() error {
	s.notices.wait()
	return nil
}

// checkSudoPassword refuses what would not be one line at the prompt. A line end
// in it would type the rest as a command. The error does not repeat the password.
func checkSudoPassword(password vault.Secret) error {
	typed := string(password)
	isLine := typed != "" && len(typed) <= maxSudoPassword && utf8.ValidString(typed) && !strings.ContainsFunc(typed, unicode.IsControl)
	if isLine {
		return nil
	}
	return &CodedError{
		Code: codeSudoInvalidPassword, Detail: "invalid sudo password: expected one line of 1 to 250 bytes without control characters",
	}
}

// sudoFailureCode covers what carries no code of its own: the database.
func sudoFailureCode(error) ErrorCode { return codeSudoStorage }
