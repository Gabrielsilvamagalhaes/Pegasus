package session_test

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

const quietPeriod = 15 * time.Second

// watchedDesk is a commandDesk whose time the test moves. Its commands print what
// comes from says and end with the exit code 4 once that is closed.
type watchedDesk struct {
	*commandDesk
	clock *sessiontest.FakeCommandClock
	says  chan string
	news  chan session.CommandWaiting
}

func newWatchedDesk(t *testing.T) *watchedDesk {
	t.Helper()
	desk := &watchedDesk{
		clock: &sessiontest.FakeCommandClock{}, says: make(chan string), news: make(chan session.CommandWaiting, 99),
	}
	desk.commandDesk = newCommandDesk(t, shortLimits(), func(_ string, print func(string)) int {
		for said := range desk.says {
			print(said)
		}
		return 4
	})
	desk.registry.Sessions().WithCommandClock(desk.clock)
	desk.OnCommandWaiting(func(changed session.CommandWaiting) { desk.news <- changed })
	desk.open(t)
	return desk
}

type runResult struct {
	report session.CommandReport
	err    error
}

// start runs a command and returns once it has printed "Name: ".
func (d *watchedDesk) start(t *testing.T) <-chan runResult {
	t.Helper()
	results := make(chan runResult, 1)
	go func() {
		report, err := d.RunCommand(t.Context(), commandOwner, d.id, "ask")
		results <- runResult{report, err}
	}()
	d.prints(t, "Name: ")
	return results
}

// prints returns once the output was taken in.
func (d *watchedDesk) prints(t *testing.T, text string) {
	t.Helper()
	before := len(d.observer.Output())
	d.says <- text
	eventually(t, "the output", func() bool { return strings.HasSuffix(d.observer.Output()[before:], text) })
}

// passes lets time pass, inside a synctest bubble. It first waits until every
// goroutine is idle, because the session reads the clock and sets its alarm in two
// steps: time that passed between them would set the alarm that much too late, and
// this clock moves no further by itself (issue #20). It returns once all that the
// time brought about is done.
func (d *watchedDesk) passes(passed time.Duration) {
	synctest.Wait()
	d.clock.Advance(passed)
	synctest.Wait()
}

func (d *watchedDesk) expectNews(t *testing.T, waiting, notify bool) {
	t.Helper()
	want := session.CommandWaiting{SessionID: d.id, HostName: "web-1", Waiting: waiting, Notify: notify}
	select {
	case got := <-d.news:
		if got != want {
			t.Errorf("news = %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no news within 5s, want %+v", want)
	}
	if listed := d.WaitingCommands(); (len(listed) == 1) != waiting {
		t.Errorf("WaitingCommands() = %+v, want the session in it: %v", listed, waiting)
	}
}

func (d *watchedDesk) expectState(t *testing.T, want session.CommandState) {
	t.Helper()
	report, err := d.CommandOutput(t.Context(), commandOwner, d.id, 0)
	if err != nil || report.State != want {
		t.Errorf("CommandOutput() = %+v, %v; want %s", report, err, want)
	}
}

func TestASilentCommandIsReportedAsMaybeWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		results := desk.start(t)
		desk.passes(quietPeriod - 1)
		desk.expectState(t, session.CommandStillRunning)
		desk.passes(1)
		if got := <-results; got.err != nil || got.report.State != session.CommandMaybeWaiting || got.report.Output.Text != "Name: " {
			t.Fatalf("RunCommand() = %+v; want it maybe waiting, with its output", got)
		}
		desk.expectNews(t, true, true)
		before := desk.server.Shell(0).Typed()
		desk.refuses(t, session.ErrCommandRunning)
		if desk.server.Shell(0).Typed() != before {
			t.Error("something was typed into the command that waits")
		}
		desk.prints(t, "going on\r\n")
		desk.expectNews(t, false, false)
		desk.expectState(t, session.CommandStillRunning)
		close(desk.says)
		eventually(t, "the end", func() bool {
			report, err := desk.CommandOutput(t.Context(), commandOwner, desk.id, 0)
			return err == nil && report.State == session.CommandCompleted && report.ExitCode == 4
		})
		if len(desk.news) != 0 {
			t.Errorf("%d more news, want none", len(desk.news))
		}
	})
}

func TestTheUserIsNotFloodedWithNotices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		desk.start(t)
		desk.passes(quietPeriod)
		desk.expectNews(t, true, true)
		desk.passes(time.Hour) // one silence, one notice
		desk.prints(t, "Again: ")
		desk.expectNews(t, false, false)
		desk.passes(quietPeriod)
		desk.expectNews(t, true, true)
		desk.prints(t, "And again: ")
		desk.expectNews(t, false, false)
		desk.passes(quietPeriod)
		desk.expectNews(t, true, false)
		desk.passes(time.Minute - quietPeriod) // late, and not lost
		desk.expectNews(t, true, true)
		close(desk.says)
		desk.expectNews(t, false, false)
	})
}

func TestACommandThatPrintsNowAndThenIsNotWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		desk.start(t)
		for range 20 {
			desk.passes(quietPeriod - 1)
			desk.prints(t, ".")
		}
		desk.expectState(t, session.CommandStillRunning)
		if len(desk.news) != 0 {
			t.Errorf("%d news, want none", len(desk.news))
		}
		close(desk.says)
	})
}

// The user answers in the tab, so they know.
func TestNobodyWatchesACommandTheUserTookOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		results := desk.start(t)
		desk.passes(quietPeriod)
		desk.expectNews(t, true, true)
		<-results
		desk.press(t, "a")
		desk.expectNews(t, false, false)
		desk.prints(t, "a")
		desk.passes(time.Hour)
		desk.expectState(t, session.CommandTakenOver)
		close(desk.says)
		desk.handBack(t)
		desk.expectState(t, session.CommandCompleted)
		if len(desk.news) != 0 {
			t.Errorf("%d more news, want none", len(desk.news))
		}
	})
}

func TestTheAgentThatLeftIsNotWaitedFor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		desk.start(t)
		desk.Release(commandOwner)
		desk.passes(time.Hour)
		desk.prints(t, "still there\r\n")
		if len(desk.news) != 0 || len(desk.WaitingCommands()) != 0 {
			t.Errorf("%d news, want none", len(desk.news))
		}
		close(desk.says)
	})
}

func TestAClosedSessionIsNotWatched(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newWatchedDesk(t)
		desk.start(t)
		if err := desk.Close(t.Context(), commandOwner, desk.id); err != nil {
			t.Fatal(err)
		}
		desk.passes(time.Hour)
		if len(desk.news) != 0 || len(desk.WaitingCommands()) != 0 {
			t.Errorf("%d news, want none", len(desk.news))
		}
		close(desk.says)
	})
}
