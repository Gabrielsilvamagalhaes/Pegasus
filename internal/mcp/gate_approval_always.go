package mcp

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// HostAllowlists adds single lines to the allowlist of a host, for a session
// with that login. *host.Repository implements it.
//
//	var hosts mcp.HostAllowlists = host.NewRepository(database)
type HostAllowlists interface {
	SessionPolicies
	AllowLine(ctx context.Context, id host.ID, login ssh.Target, command string) (isNew bool, err error)
	DisallowLine(ctx context.Context, id host.ID, login ssh.Target, command string) error
}

type allowlistAnswers struct {
	logins SessionLogins
	hosts  HostAllowlists
}

// NewAllowlistAnswers keeps the approval of a command as one line of the
// allowlist of its host, which the policy gate reads for every call and the user
// sees and edits in the settings of the host.
//
//	approvals.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(registry, hosts))
func NewAllowlistAnswers(logins SessionLogins, hosts HostAllowlists) approval.StandingAnswers {
	return allowlistAnswers{logins: logins, hosts: hosts}
}

// Check implements approval.StandingAnswers.
func (a allowlistAnswers) Check(ctx context.Context, request approval.Request) error {
	login, err := a.loginFor(request)
	if err != nil {
		return err
	}
	chosen, err := a.hosts.SessionPolicy(ctx, request.HostID, login)
	if err != nil {
		return err
	}
	_, err = chosen.WithLine(login.User, request.Text)
	return err
}

// Keep implements approval.StandingAnswers.
func (a allowlistAnswers) Keep(ctx context.Context, request approval.Request) (func(context.Context) error, error) {
	login, err := a.loginFor(request)
	if err != nil {
		return nil, err
	}
	isNew, err := a.hosts.AllowLine(ctx, request.HostID, login, request.Text)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) error {
		if !isNew {
			return nil
		}
		return a.hosts.DisallowLine(ctx, request.HostID, login, request.Text)
	}, nil
}

// loginFor returns the login of the session and not that of the host, which may
// have been edited since.
func (a allowlistAnswers) loginFor(request approval.Request) (ssh.Target, error) {
	login, isLive := loginOf(a.logins, request.SessionID)
	if !isLive {
		return ssh.Target{}, fmt.Errorf("login of session %q: %w", request.SessionID, session.ErrUnknownSession)
	}
	return login, nil
}
