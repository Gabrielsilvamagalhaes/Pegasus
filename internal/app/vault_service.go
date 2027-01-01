package app

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Failures of the saved credentials, translated under errors in
// locales/en/credentials.json. The keyring codes come from package vault.
const (
	codeCredentialCancelled  ErrorCode = "credentials.cancelled"
	codeCredentialUnanswered ErrorCode = "credentials.unanswered"
	codeQuestionExpired      ErrorCode = "credentials.question_expired"
	codeCredentialStorage    ErrorCode = "credentials.storage"
)

// credentialAnswerLimit is how long a connection waits for the user, who may
// not be looking when the agent is the one opening it.
const credentialAnswerLimit = 5 * time.Minute

// QuestionID identifies one question to the user. It is random.
//
//	var id QuestionID = asked.QuestionID
type QuestionID string

// CredentialAsked is the payload of "credentials:asked": a connection waits for
// AnswerCredential or DismissCredential.
//
//	emit("credentials:asked", CredentialAsked{QuestionID: id, CredentialQuestion: question})
type CredentialAsked struct {
	QuestionID QuestionID `json:"questionId"`
	// TabID names the tab of the last time that waits for the answer, and asks for it.
	TabID string `json:"tabId,omitempty"`
	session.CredentialQuestion
}

// CredentialSettled is the payload of "credentials:settled": the question was
// answered, dismissed or dropped, and must leave the screen.
//
//	emit("credentials:settled", CredentialSettled{QuestionID: id})
type CredentialSettled struct {
	QuestionID QuestionID `json:"questionId"`
}

// CredentialNotSaved is the payload of "credentials:not-saved": the session is
// open, but the keyring did not take the secret of this kind.
//
//	emit("credentials:not-saved", CredentialNotSaved{Label: "web-1", Code: "credentials.keyring_locked"})
type CredentialNotSaved struct {
	HostID host.ID           `json:"hostId"`
	Label  string            `json:"label"`
	Kind   host.SecretKind   `json:"kind"`
	Code   ErrorCode         `json:"code"`
	Detail string            `json:"detail"`
	Params map[string]string `json:"params"`
}

// CredentialReply is what the user typed. The secret lives only in this value
// and in what is built from it.
//
//	reply := CredentialReply{QuestionID: id, Secret: typed, Save: true}
type CredentialReply struct {
	QuestionID QuestionID   `json:"questionId"`
	Secret     vault.Secret `json:"secret"`
	Save       bool         `json:"save"`
}

// savedPasswords is the part of vault.HostSecrets this service uses.
type savedPasswords interface {
	Has(ctx context.Context, id host.ID, kind host.SecretKind) (bool, error)
	Save(ctx context.Context, id host.ID, kind host.SecretKind, secret vault.Secret) error
	Forget(ctx context.Context, id host.ID, kind host.SecretKind) error
}

// VaultService is the frontend's access to saved passwords and to the questions
// of connections that need one. Nothing it returns or emits holds a secret.
//
//	service := NewVaultService(secrets, prompts)
type VaultService struct {
	secrets savedPasswords
	prompts *credentialPrompts
}

// NewVaultService returns the service over secrets that answers prompts.
//
//	application.NewService(NewVaultService(deps.hostSecrets, deps.credentialPrompts))
func NewVaultService(secrets savedPasswords, prompts *credentialPrompts) *VaultService {
	return &VaultService{secrets: secrets, prompts: prompts}
}

// HasPassword reports whether a password is saved for the host.
//
//	saved, err := service.HasPassword(ctx, id)
func (v *VaultService) HasPassword(ctx context.Context, id host.ID) (bool, error) {
	saved, err := v.secrets.Has(ctx, id, host.PasswordSecret)
	if err != nil {
		return false, codeError(err, credentialFailureCode)
	}
	return saved, nil
}

// SavePassword keeps the password of a host in the keyring, replacing the one
// it had. Without a keyring it fails and nothing is written.
//
//	err := service.SavePassword(ctx, id, typed)
func (v *VaultService) SavePassword(ctx context.Context, id host.ID, password vault.Secret) error {
	if err := v.secrets.Save(ctx, id, host.PasswordSecret, password); err != nil {
		return codeError(err, credentialFailureCode)
	}
	return nil
}

// ForgetPassword removes the saved password of a host.
//
//	err := service.ForgetPassword(ctx, id)
func (v *VaultService) ForgetPassword(ctx context.Context, id host.ID) error {
	if err := v.secrets.Forget(ctx, id, host.PasswordSecret); err != nil {
		return codeError(err, credentialFailureCode)
	}
	return nil
}

// ListCredentialQuestions returns the questions waiting for the user, oldest
// first. Later ones arrive as "credentials:asked" events.
//
//	waiting := service.ListCredentialQuestions()
func (v *VaultService) ListCredentialQuestions() []CredentialAsked { return v.prompts.list() }

// AnswerCredential hands the typed secret to the connection waiting for it.
//
//	err := service.AnswerCredential(reply)
func (v *VaultService) AnswerCredential(reply CredentialReply) error {
	answer := session.CredentialAnswer{Secret: reply.Secret, Save: reply.Save}
	return v.prompts.resolve(reply.QuestionID, credentialOutcome{answer: answer})
}

// DismissCredential gives up on the connection waiting for a credential.
//
//	err := service.DismissCredential(id)
func (v *VaultService) DismissCredential(id QuestionID) error {
	cancelled := notGiven(codeCredentialCancelled, "the user cancelled the question")
	return v.prompts.resolve(id, credentialOutcome{err: cancelled})
}

// ServiceShutdown releases the connections waiting for the user. Wails calls it.
//
//	err := service.ServiceShutdown()
func (v *VaultService) ServiceShutdown() error {
	v.prompts.stop()
	return nil
}

// credentialFailureCode covers what carries no code of its own: the database.
func credentialFailureCode(error) ErrorCode { return codeCredentialStorage }

func notGiven(code ErrorCode, detail string) error {
	return fmt.Errorf("%w: %w", session.ErrCredentialNotGiven, &CodedError{Code: code, Detail: detail})
}

type credentialOutcome struct {
	answer session.CredentialAnswer
	err    error
}

type pendingQuestion struct {
	asked   CredentialAsked
	outcome chan credentialOutcome
}

// credentialPrompts is the session.CredentialPrompter that asks through events.
// It is not bound to the frontend: only the backend asks.
type credentialPrompts struct {
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit  func(name string, data ...any) bool
	limit time.Duration

	mutex   sync.Mutex
	pending []pendingQuestion
	running context.Context
	stop    context.CancelFunc
}

func newCredentialPrompts(emit func(string, ...any) bool) *credentialPrompts {
	running, stop := context.WithCancel(context.Background())
	return &credentialPrompts{emit: emit, limit: credentialAnswerLimit, running: running, stop: stop}
}

// AskCredential implements session.CredentialPrompter. Several questions can
// wait at the same time.
func (p *credentialPrompts) AskCredential(
	ctx context.Context, question session.CredentialQuestion,
) (session.CredentialAnswer, error) {
	waiting := p.add(question, waitingTab(ctx))
	id := waiting.asked.QuestionID
	defer p.emit("credentials:settled", CredentialSettled{QuestionID: id})
	defer p.take(id)
	p.emit("credentials:asked", waiting.asked)
	unanswered := time.NewTimer(p.limit)
	defer unanswered.Stop()
	select {
	case outcome := <-waiting.outcome:
		return outcome.answer, outcome.err
	case <-unanswered.C:
		return session.CredentialAnswer{}, notGiven(codeCredentialUnanswered, "nobody answered in "+p.limit.String())
	case <-ctx.Done():
		return session.CredentialAnswer{}, ctx.Err()
	case <-p.running.Done():
		return session.CredentialAnswer{}, session.ErrShuttingDown
	}
}

// CredentialNotSaved implements session.CredentialPrompter.
func (p *credentialPrompts) CredentialNotSaved(question session.CredentialQuestion, reason error) {
	coded := codeError(reason, credentialFailureCode)
	p.emit("credentials:not-saved", CredentialNotSaved{
		HostID: question.HostID, Label: question.Label, Kind: question.Kind,
		Code: coded.Code, Detail: coded.Detail, Params: coded.Params,
	})
}

func (p *credentialPrompts) add(question session.CredentialQuestion, tabID string) pendingQuestion {
	waiting := pendingQuestion{
		asked:   CredentialAsked{QuestionID: QuestionID(rand.Text()), TabID: tabID, CredentialQuestion: question},
		outcome: make(chan credentialOutcome, 1),
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.pending = append(p.pending, waiting)
	return waiting
}

// take removes a question, so that it is answered once.
func (p *credentialPrompts) take(id QuestionID) (pendingQuestion, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	index := slices.IndexFunc(p.pending, func(waiting pendingQuestion) bool { return waiting.asked.QuestionID == id })
	if index < 0 {
		return pendingQuestion{}, false
	}
	taken := p.pending[index]
	p.pending = slices.Delete(p.pending, index, index+1)
	return taken, true
}

func (p *credentialPrompts) resolve(id QuestionID, outcome credentialOutcome) error {
	waiting, ok := p.take(id)
	if !ok {
		detail := fmt.Sprintf("unknown question %q: expected the ID of one still waiting", id)
		return &CodedError{Code: codeQuestionExpired, Detail: detail}
	}
	waiting.outcome <- outcome
	return nil
}

func (p *credentialPrompts) list() []CredentialAsked {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	listed := make([]CredentialAsked, 0, len(p.pending))
	for _, waiting := range p.pending {
		listed = append(listed, waiting.asked)
	}
	return listed
}
