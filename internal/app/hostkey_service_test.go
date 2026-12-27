package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeHostKeyEvents publishes the events it receives on channels.
type FakeHostKeyEvents struct {
	Asked   chan HostKeyQuestion
	Settled chan HostKeyQuestionSettled
}

func newFakeHostKeyEvents() *FakeHostKeyEvents {
	return &FakeHostKeyEvents{Asked: make(chan HostKeyQuestion, 4), Settled: make(chan HostKeyQuestionSettled, 4)}
}

func (f *FakeHostKeyEvents) questionAsked(question HostKeyQuestion) { f.Asked <- question }

func (f *FakeHostKeyEvents) questionSettled(settled HostKeyQuestionSettled) { f.Settled <- settled }

// FakeStoredHostKeys keeps keys in memory and fails with Err. It is the store
// of both the verifier and the service.
type FakeStoredHostKeys struct {
	Err  error
	Keys map[ssh.Endpoint]ssh.HostKey
}

func (f *FakeStoredHostKeys) Find(_ context.Context, endpoint ssh.Endpoint) (ssh.HostKey, error) {
	key, found := f.Keys[endpoint]
	if f.Err == nil && !found {
		return key, ssh.ErrUnknownHostKey
	}
	return key, f.Err
}

func (f *FakeStoredHostKeys) AddIfUnknown(_ context.Context, endpoint ssh.Endpoint, key ssh.HostKey) error {
	if _, found := f.Keys[endpoint]; !found {
		f.Keys[endpoint] = key
	}
	return f.Err
}

func (f *FakeStoredHostKeys) Forget(_ context.Context, endpoint ssh.Endpoint) error {
	delete(f.Keys, endpoint)
	return f.Err
}

func webEndpoint() ssh.Endpoint { return ssh.Endpoint{Address: "web.example", Port: 2222} }

func webHostKey() ssh.HostKey {
	return ssh.HostKey{Algorithm: "ssh-ed25519", Fingerprint: "SHA256:web", Marshaled: []byte("web")}
}

type hostKeyFixture struct {
	events  *FakeHostKeyEvents
	prompt  *hostKeyPrompt
	service *HostKeyService
}

func newHostKeyFixture() hostKeyFixture {
	events := newFakeHostKeyEvents()
	prompt := newHostKeyPrompt(events)
	known := &FakeStoredHostKeys{Keys: map[ssh.Endpoint]ssh.HostKey{}}
	return hostKeyFixture{events: events, prompt: prompt, service: NewHostKeyService(prompt, known)}
}

type confirmation struct {
	trusted bool
	err     error
}

// confirm asks about webHostKey and returns the open question and where its
// outcome arrives.
func (f hostKeyFixture) confirm(ctx context.Context) (HostKeyQuestion, <-chan confirmation) {
	outcome := make(chan confirmation, 1)
	go func() {
		trusted, err := f.prompt.ConfirmHostKey(ctx, webEndpoint(), webHostKey())
		outcome <- confirmation{trusted, err}
	}()
	return <-f.events.Asked, outcome
}

func codeOf(err error) ErrorCode {
	var coded *CodedError
	if errors.As(err, &coded) {
		return coded.Code
	}
	return ""
}

func TestHostKeyQuestionCarriesTheKeyAndReturnsTheAnswer(t *testing.T) {
	for _, trusted := range []bool{true, false} {
		fixture := newHostKeyFixture()
		question, outcome := fixture.confirm(t.Context())
		want := HostKeyQuestion{
			ID: question.ID, Address: "web.example", Port: 2222, Algorithm: "ssh-ed25519", Fingerprint: "SHA256:web",
		}
		if question != want || question.ID == "" {
			t.Errorf("question = %+v, want %+v with an ID", question, want)
		}
		if pending := fixture.service.PendingHostKeyQuestion(); pending == nil || *pending != question {
			t.Errorf("PendingHostKeyQuestion() = %+v, want %+v", pending, question)
		}
		if err := fixture.service.AnswerHostKeyQuestion(question.ID, trusted); err != nil {
			t.Fatalf("AnswerHostKeyQuestion() error = %v", err)
		}
		if got := <-outcome; got.trusted != trusted || got.err != nil {
			t.Errorf("ConfirmHostKey() = %+v, want %t", got, trusted)
		}
		if settled := <-fixture.events.Settled; settled.ID != question.ID {
			t.Errorf("settled %q, want %q", settled.ID, question.ID)
		}
	}
}

func TestOnlyTheFirstAnswerToTheOpenQuestionCounts(t *testing.T) {
	fixture := newHostKeyFixture()
	question, outcome := fixture.confirm(t.Context())
	if err := fixture.service.AnswerHostKeyQuestion("another", true); codeOf(err) != codeHostKeyNotWaiting {
		t.Errorf("answer to another question: error = %v, want code %s", err, codeHostKeyNotWaiting)
	}
	if err := fixture.service.AnswerHostKeyQuestion(question.ID, false); err != nil {
		t.Fatalf("AnswerHostKeyQuestion() error = %v", err)
	}
	if err := fixture.service.AnswerHostKeyQuestion(question.ID, true); codeOf(err) != codeHostKeyNotWaiting {
		t.Errorf("second answer: error = %v, want code %s", err, codeHostKeyNotWaiting)
	}
	if got := <-outcome; got.trusted {
		t.Error("ConfirmHostKey() = true, want the first answer, false")
	}
}

func TestHostKeyQuestionIsWithdrawn(t *testing.T) {
	withdrawals := map[string]func(service *HostKeyService, cancel context.CancelFunc){
		"when the connection is cancelled": func(_ *HostKeyService, cancel context.CancelFunc) { cancel() },
		"when the application quits":       func(service *HostKeyService, _ context.CancelFunc) { _ = service.ServiceShutdown() },
	}
	for name, withdraw := range withdrawals {
		t.Run(name, func(t *testing.T) {
			fixture := newHostKeyFixture()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			question, outcome := fixture.confirm(ctx)
			withdraw(fixture.service, cancel)
			if got := <-outcome; got.trusted || !errors.Is(got.err, context.Canceled) {
				t.Errorf("ConfirmHostKey() = %+v, want context.Canceled", got)
			}
			if settled := <-fixture.events.Settled; settled.ID != question.ID {
				t.Errorf("settled %q, want %q", settled.ID, question.ID)
			}
			if pending := fixture.service.PendingHostKeyQuestion(); pending != nil {
				t.Errorf("PendingHostKeyQuestion() = %+v, want nil", pending)
			}
		})
	}
}

func TestHostKeyServiceIsStoppedByWails(t *testing.T) {
	var service any = NewHostKeyService(nil, nil)
	if _, ok := service.(application.ServiceShutdown); !ok {
		t.Error("HostKeyService does not implement application.ServiceShutdown")
	}
}

func TestStoredHostKeyIsShownAndForgotten(t *testing.T) {
	known := &FakeStoredHostKeys{Keys: map[ssh.Endpoint]ssh.HostKey{webEndpoint(): webHostKey()}}
	service := NewHostKeyService(nil, known)
	stored, err := service.FindStoredHostKey(t.Context(), "web.example", 2222)
	if want := (StoredHostKey{Algorithm: "ssh-ed25519", Fingerprint: "SHA256:web"}); err != nil || *stored != want {
		t.Fatalf("FindStoredHostKey() = %+v, %v, want %+v", stored, err, want)
	}
	if err := service.ForgetHostKey(t.Context(), "web.example", 2222); err != nil {
		t.Fatalf("ForgetHostKey() error = %v", err)
	}
	if stored, err := service.FindStoredHostKey(t.Context(), "web.example", 2222); stored != nil || err != nil {
		t.Errorf("FindStoredHostKey() after forgetting = %+v, %v, want nil", stored, err)
	}
}

func TestStoredHostKeyFailuresAreCoded(t *testing.T) {
	service := NewHostKeyService(nil, &FakeStoredHostKeys{Err: errors.New("disk full")})
	_, findErr := service.FindStoredHostKey(t.Context(), "web.example", 2222)
	for _, err := range []error{findErr, service.ForgetHostKey(t.Context(), "web.example", 2222)} {
		if codeOf(err) != codeHostKeyFailure {
			t.Errorf("error = %v, want code %s", err, codeHostKeyFailure)
		}
	}
}

// The terminal knows nothing about host keys, yet the user sees why the
// connection stopped.
func TestTerminalReportsAChangedHostKeyWithBothFingerprints(t *testing.T) {
	server := sshtest.NewLoopbackServer("s3cret")
	defer server.Close()
	known := &FakeStoredHostKeys{Keys: map[ssh.Endpoint]ssh.HostKey{webEndpoint(): webHostKey()}}
	dialer := ssh.NewDialer(server, ssh.NewTrustOnFirstUse(known, newHostKeyPrompt(newFakeHostKeyEvents())))
	sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
	defer sessions.CloseAll()
	_, err := NewTerminalService(sessions, nil).OpenWithPassword(t.Context(), PasswordLogin{
		Address: "web.example", Port: 2222, User: "deploy", Password: "s3cret",
	})
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != "hostkey.mismatch" {
		t.Fatalf("OpenWithPassword() error = %v, want code hostkey.mismatch", err)
	}
	if coded.Params["known"] != "SHA256:web" || coded.Params["presented"] != server.Fingerprint() {
		t.Errorf("params = %v, want SHA256:web and %s", coded.Params, server.Fingerprint())
	}
}

func TestWailsHostKeyEventsUseRegisteredNames(t *testing.T) {
	var names []string
	events := wailsHostKeyEvents{emit: func(name string, _ ...any) bool {
		names = append(names, name)
		return false
	}}
	events.questionAsked(HostKeyQuestion{})
	events.questionSettled(HostKeyQuestionSettled{})
	if want := []string{"hostkey:asked", "hostkey:settled"}; !slices.Equal(names, want) {
		t.Errorf("emitted %v, want %v", names, want)
	}
}
