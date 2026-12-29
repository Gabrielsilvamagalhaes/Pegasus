//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// commandSilence has the commands of a desk fall silent only when the test says so.
//
// With a short CommandLimits.Quiet on the clock of the system, a call returned whenever the
// server took longer than that to start a program, to have sudo ask or to check a password,
// and the test went on before the question was there.
type commandSilence struct {
	desk  *commandDesk
	clock *sessiontest.FakeCommandClock
}

// onStillClock is for the sessions that are opened from now on. A listener of
// OnCommandWaiting takes the clock too, so it comes after this. No call returns early
// because CommandLimits.Run is short.
func (d *commandDesk) onStillClock() *commandSilence {
	silence := &commandSilence{desk: d, clock: &sessiontest.FakeCommandClock{}}
	d.sessions.WithCommandLimits(session.CommandLimits{}).WithCommandClock(silence.clock)
	return silence
}

// waits runs a command that then waits for input with the last line shown.
func (s *commandSilence) waits(t *testing.T, command, lastLine string) mcp.RunCommandOutput {
	t.Helper()
	return s.expectWaiting(t, s.desk.startRun(t, command), lastLine)
}

// expectWaiting has the command fall silent with the last line shown, and wants the call to
// say that it may wait.
func (s *commandSilence) expectWaiting(t *testing.T, results <-chan *mcpsdk.CallToolResult, lastLine string) mcp.RunCommandOutput {
	t.Helper()
	s.awaitLastLine(t, lastLine)
	s.passUntil(t, "the call to return", func() bool { return len(results) != 0 })
	output := s.desk.output(t, results)
	if output.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(output.Output, lastLine) {
		t.Fatalf("the call returned %+v, want the command waiting at %q", output, lastLine)
	}
	return output
}

// awaitLastLine asks the agent, which reads nothing of a shell under sudo before Pegasus
// knows that sudo read the password.
func (s *commandSilence) awaitLastLine(t *testing.T, lastLine string) {
	t.Helper()
	check(t, WaitFor(t.Context(), fmt.Sprintf("the command to wait at %q", lastLine), func(context.Context) error {
		output := mcp.RunCommandOutput{}
		failure := s.desk.call(t, mcp.RunCommandOutputName, mcp.ReadCommandInput{SessionID: s.desk.id}, &output)
		if output.Status != mcp.StatusRunning || !strings.HasSuffix(output.Output, lastLine) {
			return fmt.Errorf("got %+v %s", output, failure)
		}
		return nil
	}))
}

// expectNews has time pass until the session tells whether its command waits. The call can
// return before that: both watch the command, each with an alarm of its own.
func (s *commandSilence) expectNews(t *testing.T, news <-chan session.CommandWaiting) session.CommandWaiting {
	t.Helper()
	s.passUntil(t, "news of the command", func() bool { return len(news) != 0 })
	return <-news
}

// passUntil moves the clock from alarm to alarm. Once is not enough: the session reads the
// clock and sets its alarm in two steps. It goes no further than that, as a notice that is
// 30 seconds old by this clock notifies nobody.
func (s *commandSilence) passUntil(t *testing.T, awaited string, isDone func() bool) {
	t.Helper()
	check(t, WaitFor(t.Context(), awaited, func(context.Context) error {
		if isDone() {
			return nil
		}
		s.clock.AdvanceToAlarm()
		return errors.New("not yet")
	}))
}

// cue is what a command waits for without reading its terminal. The command goes on once the
// test has seen enough, where a sleep would end in the middle of a slow test.
type cue struct {
	server *Server
	file   string
}

func newCue(server *Server) cue {
	return cue{server: server, file: "/tmp/cue-" + rand.Text()}
}

// awaited is the part of the command that waits.
func (c cue) awaited() string {
	return "until [ -e " + c.file + " ]; do sleep 0.1; done"
}

func (c cue) give(t *testing.T) {
	t.Helper()
	c.server.Exec(t.Context(), t, "touch", c.file)
}
