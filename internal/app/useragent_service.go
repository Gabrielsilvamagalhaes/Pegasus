package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failure codes of ssh-agent, translated under errors in locales/en/keyauth.json. The
// others come with the connection that failed.
const (
	codeUserAgentMissing ErrorCode = "keyauth.agent_missing"
	codeHeldKeyUnsigned  ErrorCode = "keyauth.agent_unsigned"
)

// heldKeys is the part of ssh.UserAgent this service uses.
type heldKeys interface {
	Keys(ctx context.Context) ([]ssh.HeldKey, error)
}

// UserAgentService shows the keys that ssh-agent holds. It is not about the agent that
// works on hosts.
//
//	service := NewUserAgentService(deps.userAgent, deps.signing)
type UserAgentService struct {
	held    heldKeys
	signing *signingNotice
}

// NewUserAgentService returns the service over the ssh-agent of the user.
//
//	application.NewService(NewUserAgentService(deps.userAgent, deps.signing))
func NewUserAgentService(held heldKeys, signing *signingNotice) *UserAgentService {
	return &UserAgentService{held: held, signing: signing}
}

// HeldKeys lists what ssh-agent holds now, in its order.
//
//	keys, err := service.HeldKeys(ctx)
func (u *UserAgentService) HeldKeys(ctx context.Context) ([]ssh.HeldKey, error) {
	keys, err := u.held.Keys(ctx)
	if err != nil {
		return nil, codeError(err, func(error) ErrorCode { return codeUserAgentMissing })
	}
	return keys, nil
}

// CancelSigning stops the connections that wait for ssh-agent.
//
//	service.CancelSigning()
func (u *UserAgentService) CancelSigning() { u.signing.cancelAll() }
