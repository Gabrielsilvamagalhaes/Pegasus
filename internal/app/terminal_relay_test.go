package app

import (
	"context"
	"math"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const relayedID session.ID = "relayed"

func newRelayFixture() (*terminalRelay, *FakeTerminalEvents) {
	events := newFakeTerminalEvents()
	relay := newTerminalRelay(events)
	relay.SessionOpened(relayedID)
	return relay, events
}

func TestRelayHoldsOutputUntilCreditIsGranted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		relay, events := newRelayFixture()
		go relay.SessionOutput(t.Context(), relayedID, []byte("first"))
		synctest.Wait()
		if len(events.Outputs) != 0 {
			t.Fatal("output was emitted without credit")
		}
		relay.grantCredit(relayedID, 1)
		if got := <-events.Outputs; string(got.Chunk) != "first" || got.SessionID != relayedID {
			t.Errorf("output = %+v, want %q from %q", got, "first", relayedID)
		}
	})
}

func TestRelayPausesWhenCreditRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		relay, events := newRelayFixture()
		relay.grantCredit(relayedID, 3)
		relay.SessionOutput(t.Context(), relayedID, []byte("12345"))
		go relay.SessionOutput(t.Context(), relayedID, []byte("next"))
		relay.grantCredit(relayedID, 2) // back to zero: still nothing to spend
		synctest.Wait()
		if len(events.Outputs) != 1 {
			t.Fatalf("%d chunks were emitted, want 1", len(events.Outputs))
		}
		relay.grantCredit(relayedID, 1)
		synctest.Wait()
		if len(events.Outputs) != 2 {
			t.Errorf("%d chunks were emitted after a new grant, want 2", len(events.Outputs))
		}
	})
}

func TestRelayCopiesChunksTheSessionReuses(t *testing.T) {
	relay, events := newRelayFixture()
	relay.grantCredit(relayedID, 10)
	buffer := []byte("kept")
	relay.SessionOutput(t.Context(), relayedID, buffer)
	copy(buffer, "lost")
	if got := <-events.Outputs; string(got.Chunk) != "kept" {
		t.Errorf("chunk = %q, want %q", got.Chunk, "kept")
	}
}

func TestRelayReportsEndOnlyOnceTheFrontendListens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		relay, events := newRelayFixture()
		go relay.SessionEnded(t.Context(), relayedID, session.EndExited)
		synctest.Wait()
		if len(events.Endings) != 0 {
			t.Fatal("the end was reported before any credit")
		}
		relay.grantCredit(relayedID, 1)
		if got := <-events.Endings; got.Reason != session.EndExited {
			t.Errorf("reason = %q, want %q", got.Reason, session.EndExited)
		}
	})
}

func TestRelayStopsWaitingWhenTheSessionIsClosed(t *testing.T) {
	relay, events := newRelayFixture()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	relay.SessionOutput(ctx, relayedID, []byte("dropped"))
	relay.SessionEnded(ctx, relayedID, session.EndClosed)
	relay.grantCredit(relayedID, 1) // a late grant must not panic
	if len(events.Outputs) != 0 || len(events.Endings) != 1 {
		t.Errorf("%d outputs and %d endings, want 0 and 1", len(events.Outputs), len(events.Endings))
	}
}

func TestRelaySurvivesGrantsLargerThanTheBalanceCanHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		relay, events := newRelayFixture()
		relay.grantCredit(relayedID, math.MaxInt)
		relay.grantCredit(relayedID, math.MaxInt)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go relay.SessionOutput(ctx, relayedID, []byte("flows"))
		synctest.Wait()
		if len(events.Outputs) != 1 {
			t.Error("output is held back after two maximum grants")
		}
	})
}

func TestEndedEventNarrowsAnUnansweredServerToALostConnection(t *testing.T) {
	cases := map[session.EndReason]TerminalEnded{
		session.EndNoReply:        {SessionID: "a", Reason: session.EndConnectionLost, Unanswered: true},
		session.EndConnectionLost: {SessionID: "a", Reason: session.EndConnectionLost},
		session.EndExited:         {SessionID: "a", Reason: session.EndExited},
	}
	for reason, want := range cases {
		if got := endedEvent("a", reason); got != want {
			t.Errorf("endedEvent(%q) = %+v, want %+v", reason, got, want)
		}
	}
}

func TestRelayKeepsMarksWithTheirChunk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		relay, events := newRelayFixture()
		marks := []session.Mark{{Offset: 2, Kind: session.MarkLineStarted}}
		// A mark can come without any output, and still waits for its turn.
		go relay.SessionMarkedOutput(t.Context(), relayedID, nil, marks)
		synctest.Wait()
		if len(events.Outputs) != 0 {
			t.Fatal("marks were emitted without credit")
		}
		relay.grantCredit(relayedID, 1)
		if got := <-events.Outputs; len(got.Chunk) != 0 || !slices.Equal(got.Marks, marks) {
			t.Errorf("output = %+v, want the marks alone", got)
		}
	})
}
