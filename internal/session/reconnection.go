package session

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Reconnection describes the session that takes the place of one that was lost.
//
//	wanted := session.Reconnection{HostID: saved.ID, Size: size, Directory: "/srv/app"}
type Reconnection struct {
	HostID host.ID
	// Lost is the session that ended.
	Lost ID
	// Private keeps the session from every agent, as the lost one was.
	Private bool
	Size    ssh.WindowSize
	// Directory is where the lost shell was, or empty, see OpenRequest.
	Directory string
	// Secret is what the user typed for a credential that is not saved, or empty.
	Secret vault.Secret
	// Prompter is who to ask for a credential that is missing or refused, once the user
	// pressed a button for this. It is nil while nobody may be at the computer.
	Prompter CredentialPrompter
}

// ServerProbe tells whether a server answers, without logging in. *ssh.Dialer
// implements it.
//
//	var probe session.ServerProbe = ssh.NewDialer(network, verifier)
type ServerProbe interface {
	// Reach fails with ssh.ErrUnreachable when nothing answers.
	Reach(ctx context.Context, server ssh.Endpoint) error
}

// CredentialNeededError means that only the user can log in to the server, which
// answers. It carries the code the interface translates.
//
//	var needed *session.CredentialNeededError
//	if errors.As(err, &needed) { askFor(needed.FailureParams()["kind"]) }
type CredentialNeededError struct {
	kind host.SecretKind
	user string
}

// Error says what is missing.
//
//	message := needed.Error()
func (e *CredentialNeededError) Error() string {
	return fmt.Sprintf("no saved %s for %q: expected one, or one typed by the user", e.kind, e.user)
}

// Unwrap makes it an ErrCredentialNotGiven.
//
//	errors.Is(needed, session.ErrCredentialNotGiven) // true
func (e *CredentialNeededError) Unwrap() error { return ErrCredentialNotGiven }

// FailureCode is the code of the translated message.
//
//	code := needed.FailureCode()
func (e *CredentialNeededError) FailureCode() string { return "reconnect.credential_needed" }

// FailureParams are the values of the translated message.
//
//	params := needed.FailureParams()
func (e *CredentialNeededError) FailureParams() map[string]string {
	return map[string]string{"kind": string(e.kind), "user": e.user}
}

// HostReconnections opens sessions again on saved hosts while nobody may be at the
// computer: without a Prompter it asks nobody, and offers a refused password only once.
//
//	id, err := reconnections.Open(ctx, session.Reconnection{HostID: lost.HostID, Size: size})
type HostReconnections struct {
	sessions *HostSessions
	sources  func(CredentialPrompter) HostSources
	probe    ServerProbe
}

// NewHostReconnections returns the HostReconnections that opens as sessions does, with
// the credentials that sources builds around a prompter of its own.
//
//	reconnections := session.NewHostReconnections(hostSessions, sourcesWith, dialer)
func NewHostReconnections(
	sessions *HostSessions, sources func(CredentialPrompter) HostSources, probe ServerProbe,
) *HostReconnections {
	return &HostReconnections{sessions: sessions, sources: sources, probe: probe}
}

// Open opens the session as HostSessions.Open does for the user. It fails with a
// *CredentialNeededError when the server answers and the credential is not saved.
//
//	id, err := reconnections.Open(ctx, wanted)
func (h *HostReconnections) Open(ctx context.Context, wanted Reconnection) (ID, error) {
	prompter := wanted.Prompter
	if prompter == nil {
		prompter = &quietPrompter{typed: wanted.Secret, probe: h.probe}
	}
	opener := *h.sessions
	opener.sources = h.sources(prompter)
	origin := Origin{Opener: OpenerUser, Private: wanted.Private, Replaces: wanted.Lost}
	return opener.open(ctx, wanted.HostID, origin, OpenRequest{Size: wanted.Size, Directory: wanted.Directory})
}

// quietPrompter answers in place of the user, with what they typed before.
type quietPrompter struct {
	typed vault.Secret
	probe ServerProbe
}

// AskCredential implements CredentialPrompter.
func (q *quietPrompter) AskCredential(ctx context.Context, question CredentialQuestion) (CredentialAnswer, error) {
	if question.Kind == host.PasswordSecret && question.Reason == ReasonRejected {
		return CredentialAnswer{}, ErrNoMoreCredentials
	}
	if q.typed != "" {
		return CredentialAnswer{Secret: q.typed}, nil
	}
	// The credential is asked for before the first connection, and a user who types it
	// for a server that is still away would type it for nothing.
	if err := q.probe.Reach(ctx, ssh.Endpoint{Address: question.Address, Port: question.Port}); err != nil {
		return CredentialAnswer{}, err
	}
	return CredentialAnswer{}, &CredentialNeededError{kind: question.Kind, user: question.User}
}

// CredentialNotSaved implements CredentialPrompter. Nothing is saved here.
func (q *quietPrompter) CredentialNotSaved(CredentialQuestion, error) {}
