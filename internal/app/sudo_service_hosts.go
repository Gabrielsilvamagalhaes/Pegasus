package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// outdatedSecrets is the part of vault.HostSecrets this file uses.
type outdatedSecrets interface {
	ForgetOutdated(ctx context.Context, id host.ID) error
}

// hostsWithSecrets is a hostRepository that also takes out of the keyring what a
// host lost with its old login. The database already keeps anybody from using it.
type hostsWithSecrets struct {
	hostRepository
	secrets outdatedSecrets
}

// Update fails when the keyring does, although the host was saved: the user has to
// know that a password is left there, and saving the host again tries again.
func (h hostsWithSecrets) Update(ctx context.Context, id host.ID, details host.Details) (host.Host, error) {
	saved, err := h.hostRepository.Update(ctx, id, details)
	if err != nil {
		return host.Host{}, err
	}
	if err := h.secrets.ForgetOutdated(ctx, id); err != nil {
		return host.Host{}, err
	}
	return saved, nil
}
