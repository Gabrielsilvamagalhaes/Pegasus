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
	AllowLine(ctx context.Context, id host.ID, login ssh.Target, command string) error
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
	if request.ReturnsTerminal && chosen.Allows(request.Text) {
		return approval.ErrKeptAlready
	}
	_, err = chosen.WithLine(request.Text)
	return err
}

// Keep implements approval.StandingAnswers.
func (a allowlistAnswers) Keep(ctx context.Context, request approval.Request) error {
	login, err := a.loginFor(request)
	if err != nil {
		return err
	}
	return a.hosts.AllowLine(ctx, request.HostID, login, request.Text)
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
