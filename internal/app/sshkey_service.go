package app

import (
	"context"
	"errors"
	"os"
	"os/user"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const (
	codeKeyInstallUnknown  ErrorCode = "keyauth.install_failed"
	codeKeyInstallPassword ErrorCode = "keyauth.install_password"
	codePassphraseNotKept  ErrorCode = "keyauth.passphrase_unsaved"
	codeNewKeyFailure      ErrorCode = "keyauth.not_made"
	unknownComputer                  = "pegasus"
)

// sshKeyMaker is the part of session.KeyMaker this service uses.
type sshKeyMaker interface {
	Make(wish session.KeyWish) (session.MadeKey, error)
}

// keyInstalls is the part of session.KeyInstalls this service uses.
type keyInstalls interface {
	Install(ctx context.Context, path string, candidate session.HostCandidate) error
}

// SSHKeyService makes key pairs and puts them on servers. The frontend gets the public
// half and the path, never the private one.
//
//	service := NewSSHKeyService(deps.keyMaker, installs)
type SSHKeyService struct {
	maker    sshKeyMaker
	installs keyInstalls
}

// NewSSHKeyService returns the service over maker and installs.
//
//	application.NewService(NewSSHKeyService(deps.keyMaker, installs))
func NewSSHKeyService(maker sshKeyMaker, installs keyInstalls) *SSHKeyService {
	return &SSHKeyService{maker: maker, installs: installs}
}

// DefaultComment is the comment ssh-keygen would give: who made the key, and where.
//
//	service.DefaultComment() // "ana@laptop"
func (*SSHKeyService) DefaultComment() string {
	computer, err := os.Hostname()
	if err != nil {
		computer = unknownComputer
	}
	current, err := user.Current()
	if err != nil {
		return computer
	}
	return current.Username + "@" + computer
}

// GenerateKey makes a key pair in ~/.ssh and never replaces a file.
//
//	made, err := service.GenerateKey(session.KeyWish{Name: "id_web", Kind: ssh.ED25519Key})
func (s *SSHKeyService) GenerateKey(wish session.KeyWish) (session.MadeKey, error) {
	made, err := s.maker.Make(wish)
	if err != nil {
		return session.MadeKey{}, codeError(err, func(error) ErrorCode { return codeNewKeyFailure })
	}
	return made, nil
}

// PutKeyOnHost adds the public half of a key made here to the authorized_keys of the
// candidate, and logs in with it to be sure. Without a login that works it fails with
// "keyauth.install_password", and wants a candidate with a password.
//
//	err := service.PutKeyOnHost(ctx, "~/.ssh/id_web", candidate)
func (s *SSHKeyService) PutKeyOnHost(ctx context.Context, path string, candidate session.HostCandidate) error {
	if err := s.installs.Install(ctx, path, candidate); err != nil {
		return codeError(err, keyInstallFailureCode)
	}
	return nil
}

func keyInstallFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrNoTrialPassword) || errors.Is(err, session.ErrNoTrialPassphrase) {
		return codeKeyInstallPassword
	}
	if code := terminalFailureCode(err); code != codeTerminalFailure {
		return code
	}
	return codeKeyInstallUnknown
}

// hostsWithNewKeys also keeps the passphrase of a key that was made for the host.
type hostsWithNewKeys struct {
	hostAuthentications
	made *session.KeyMaker
}

func (h hostsWithNewKeys) SetAuthentication(ctx context.Context, id host.ID, login host.Authentication) error {
	if err := h.hostAuthentications.SetAuthentication(ctx, id, login); err != nil {
		return err
	}
	if err := h.made.HostSaved(ctx, id, login); err != nil {
		return &CodedError{Code: codePassphraseNotKept, Detail: err.Error()}
	}
	return nil
}
