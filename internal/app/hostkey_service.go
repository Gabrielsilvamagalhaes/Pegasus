package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failures of the host key questions and settings, translated under errors in
// locales/en/hostkey.json. The reasons a key is refused come from package ssh.
const (
	codeHostKeyNotWaiting ErrorCode = "hostkey.not_waiting"
	codeHostKeyFailure    ErrorCode = "hostkey.unknown"
)

// HostKeyQuestionID identifies one question about a host key.
//
//	var id HostKeyQuestionID = question.ID
type HostKeyQuestionID string

// HostKeyQuestion asks the user whether to trust the key an unknown server
// presented. It is the payload of the event "hostkey:asked".
//
//	question := HostKeyQuestion{ID: id, Address: "203.0.113.7", Port: 22, Algorithm: "ssh-ed25519", Fingerprint: "SHA256:..."}
type HostKeyQuestion struct {
	ID          HostKeyQuestionID `json:"id"`
	Address     string            `json:"address"`
	Port        int               `json:"port"`
	Algorithm   string            `json:"algorithm"`
	Fingerprint string            `json:"fingerprint"`
}

// HostKeyQuestionSettled tells that a question was answered or that its
// connection stopped waiting. It is the payload of the event "hostkey:settled".
//
//	settled := HostKeyQuestionSettled{ID: question.ID}
type HostKeyQuestionSettled struct {
	ID HostKeyQuestionID `json:"id"`
}

// StoredHostKey is the key an endpoint has to present.
//
//	stored := StoredHostKey{Algorithm: "ssh-ed25519", Fingerprint: "SHA256:..."}
type StoredHostKey struct {
	Algorithm   string `json:"algorithm"`
	Fingerprint string `json:"fingerprint"`
}

// hostKeyEvents is how the prompt reaches the user interface.
type hostKeyEvents interface {
	questionAsked(question HostKeyQuestion)
	questionSettled(settled HostKeyQuestionSettled)
}

// wailsHostKeyEvents sends host key events to every window.
type wailsHostKeyEvents struct {
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit func(name string, data ...any) bool
}

func (w wailsHostKeyEvents) questionAsked(question HostKeyQuestion) {
	w.emit("hostkey:asked", question)
}

func (w wailsHostKeyEvents) questionSettled(settled HostKeyQuestionSettled) {
	w.emit("hostkey:settled", settled)
}

// openHostKeyQuestion is a question whose connection is waiting for the answer.
type openHostKeyQuestion struct {
	HostKeyQuestion
	answer chan bool
}

// hostKeyPrompt is the ssh.HostKeyConfirmer that asks in the application
// window, whoever opened the connection. It holds one question, because
// ssh.TrustOnFirstUse asks one at a time.
type hostKeyPrompt struct {
	events hostKeyEvents
	// running ends when the application quits, which releases the question.
	running context.Context
	quit    context.CancelFunc

	mutex sync.Mutex
	open  *openHostKeyQuestion
}

func newHostKeyPrompt(events hostKeyEvents) *hostKeyPrompt {
	running, quit := context.WithCancel(context.Background())
	return &hostKeyPrompt{events: events, running: running, quit: quit}
}

// ConfirmHostKey shows the key and waits for the answer, the end of ctx or the
// end of the application.
func (p *hostKeyPrompt) ConfirmHostKey(ctx context.Context, endpoint ssh.Endpoint, key ssh.HostKey) (bool, error) {
	asked := p.ask(endpoint, key)
	defer p.settle(asked)
	select {
	case trusted := <-asked.answer:
		return trusted, nil
	case <-ctx.Done():
		return false, ctx.Err()
	case <-p.running.Done():
		return false, fmt.Errorf("application is quitting: %w", p.running.Err())
	}
}

func (p *hostKeyPrompt) ask(endpoint ssh.Endpoint, key ssh.HostKey) *openHostKeyQuestion {
	asked := &openHostKeyQuestion{
		HostKeyQuestion: HostKeyQuestion{
			ID: HostKeyQuestionID(rand.Text()), Address: endpoint.Address, Port: endpoint.Port,
			Algorithm: key.Algorithm, Fingerprint: key.Fingerprint,
		},
		answer: make(chan bool, 1),
	}
	p.mutex.Lock()
	p.open = asked
	p.mutex.Unlock()
	p.events.questionAsked(asked.HostKeyQuestion)
	return asked
}

func (p *hostKeyPrompt) settle(asked *openHostKeyQuestion) {
	p.mutex.Lock()
	if p.open == asked {
		p.open = nil
	}
	p.mutex.Unlock()
	p.events.questionSettled(HostKeyQuestionSettled{ID: asked.ID})
}

// pending returns the open question, or nil.
func (p *hostKeyPrompt) pending() *HostKeyQuestion {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.open == nil {
		return nil
	}
	question := p.open.HostKeyQuestion
	return &question
}

// answer reports whether the question was still open. Only its first answer
// counts.
func (p *hostKeyPrompt) answer(id HostKeyQuestionID, trusted bool) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.open == nil || p.open.ID != id {
		return false
	}
	p.open.answer <- trusted
	p.open = nil
	return true
}

// storedHostKeys is the part of ssh.KnownHostStore this service uses.
type storedHostKeys interface {
	Find(ctx context.Context, endpoint ssh.Endpoint) (ssh.HostKey, error)
	Forget(ctx context.Context, endpoint ssh.Endpoint) error
}

// HostKeyService is the frontend's side of host key trust: it answers the
// question about a new key, and shows and forgets the stored ones.
//
//	service := NewHostKeyService(prompt, knownHosts)
type HostKeyService struct {
	prompt *hostKeyPrompt
	known  storedHostKeys
}

// NewHostKeyService returns the service that answers prompt and manages known.
//
//	application.NewService(NewHostKeyService(deps.hostKeyPrompt, deps.knownHosts))
func NewHostKeyService(prompt *hostKeyPrompt, known storedHostKeys) *HostKeyService {
	return &HostKeyService{prompt: prompt, known: known}
}

// PendingHostKeyQuestion returns the open question, or nil. A window that just
// loaded asks for it, since it missed the event.
//
//	question := service.PendingHostKeyQuestion()
func (h *HostKeyService) PendingHostKeyQuestion() *HostKeyQuestion {
	return h.prompt.pending()
}

// AnswerHostKeyQuestion trusts the key of the question or refuses it, which
// stops the connection. It fails when nobody waits for the answer anymore.
//
//	err := service.AnswerHostKeyQuestion(question.ID, true)
func (h *HostKeyService) AnswerHostKeyQuestion(id HostKeyQuestionID, trusted bool) error {
	if !h.prompt.answer(id, trusted) {
		detail := fmt.Sprintf("host key question %q: expected the ID of the open question", id)
		return &CodedError{Code: codeHostKeyNotWaiting, Detail: detail}
	}
	return nil
}

// FindStoredHostKey returns the key stored for an address and port, or nil.
//
//	stored, err := service.FindStoredHostKey(ctx, "203.0.113.7", 22)
func (h *HostKeyService) FindStoredHostKey(ctx context.Context, address string, port int) (*StoredHostKey, error) {
	key, err := h.known.Find(ctx, ssh.Endpoint{Address: address, Port: port})
	if errors.Is(err, ssh.ErrUnknownHostKey) {
		return nil, nil
	}
	if err != nil {
		return nil, codeError(err, hostKeyFailureCode)
	}
	return &StoredHostKey{Algorithm: key.Algorithm, Fingerprint: key.Fingerprint}, nil
}

// ForgetHostKey removes the key stored for an address and port. The next
// connection asks the user to confirm the key the server presents then, which
// is how a key is replaced. The interface confirms with the user first.
//
//	err := service.ForgetHostKey(ctx, "203.0.113.7", 22)
func (h *HostKeyService) ForgetHostKey(ctx context.Context, address string, port int) error {
	endpoint := ssh.Endpoint{Address: address, Port: port}
	if err := h.known.Forget(ctx, endpoint); err != nil {
		return codeError(err, hostKeyFailureCode)
	}
	slog.Info("host_key_forgotten", "endpoint", endpoint.String())
	return nil
}

// ServiceShutdown releases the open question when the application quits. Wails
// calls it.
//
//	err := service.ServiceShutdown()
func (h *HostKeyService) ServiceShutdown() error {
	h.prompt.quit()
	return nil
}

func hostKeyFailureCode(error) ErrorCode { return codeHostKeyFailure }
