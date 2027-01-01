package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// hostReconnector opens sessions again without asking the user.
// *session.HostReconnections implements it.
type hostReconnector interface {
	Open(ctx context.Context, wanted session.Reconnection) (session.ID, error)
}

// interruptedForwards starts what the end of a session stopped. *ForwardService
// implements it.
type interruptedForwards interface {
	resumeForwards(ctx context.Context, ended session.ID)
}

// LostTab is the tab of a session whose connection was lost.
//
//	lost := LostTab{SessionID: ended, Size: TerminalSize{Columns: 80, Rows: 24}, Directory: "/srv/app"}
type LostTab struct {
	SessionID session.ID   `json:"sessionId"`
	Size      TerminalSize `json:"size"`
	// Directory is where its shell was, or empty when that is not known.
	Directory string `json:"directory"`
}

// ReconnectService opens a session in place of one that was lost. The interface calls
// it while nobody may be at the computer, so only AskAndReconnectHost asks the user.
//
//	service := NewReconnectService(reconnections, registry, agentSessions, dialer, forwards, prompts)
type ReconnectService struct {
	hosts    hostReconnector
	typed    sessionRegistry
	privacy  tabPrivacy
	probe    session.ServerProbe
	forwards interruptedForwards
	prompter session.CredentialPrompter
}

// NewReconnectService returns the service. typed opens the servers that are not saved.
//
//	application.NewService(NewReconnectService(reconnections, registry, agentSessions, dialer, forwards, prompts))
func NewReconnectService(
	hosts hostReconnector, typed sessionRegistry, privacy tabPrivacy,
	probe session.ServerProbe, forwards interruptedForwards, prompter session.CredentialPrompter,
) *ReconnectService {
	return &ReconnectService{
		hosts: hosts, typed: typed, privacy: privacy, probe: probe, forwards: forwards, prompter: prompter,
	}
}

// ReconnectHost opens a session on a saved host in place of a lost one. secret is what
// the user typed after an earlier call failed with "reconnect.credential_needed", and
// is empty otherwise. It is not saved.
//
//	id, err := service.ReconnectHost(ctx, hostID, lost, "")
func (r *ReconnectService) ReconnectHost(
	ctx context.Context, id host.ID, lost LostTab, secret vault.Secret,
) (session.ID, error) {
	return r.openHost(ctx, lost, session.Reconnection{HostID: id, Secret: secret})
}

// AskAndReconnectHost is ReconnectHost for a user who pressed a button: it asks through
// "credentials:asked" for a password that is missing or refused, as OpenSavedHost does.
//
//	id, err := service.AskAndReconnectHost(ctx, hostID, lost)
func (r *ReconnectService) AskAndReconnectHost(ctx context.Context, id host.ID, lost LostTab) (session.ID, error) {
	return r.openHost(ctx, lost, session.Reconnection{HostID: id, Prompter: r.prompter})
}

func (r *ReconnectService) openHost(
	ctx context.Context, lost LostTab, wanted session.Reconnection,
) (session.ID, error) {
	wanted.Lost, wanted.Private = lost.SessionID, r.privacy.IsKeptPrivate(lost.SessionID)
	wanted.Size, wanted.Directory = ssh.WindowSize(lost.Size), lost.Directory
	opened, err := r.hosts.Open(ctx, wanted)
	return r.takePlace(ctx, lost, opened, wanted.Private, err)
}

// ReconnectTyped is ReconnectHost for a server that is not saved.
//
//	id, err := service.ReconnectTyped(ctx, login, lost)
func (r *ReconnectService) ReconnectTyped(ctx context.Context, login PasswordLogin, lost LostTab) (session.ID, error) {
	isPrivate := r.privacy.IsKeptPrivate(lost.SessionID)
	request := typedRequest(login)
	request.Size, request.Directory = ssh.WindowSize(lost.Size), lost.Directory
	origin := session.Origin{
		Label: login.Label, Opener: session.OpenerUser, Private: isPrivate, Replaces: lost.SessionID,
	}
	opened, err := r.typed.Open(ctx, origin, request)
	return r.takePlace(ctx, lost, opened, isPrivate, err)
}

// CheckServer fails with "terminal.unreachable" while nothing answers at an address. It
// logs in to nothing.
//
//	err := service.CheckServer(ctx, "203.0.113.7", 22)
func (r *ReconnectService) CheckServer(ctx context.Context, address string, port int) error {
	if err := r.probe.Reach(ctx, ssh.Endpoint{Address: address, Port: port}); err != nil {
		return codeError(err, terminalFailureCode)
	}
	return nil
}

// takePlace gives the new session what the lost one had.
func (r *ReconnectService) takePlace(
	ctx context.Context, lost LostTab, opened session.ID, isPrivate bool, err error,
) (session.ID, error) {
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	if isPrivate {
		r.privacy.KeepPrivacy(opened)
	}
	r.forwards.resumeForwards(ctx, lost.SessionID)
	return opened, nil
}
