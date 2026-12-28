// Package sessiontest holds the named fakes of package session, for tests of
// the packages that use it.
package sessiontest

import (
	"context"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeCredentialSource offers Credentials one per attempt, then gives up. It
// records every request.
//
//	source := &sessiontest.FakeCredentialSource{Credentials: []ssh.Credential{ssh.Password("old")}}
type FakeCredentialSource struct {
	Credentials []ssh.Credential
	Requests    []session.CredentialRequest
}

// Credential returns the credential of this attempt or ErrNoMoreCredentials.
//
//	credential, err := source.Credential(ctx, session.CredentialRequest{Attempt: 1})
func (f *FakeCredentialSource) Credential(
	_ context.Context, request session.CredentialRequest,
) (ssh.Credential, error) {
	f.Requests = append(f.Requests, request)
	if request.Attempt > len(f.Credentials) {
		return nil, session.ErrNoMoreCredentials
	}
	return f.Credentials[request.Attempt-1], nil
}

// FakeObserver records output and publishes the end of each session on Ended.
//
//	observer := sessiontest.NewFakeObserver()
//	reason := <-observer.Ended
type FakeObserver struct {
	Ended chan session.EndReason

	mutex  sync.Mutex
	opened []session.ID
	output []byte
	marks  []session.Mark
}

// NewFakeObserver returns an observer that never blocks a session.
//
//	sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
func NewFakeObserver() *FakeObserver {
	return &FakeObserver{Ended: make(chan session.EndReason, 16)}
}

// SessionOpened records the ID.
//
//	observer.SessionOpened(id)
func (f *FakeObserver) SessionOpened(id session.ID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.opened = append(f.opened, id)
}

// SessionOutput appends the chunk to Output.
//
//	observer.SessionOutput(ctx, id, []byte("$ "))
func (f *FakeObserver) SessionOutput(_ context.Context, _ session.ID, chunk []byte) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.output = append(f.output, chunk...)
}

// SessionMarkedOutput records the chunk, and the marks with their place in Output.
//
//	observer.SessionMarkedOutput(ctx, id, []byte("$ "), []session.Mark{{Kind: session.MarkPrompt}})
func (f *FakeObserver) SessionMarkedOutput(_ context.Context, _ session.ID, chunk []byte, marks []session.Mark) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, mark := range marks {
		mark.Offset += len(f.output)
		f.marks = append(f.marks, mark)
	}
	f.output = append(f.output, chunk...)
}

// SessionEnded publishes the reason on Ended.
//
//	observer.SessionEnded(ctx, id, session.EndExited)
func (f *FakeObserver) SessionEnded(_ context.Context, _ session.ID, reason session.EndReason) {
	f.Ended <- reason
}

// Opened returns the IDs of the sessions opened so far.
//
//	ids := observer.Opened()
func (f *FakeObserver) Opened() []session.ID {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]session.ID(nil), f.opened...)
}

// Marks returns the marks so far. The offset of each counts from the start of
// Output, which is one text for all sessions.
//
//	last := observer.Marks()[len(observer.Marks())-1]
func (f *FakeObserver) Marks() []session.Mark {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]session.Mark(nil), f.marks...)
}

// Output returns everything the sessions printed so far.
//
//	if observer.Output() != "hello" { t.Error("missing output") }
func (f *FakeObserver) Output() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return string(f.output)
}
