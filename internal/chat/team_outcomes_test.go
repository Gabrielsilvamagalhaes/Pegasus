package chat_test

import (
	"context"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
)

type outcomesFixture struct {
	*teamFixture
	outcomes chan chat.Outcome
}

func newOutcomes(t *testing.T, agents int) *outcomesFixture {
	t.Helper()
	f := &outcomesFixture{outcomes: make(chan chat.Outcome, 99), teamFixture: newTeam(t)}
	f.OnOutcome(func(outcome chat.Outcome) { f.outcomes <- outcome })
	if agents > 1 {
		f.SetSeveral(true)
	}
	for range agents - 1 {
		if _, err := f.OpenAgent(); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *outcomesFixture) next(t *testing.T) chat.Outcome {
	t.Helper()
	select {
	case outcome := <-f.outcomes:
		return outcome
	case <-time.After(enough):
		t.Fatalf("no outcome; the agents are %+v", f.Status())
		return chat.Outcome{}
	}
}

// expectNone gives an outcome that must not come the time to.
func (f *outcomesFixture) expectNone(t *testing.T) {
	t.Helper()
	select {
	case outcome := <-f.outcomes:
		t.Errorf("told of %+v, want nothing", outcome)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestTheEndOfWhatTheUserAskedIsToldWithItsServer(t *testing.T) {
	f := newOutcomes(t, 1)
	message := chat.Message{Text: "Is it full?", Place: chat.Place{HostID: "h1", HostName: "web-1"}}
	if err := f.Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	want := chat.Outcome{Kind: chat.OutcomeFinished, Agent: 1, Title: "Is it full?", HostName: "web-1"}
	if got := f.next(t); got != want {
		t.Errorf("told of %+v, want %+v", got, want)
	}
	f.expectNone(t)
}

func TestAnAnswerThatEndsEarlyIsToldWithItsReason(t *testing.T) {
	f := newOutcomes(t, 2)
	f.ask(t, 2, chattest.AskLimit)
	got := f.next(t)
	if got.Kind != chat.OutcomeFailed || got.Agent != 2 || !got.IsOneOfSeveral {
		t.Errorf("told of %+v", got)
	}
	if got.Failure == nil || got.Failure.Kind != chat.FailureLimit {
		t.Errorf("Failure = %+v, want %s", got.Failure, chat.FailureLimit)
	}
}

func TestWhatTheUserStoppedIsNotTold(t *testing.T) {
	for name, stop := range map[string]func(*chat.Team){"one": (*chat.Team).Stop, "all": (*chat.Team).StopAll} {
		t.Run(name, func(t *testing.T) {
			f := newOutcomes(t, 1)
			f.ask(t, 1, chattest.AskSlow)
			f.waitState(t, 1, chat.AgentWorking)
			stop(f.Team)
			f.waitState(t, 1, chat.AgentStopped)
			f.expectNone(t)
		})
	}
}

func TestWorkBetweenAgentsIsToldOnceWithTheAnswerForTheUser(t *testing.T) {
	f := newOutcomes(t, 2)
	f.ask(t, 2, chattest.AskSlow)
	f.ask(t, 1, "hello")
	// Agent 1 answers at once, so what it asks agent 2 after that is for the next question.
	if got := f.next(t); got.Agent != 1 {
		t.Fatalf("told of %+v, want agent 1", got)
	}
	f.write(t, 1, 2, "Later, please.")
	f.ask(t, 1, "And now?")
	f.waitState(t, 1, chat.AgentWaiting)
	f.expectNone(t)
	f.chatOf(t, 2)
	f.Stop()
	f.waitState(t, 2, chat.AgentStopped)
	f.ask(t, 2, "ok")
	if got := f.next(t); got.Agent != 2 {
		t.Errorf("told of %+v, want what the user asked agent 2", got)
	}
	// Agent 2 reads the message now, and its answer wakes agent 1.
	if got := f.next(t); got.Agent != 1 || got.Kind != chat.OutcomeFinished {
		t.Errorf("told of %+v, want the end of agent 1", got)
	}
	f.expectNone(t)
}

func TestAPauseIsToldOnce(t *testing.T) {
	f := newOutcomes(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.ask(t, 2, chattest.AskSlow)
	for range chat.MaxUnattendedMessages + 2 {
		f.write(t, 1, 2, "more")
	}
	if got := f.next(t); got.Kind != chat.OutcomePaused || got.Agent != 2 {
		t.Errorf("told of %+v, want the pause with the agent in front", got)
	}
	f.expectNone(t)
}

func TestWhatTheUserAskedBeforeARestartIsToldOnceItIsDone(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 2)
	message := chat.Message{Text: chattest.AskSlow, Place: chat.Place{HostID: "h1", HostName: "web-1"}}
	if err := first.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	first.wait(t, "answer", func() bool { return len(first.Current().Items) == 2 })
	first.Close()

	again, _ := computer.start(t)
	f := &outcomesFixture{outcomes: make(chan chat.Outcome, 99), teamFixture: again}
	f.OnOutcome(func(outcome chat.Outcome) { f.outcomes <- outcome })
	f.expectNone(t)
	if err := f.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := f.next(t); got.Kind != chat.OutcomeFinished || got.Agent != 2 || got.HostName != "web-1" {
		t.Errorf("told of %+v, want the end of agent 2 for web-1", got)
	}
}
