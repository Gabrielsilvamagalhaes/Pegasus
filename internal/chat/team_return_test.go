package chat_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
)

// workedTogether has agent 1, and agent 2 that it opened with an engine of its own, both
// done. It returns their chats.
func workedTogether(t *testing.T) (f *teamFixture, first, second chat.ID) {
	t.Helper()
	f = teamWithDoor(t)
	f.openFromFirst(t, chat.NewAgent{Work: "Compare", Message: "Which release?", Engine: &chat.Engine{Model: "haiku"}})
	f.waitState(t, 2, chat.AgentDone)
	f.wait(t, "answer to agent 1", func() bool { return len(f.received(t, 1)) == 1 })
	f.waitState(t, 1, chat.AgentDone)
	second = f.chatOf(t, 2).ID
	return f, f.chatOf(t, 1).ID, second
}

// leave closes agent 2 and begins another chat in agent 1.
func (f *teamFixture) leave(t *testing.T) {
	t.Helper()
	if _, err := f.CloseAgent(2); err != nil {
		t.Fatal(err)
	}
	f.New()
}

func (f *teamFixture) expectTogether(t *testing.T, first, second chat.ID) {
	t.Helper()
	if got := f.chatOf(t, 1).ID; got != first {
		t.Errorf("agent 1 has chat %q, want %q", got, first)
	}
	if got := f.chatOf(t, 2).ID; got != second {
		t.Errorf("agent 2 has chat %q, want %q", got, second)
	}
	if got := f.second(t); got.OpenedBy != 1 || got.OwnEngine == nil || got.OwnEngine.Model != "haiku" {
		t.Errorf("agent 2 came back as %+v", got)
	}
}

func TestAnEarlierChatBringsItsAgentsBack(t *testing.T) {
	f, first, second := workedTogether(t)
	f.leave(t)
	started := len(f.programs.Started(t))
	opened, err := f.Open(t.Context(), first)
	if err != nil || opened.ID != first || len(opened.Items) == 0 {
		t.Fatalf("Open() = %+v, %v", opened, err)
	}
	if got := f.Status(); got.Front != 1 || !slices.Equal(got.CameBack, []chat.AgentNumber{2}) || got.IsResting {
		t.Errorf("status = %+v", got)
	}
	f.expectTogether(t, first, second)
	f.expectStates(t, chat.AgentDone, chat.AgentDone)
	if got := len(f.programs.Started(t)); got != started {
		t.Errorf("started %d before the user wrote", got-started)
	}
	f.ask(t, 1, "go on")
	if got := f.Status().CameBack; len(got) != 0 {
		t.Errorf("CameBack = %v after the user wrote", got)
	}
}

func TestTheChatOfTheOtherAgentBringsBothBackToo(t *testing.T) {
	f, first, second := workedTogether(t)
	f.leave(t)
	if opened, err := f.Open(t.Context(), second); err != nil || opened.Agent != 2 {
		t.Fatalf("Open() = agent %d, %v", opened.Agent, err)
	}
	if got := f.Status(); got.Front != 2 || !slices.Equal(got.CameBack, []chat.AgentNumber{1}) {
		t.Errorf("status = %+v", got)
	}
	f.expectTogether(t, first, second)
}

func TestAnOpenChatTakesBackWhoIsMissingAndEndsNobody(t *testing.T) {
	f, first, second := workedTogether(t)
	if _, err := f.CloseAgent(2); err != nil {
		t.Fatal(err)
	}
	f.ask(t, 1, chattest.AskSlow)
	f.waitState(t, 1, chat.AgentWorking)
	if opened, err := f.Open(t.Context(), second); err != nil || opened.ID != second {
		t.Fatalf("Open() = %+v, %v", opened, err)
	}
	f.expectStates(t, chat.AgentWorking, chat.AgentDone)
	f.expectTogether(t, first, second)
}

func TestWorkEndsForAnEarlierChatOnlyOnceTheUserAgreed(t *testing.T) {
	f, first, second := workedTogether(t)
	f.leave(t)
	told := &outcomesFixture{teamFixture: f, outcomes: make(chan chat.Outcome, 9)}
	f.OnOutcome(func(outcome chat.Outcome) { told.outcomes <- outcome })
	f.ask(t, 1, chattest.AskSlow)
	f.waitState(t, 1, chat.AgentWorking)
	if _, err := f.Open(t.Context(), first); !errors.Is(err, chat.ErrAgentsWorking) {
		t.Errorf("Open() error = %v", err)
	}
	f.expectStates(t, chat.AgentWorking)
	if _, err := f.OpenInstead(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	f.expectTogether(t, first, second)
	// The user ended that work, so it is no news for them.
	told.expectNone(t)
}

func TestAnEarlierChatComesAloneWithoutSeveralAgents(t *testing.T) {
	f, first, _ := workedTogether(t)
	f.leave(t)
	f.SetSeveral(false)
	if opened, err := f.Open(t.Context(), first); err != nil || opened.ID != first {
		t.Errorf("Open() = %+v, %v", opened, err)
	}
	if got := f.Status(); len(got.Agents) != 1 || len(got.CameBack) != 0 {
		t.Errorf("status = %+v", got)
	}
}

func TestAnAgentThatIsGoneDoesNotHoldUpTheOther(t *testing.T) {
	f, first, _ := workedTogether(t)
	f.leave(t)
	f.store.FailWith(errors.New("disk full"))
	if _, err := f.Open(t.Context(), first); err == nil {
		t.Error("Open() of a store that fails: no error")
	}
	f.expectStates(t, chat.AgentReady)
}

func TestWhatNobodyReadComesAlongToTheEarlierChat(t *testing.T) {
	f, first, _ := workedTogether(t)
	f.leave(t)
	f.ask(t, 1, chattest.AskInSteps)
	f.waitState(t, 1, chat.AgentWorking)
	f.ask(t, 1, "leave the logs alone")
	opened, err := f.OpenInstead(t.Context(), first)
	if err != nil || len(opened.Waiting) != 1 || !opened.Waiting[0].IsReturned {
		t.Fatalf("OpenInstead() = %+v, %v; want the message back", opened.Waiting, err)
	}
	if back, err := f.TakeBack(t.Context(), opened.Waiting[0].ID); err != nil || back.Text != "leave the logs alone" {
		t.Errorf("TakeBack() = %+v, %v", back, err)
	}
}
