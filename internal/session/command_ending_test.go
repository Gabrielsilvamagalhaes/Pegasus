package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeCommandObserver publishes what it hears.
type FakeCommandObserver struct {
	given   chan struct{}
	endings chan session.CommandEnding
}

func newFakeCommandObserver() *FakeCommandObserver {
	return &FakeCommandObserver{given: make(chan struct{}, 9), endings: make(chan session.CommandEnding, 9)}
}

func (f *FakeCommandObserver) CommandGiven() { f.given <- struct{}{} }

func (f *FakeCommandObserver) CommandEnded(ending session.CommandEnding) { f.endings <- ending }

func (f *FakeCommandObserver) expectEnding(t *testing.T, want session.CommandEnding) {
	t.Helper()
	select {
	case got := <-f.endings:
		if got != want {
			t.Errorf("ending = %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no ending within 5s, want %+v", want)
	}
	if len(f.given) != 1 || len(f.endings) != 0 {
		t.Errorf("given %d times with %d more endings, want one of each", len(f.given), len(f.endings))
	}
}

func TestTheEndOfACommandIsToldWithoutTheAgent(t *testing.T) {
	completed := session.CommandEnding{State: session.CommandCompleted, ExitCode: 4}
	for name, tc := range map[string]struct {
		meanwhile func(desk *watchedDesk, cancel context.CancelFunc)
		want      session.CommandEnding
	}{
		"the call waits":         {func(desk *watchedDesk, _ context.CancelFunc) { close(desk.says) }, completed},
		"the call was cancelled": {func(desk *watchedDesk, cancel context.CancelFunc) { cancel(); close(desk.says) }, completed},
		"the agent left": {func(desk *watchedDesk, _ context.CancelFunc) {
			desk.Release(commandOwner)
			close(desk.says)
		}, completed},
		"the session closes": {func(desk *watchedDesk, _ context.CancelFunc) {
			_ = desk.registry.Sessions().Close(desk.id)
			close(desk.says)
		}, session.CommandEnding{State: session.CommandLost}},
		"the application quits": {func(desk *watchedDesk, _ context.CancelFunc) {
			desk.registry.Sessions().CloseAll()
			close(desk.says)
		}, session.CommandEnding{State: session.CommandLost}},
	} {
		t.Run(name, func(t *testing.T) {
			desk, observer := newWatchedDesk(t), newFakeCommandObserver()
			ctx, cancel := context.WithCancel(session.WithCommandObserver(t.Context(), observer))
			defer cancel()
			returned := make(chan struct{})
			go func() {
				defer close(returned)
				_, _ = desk.RunCommand(ctx, commandOwner, desk.id, "ask")
			}()
			desk.prints(t, "Name: ")
			tc.meanwhile(desk, cancel)
			observer.expectEnding(t, tc.want)
			<-returned
		})
	}
}

func TestACommandThatIsNeverTakenIsNotObserved(t *testing.T) {
	desk, observer := newWatchedDesk(t), newFakeCommandObserver()
	ctx, cancel := context.WithCancel(session.WithCommandObserver(t.Context(), observer))
	cancel()
	if _, err := desk.RunCommand(ctx, commandOwner, desk.id, "ask"); !errors.Is(err, context.Canceled) {
		t.Errorf("RunCommand() error = %v, want context.Canceled", err)
	}
	if len(observer.given) != 0 || len(observer.endings) != 0 {
		t.Error("the observer heard of a command that the session did not take")
	}
}
