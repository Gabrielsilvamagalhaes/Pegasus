package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// ErrCredentialNotGiven means the user was asked for a credential and
// cancelled, or never answered.
var ErrCredentialNotGiven = errors.New("no credential was given")

// QuestionReason says why the user is asked for a credential.
//
//	if question.Reason == session.ReasonRejected { warn() }
type QuestionReason string

// Why a credential is asked for.
const (
	// ReasonMissing means the host has no saved credential.
	ReasonMissing QuestionReason = "missing"
	// ReasonRejected means the server refused the previous one.
	ReasonRejected QuestionReason = "rejected"
	// ReasonUnreadable means one is saved, but the keyring did not hand it over.
	ReasonUnreadable QuestionReason = "unreadable"
)

// CredentialQuestion asks the user for a credential of a saved host. It holds
// no secret, so it can cross to the frontend.
//
//	answer, err := prompter.AskCredential(ctx, session.CredentialQuestion{HostID: saved.ID, Attempt: 1})
type CredentialQuestion struct {
	HostID  host.ID         `json:"hostId"`
	Label   string          `json:"label"`
	Address string          `json:"address"`
	Port    int             `json:"port"`
	User    string          `json:"user"`
	Kind    host.SecretKind `json:"kind"`
	// Opener is who wants the session.
	Opener Opener `json:"opener"`
	// Attempt counts the connection attempts from 1, saved credentials included.
	Attempt int            `json:"attempt"`
	Reason  QuestionReason `json:"reason"`
	// Saved is whether an answer to be saved replaces a saved credential.
	Saved bool `json:"saved"`
}

// CredentialAnswer is what the user typed.
//
//	answer := session.CredentialAnswer{Secret: typed, Save: true}
type CredentialAnswer struct {
	Secret vault.Secret
	// Save asks to keep the secret in the keyring once the server accepts it.
	Save bool
}

// CredentialPrompter asks the user. The app layer implements it.
//
//	passwords := session.NewHostPasswords(secrets, prompter)
type CredentialPrompter interface {
	// AskCredential waits for the answer. It fails with ErrCredentialNotGiven
	// when none comes, and returns when ctx ends.
	AskCredential(ctx context.Context, question CredentialQuestion) (CredentialAnswer, error)
	// CredentialNotSaved tells the user why an answer could not be saved.
	CredentialNotSaved(question CredentialQuestion, reason error)
}

// HostSource is the CredentialSource of one connection to a saved host.
//
//	source := passwords.SourceOf(saved, session.OpenerUser)
type HostSource interface {
	CredentialSource
	// Accepted is called once, after the session opened with the last credential.
	Accepted(ctx context.Context)
}

// HostSources chooses how a saved host authenticates. A new way to do it wraps
// another HostSources and falls back to it for the hosts it does not cover.
//
//	var sources session.HostSources = session.NewHostPasswords(secrets, prompter)
type HostSources interface {
	SourceOf(saved host.Host, opener Opener) HostSource
}

// HostSecrets is where saved secrets are. *vault.HostSecrets implements it.
//
//	var secrets session.HostSecrets = vault.NewHostSecrets(refs, vault.NewKeyring())
type HostSecrets interface {
	Read(ctx context.Context, id host.ID, kind host.SecretKind) (vault.Secret, error)
	Save(ctx context.Context, id host.ID, kind host.SecretKind, secret vault.Secret) error
}

// HostPasswords authenticates saved hosts with their saved password, and asks
// the user when there is none or the server refuses it.
//
//	passwords := session.NewHostPasswords(secrets, prompter)
type HostPasswords struct {
	secrets  HostSecrets
	prompter CredentialPrompter
}

// NewHostPasswords returns the HostSources over secrets and prompter.
//
//	sessions := session.NewHostSessions(hosts, registry, session.NewHostPasswords(secrets, prompter))
func NewHostPasswords(secrets HostSecrets, prompter CredentialPrompter) *HostPasswords {
	return &HostPasswords{secrets: secrets, prompter: prompter}
}

// SourceOf implements HostSources.
//
//	source := passwords.SourceOf(saved, session.OpenerAgent)
func (p *HostPasswords) SourceOf(saved host.Host, opener Opener) HostSource {
	question := CredentialQuestion{
		HostID: saved.ID, Label: saved.Name, Address: saved.Address, Port: saved.Port, User: saved.User,
		Kind: host.PasswordSecret, Opener: opener,
	}
	return &hostPassword{HostPasswords: p, question: question}
}

// hostPassword offers the saved password first and what the user types after.
type hostPassword struct {
	*HostPasswords
	// question is the last one asked, or the draft of the first.
	question CredentialQuestion
	answer   CredentialAnswer
}

// Credential implements CredentialSource.
func (h *hostPassword) Credential(ctx context.Context, request CredentialRequest) (ssh.Credential, error) {
	h.question.Attempt, h.question.Reason = request.Attempt, ReasonRejected
	if request.Rejection == nil {
		saved, err := h.secrets.Read(ctx, h.question.HostID, h.question.Kind)
		if err == nil {
			h.question.Saved = true
			return ssh.Password(saved), nil
		}
		h.noteUnread(err)
	}
	answer, err := h.prompter.AskCredential(ctx, h.question)
	if err != nil {
		return nil, err
	}
	h.answer = answer
	return ssh.Password(answer.Secret), nil
}

// noteUnread explains to the user why a saved password was not used.
func (h *hostPassword) noteUnread(err error) {
	if errors.Is(err, vault.ErrNotFound) {
		h.question.Reason = ReasonMissing
		return
	}
	h.question.Reason, h.question.Saved = ReasonUnreadable, true
	slog.Warn("saved_credential_unreadable", "host_id", h.question.HostID, "error", err.Error())
}

// Accepted saves the password if the user asked to. Doing it only now keeps a
// mistyped password from replacing a good one.
func (h *hostPassword) Accepted(ctx context.Context) {
	if !h.answer.Save {
		return
	}
	if err := h.secrets.Save(ctx, h.question.HostID, h.question.Kind, h.answer.Secret); err != nil {
		slog.Warn("credential_not_saved", "host_id", h.question.HostID, "error", err.Error())
		h.prompter.CredentialNotSaved(h.question, err)
		return
	}
	slog.Info("credential_saved", "host_id", h.question.HostID, "kind", h.question.Kind)
}

// SavedHosts lists the saved hosts. *host.Repository implements it.
//
//	var hosts session.SavedHosts = host.NewRepository(database)
type SavedHosts interface {
	List(ctx context.Context) ([]host.Host, error)
}

// HostSessions opens sessions on saved hosts by ID. The caller needs no
// credential: it comes from the keyring or from the user.
//
//	id, err := hostSessions.Open(ctx, saved.ID, session.OpenerAgent, ssh.WindowSize{Columns: 80, Rows: 24})
type HostSessions struct {
	hosts    SavedHosts
	registry *Registry
	sources  HostSources
	// integration is nil when no session gets shell integration.
	integration ShellIntegrationSwitch
}

// NewHostSessions returns the HostSessions that opens through registry.
//
//	hostSessions := session.NewHostSessions(hosts, registry, session.NewHostPasswords(secrets, prompter))
func NewHostSessions(hosts SavedHosts, registry *Registry, sources HostSources) *HostSessions {
	return &HostSessions{hosts: hosts, registry: registry, sources: sources}
}

// Open opens a registered session on a saved host, as Registry.Open does. It
// fails with host.ErrNotFound when the host is gone and ErrCredentialNotGiven
// when the user gives no credential.
//
//	id, err := hostSessions.Open(ctx, hostID, session.OpenerUser, size)
func (h *HostSessions) Open(ctx context.Context, id host.ID, opener Opener, size ssh.WindowSize) (ID, error) {
	return h.open(ctx, id, Origin{Opener: opener}, OpenRequest{Size: size})
}

// OpenPrivate is Open for the user, with a session that no agent can get at any moment.
//
//	id, err := hostSessions.OpenPrivate(ctx, hostID, size)
func (h *HostSessions) OpenPrivate(ctx context.Context, id host.ID, size ssh.WindowSize) (ID, error) {
	return h.open(ctx, id, Origin{Opener: OpenerUser, Private: true}, OpenRequest{Size: size})
}

// LastTab is what a tab of the last time had, for the session that takes its place.
//
//	last := session.LastTab{Directory: "/srv/storefront", Private: true}
type LastTab struct {
	// Directory is empty when it was not known.
	Directory string `json:"directory"`
	// Private keeps the session from every agent, as the user chose for the tab.
	Private bool `json:"private"`
}

// OpenAgain is Open for the user, in a tab that was there when Pegasus last ran.
// Nothing that ran in it starts again.
//
//	id, err := hostSessions.OpenAgain(ctx, hostID, size, session.LastTab{Directory: "/srv"})
func (h *HostSessions) OpenAgain(ctx context.Context, id host.ID, size ssh.WindowSize, last LastTab) (ID, error) {
	origin := Origin{Opener: OpenerUser, Private: last.Private}
	return h.open(ctx, id, origin, OpenRequest{Size: size, Directory: last.Directory})
}

// open fills in what the saved host says about the origin and the request.
func (h *HostSessions) open(ctx context.Context, id host.ID, origin Origin, request OpenRequest) (ID, error) {
	saved, err := findHost(ctx, h.hosts, id)
	if err != nil {
		return "", err
	}
	source := h.sources.SourceOf(saved, origin.Opener)
	origin.HostID, origin.Label = saved.ID, saved.Name
	request.Target, request.Credentials = targetOf(saved), source
	request.ShellIntegration = h.wantsIntegration(ctx, id)
	opened, err := h.registry.Open(ctx, origin, request)
	if err != nil {
		return "", err
	}
	source.Accepted(ctx)
	return opened, nil
}

func targetOf(saved host.Host) ssh.Target {
	return ssh.Target{Endpoint: ssh.Endpoint{Address: saved.Address, Port: saved.Port}, User: saved.User}
}

func findHost(ctx context.Context, hosts SavedHosts, id host.ID) (host.Host, error) {
	listed, err := hosts.List(ctx)
	if err != nil {
		return host.Host{}, fmt.Errorf("find host %q: %w", id, err)
	}
	index := slices.IndexFunc(listed, func(saved host.Host) bool { return saved.ID == id })
	if index < 0 {
		return host.Host{}, fmt.Errorf("%w: %q: expected the ID of a saved host", host.ErrNotFound, id)
	}
	return listed[index], nil
}
