package session_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// hang makes every listener of the interface wait until the test ends.
func (d *watchedDesk) hang(t *testing.T) {
	t.Helper()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	d.OnCommandWaiting(func(session.CommandWaiting) { <-release })
	d.OnControlChanged(func(session.ControlState) { <-release })
}

func within5s(t *testing.T, what string, act func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); act() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s took more than 5s", what)
	}
}

// Issue #20: a desktop whose notifications hang froze the terminal.
func TestAHungInterfaceHoldsNoTerminalUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		desk.hang(t)
		results := desk.start(t)
		desk.passes(quietPeriod)
		within5s(t, "the call", func() { <-results })
		desk.expectNews(t, true, true) // another listener hears
		close(desk.says)
		eventually(t, "the end", func() bool {
			report, err := desk.CommandOutput(t.Context(), commandOwner, desk.id, 0)
			return err == nil && report.State == session.CommandCompleted
		})
		within5s(t, "the next command", func() {
			report, err := desk.RunCommand(t.Context(), commandOwner, desk.id, "next")
			if err != nil || report.State != session.CommandCompleted {
				t.Errorf("RunCommand() = %+v, %v; want it completed", report, err)
			}
		})
		within5s(t, "typing", func() {
			for _, key := range "user" {
				desk.press(t, string(key))
			}
			desk.press(t, "\r")
		})
		eventually(t, "the line of the user", func() bool { return strings.Contains(desk.observer.Output(), "user\r\n") })
		within5s(t, "Close()", func() {
			if err := desk.registry.Sessions().Close(desk.id); err != nil {
				t.Error(err)
			}
		})
		within5s(t, "CloseAll()", desk.registry.Sessions().CloseAll)
	})
}

// A notification that could not be shown for a while is no news anymore. The
// interface still gets the state.
func TestAnOldNoticeIsNotShown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		heard, release := make(chan session.CommandWaiting, 9), make(chan struct{})
		desk.OnCommandWaiting(func(changed session.CommandWaiting) { heard <- changed; <-release })
		desk.start(t)
		desk.passes(quietPeriod)
		if first := <-heard; !first.Notify {
			t.Errorf("news = %+v, want a notice", first)
		}
		desk.expectNews(t, true, true)
		desk.prints(t, "going on ")
		desk.expectNews(t, false, false)
		desk.passes(time.Minute)
		desk.expectNews(t, true, true)
		desk.passes(time.Minute)
		close(release)
		if got := <-heard; got.Waiting {
			t.Errorf("news = %+v, want the news in order", got)
		}
		if got := <-heard; !got.Waiting || got.Notify {
			t.Errorf("news = %+v, want the state without the old notice", got)
		}
		close(desk.says)
	})
}

// An agent that opens a session for each silent command is held to the same.
func TestNoticesAreLimitedAcrossSessions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		notices := 0
		for round := range 6 {
			if round > 0 {
				desk.says = make(chan string)
				desk.open(t)
			}
			desk.start(t)
			desk.passes(quietPeriod)
			if news := <-desk.news; news.Notify {
				notices++
			}
			if err := desk.Close(t.Context(), commandOwner, desk.id); err != nil {
				t.Fatal(err)
			}
			close(desk.says)
		}
		if notices != 3 {
			t.Errorf("%d notices in %s, want 3", notices, 6*quietPeriod)
		}
		desk.passes(5 * time.Minute)
		desk.says = make(chan string)
		desk.open(t)
		desk.start(t)
		desk.passes(quietPeriod)
		desk.expectNews(t, true, true)
		close(desk.says)
	})
}
