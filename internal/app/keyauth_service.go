package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// codeKeyAuthStorage is translated under errors in locales/en/keyauth.json.
// Invalid input and a host that is gone bring their codes from package host.
const codeKeyAuthStorage ErrorCode = "keyauth.storage"

// hostAuthentications is the part of host.Repository this service uses.
type hostAuthentications interface {
	Authentication(ctx context.Context, id host.ID) (host.Authentication, error)
	SetAuthentication(ctx context.Context, id host.ID, authentication host.Authentication) error
}

// KeyAuthService is the frontend's access to how each host authenticates. It
// never reads the key file.
//
//	service := NewKeyAuthService(repository)
type KeyAuthService struct {
	hosts hostAuthentications
}

// NewKeyAuthService returns the service over hosts.
//
//	application.NewService(NewKeyAuthService(deps.hosts))
func NewKeyAuthService(hosts hostAuthentications) *KeyAuthService {
	return &KeyAuthService{hosts: hosts}
}

// HostAuthentication returns how the host authenticates.
//
//	authentication, err := service.HostAuthentication(ctx, id)
func (k *KeyAuthService) HostAuthentication(ctx context.Context, id host.ID) (host.Authentication, error) {
	authentication, err := k.hosts.Authentication(ctx, id)
	if err != nil {
		return host.Authentication{}, codeError(err, keyAuthFailureCode)
	}
	return authentication, nil
}

// SetHostAuthentication saves how the host authenticates.
//
//	err := service.SetHostAuthentication(ctx, id, host.Authentication{Method: host.PasswordAuth})
func (k *KeyAuthService) SetHostAuthentication(
	ctx context.Context, id host.ID, authentication host.Authentication,
) error {
	if err := k.hosts.SetAuthentication(ctx, id, authentication); err != nil {
		return codeError(err, keyAuthFailureCode)
	}
	return nil
}

// keyAuthFailureCode covers what carries no code of its own: the database.
func keyAuthFailureCode(error) ErrorCode { return codeKeyAuthStorage }
