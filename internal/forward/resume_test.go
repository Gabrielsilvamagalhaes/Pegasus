package forward_test

import (
	"net"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward/forwardtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// lostForward runs one forward through a session and ends that.
func lostForward(t *testing.T, carrier session.ID) (*forward.Runner, *recorder, forward.Forward) {
	t.Helper()
	first, heard, one := forwardtest.NewFakeTunnel(), &recorder{}, saved(t)
	first.ID = carrier
	sessions := &forwardtest.FakeSessions{Tunnel: first}
	runner := forward.NewRunner(&net.ListenConfig{}, sessions, heard.notify)
	t.Cleanup(runner.Close)
	if err := runner.Start(t.Context(), one); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	first.End()
	heard.await(t, forward.StateStopped, "")
	sessions.Tunnel = forwardtest.NewFakeTunnel()
	return runner, heard, one
}

func TestAForwardOfALostSessionStartsAgainOnce(t *testing.T) {
	runner, heard, one := lostForward(t, "old")
	runner.Resume(t.Context(), "another")
	if got := runner.Statuses(); len(got) != 0 {
		t.Fatalf("Statuses() = %+v after another session came back, want none", got)
	}
	runner.Resume(t.Context(), "old")
	heard.await(t, forward.StateActive, "")
	runner.Stop(one.ID)
	runner.Resume(t.Context(), "old")
	if got := runner.Statuses(); len(got) != 0 {
		t.Errorf("Statuses() = %+v, want the forward that the user stopped to stay so", got)
	}
}

func TestAForwardTheUserStoppedOrDeletedMeanwhileStaysSo(t *testing.T) {
	runner, _, one := lostForward(t, "old")
	runner.Stop(one.ID)
	runner.Resume(t.Context(), "old")
	if got := runner.Statuses(); len(got) != 0 {
		t.Errorf("Statuses() = %+v, want none", got)
	}
}

func TestAForwardThroughNoSessionInParticularIsNotResumed(t *testing.T) {
	runner, _, _ := lostForward(t, "")
	runner.Resume(t.Context(), "")
	if got := runner.Statuses(); len(got) != 0 {
		t.Errorf("Statuses() = %+v, want none", got)
	}
}
