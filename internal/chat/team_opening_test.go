package chat_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
)

// teamWithDoor has one agent, which was asked something, so it can open others.
func teamWithDoor(t *testing.T) *teamFixture {
	t.Helper()
	f := newTeam(t)
	f.SetSeveral(true)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	return f
}

// openFromFirst has agent 1 open another.
func (f *teamFixture) openFromFirst(t *testing.T, asked chat.NewAgent) chat.OpenedAgent {
	t.Helper()
	opened, err := f.doors.Of(1).Open(asked)
	if err != nil {
		t.Fatalf("agent 1 opens one: %v", err)
	}
	return opened
}

// second returns agent 2, which is the first that agent 1 opens.
func (f *teamFixture) second(t *testing.T) chat.Agent {
	t.Helper()
	agents := f.Status().Agents
	at := slices.IndexFunc(agents, func(agent chat.Agent) bool { return agent.Number == 2 })
	if at < 0 {
		t.Fatalf("no agent 2 among %+v", agents)
	}
	return agents[at]
}

func TestAnAgentOpensAnotherOneWithItsWorkAndEngine(t *testing.T) {
	f := teamWithDoor(t)
	small := chat.Engine{Model: "haiku", Effort: "low"}
	opened := f.openFromFirst(t, chat.NewAgent{Work: "Compare the servers", Message: "Which release is it?", Engine: &small})
	if opened != (chat.OpenedAgent{Number: 2, Delivery: chat.DeliverySent}) {
		t.Errorf("Open() = %+v", opened)
	}
	if got := f.Status().Front; got != 1 {
		t.Errorf("agent %d is in front, want the user to stay at 1", got)
	}
	got := f.second(t)
	if got.Title != "Compare the servers" || got.OpenedBy != 1 || got.OwnEngine == nil || *got.OwnEngine != small {
		t.Errorf("the opened agent is %+v", got)
	}
	f.waitState(t, 2, chat.AgentDone)
	f.wait(t, "answer to agent 1", func() bool { return len(f.received(t, 1)) == 1 })
	args := strings.Join(f.programs.Started(t)[1], " ")
	for _, want := range []string{"--model haiku", "--effort low", "You are Agent 2", "Only the user can open or close one"} {
		if !strings.Contains(args, want) {
			t.Errorf("the opened agent is started without %q", want)
		}
	}
	if first := strings.Join(f.programs.Started(t)[0], " "); !strings.Contains(first, "open_agent") {
		t.Error("the agent of the user does not hear that it can open others")
	}
}

func TestWhatAnAgentCannotOpen(t *testing.T) {
	ask := chat.NewAgent{Message: chattest.AskSlow}
	cases := map[string]struct {
		before func(t *testing.T, f *teamFixture)
		from   chat.AgentNumber
		asked  chat.NewAgent
		want   error
	}{
		"without work": {from: 1, want: chat.ErrEmptyMessage},
		"with an engine that is an option": {
			from: 1, asked: chat.NewAgent{Message: "hi", Engine: &chat.Engine{Model: "--resume"}}, want: chat.ErrInvalidEngine,
		},
		"while the user has it off": {
			before: func(_ *testing.T, f *teamFixture) { f.SetOpening(false) }, from: 1, asked: ask, want: chat.ErrOpeningOff,
		},
		"after the user stopped all": {
			before: func(_ *testing.T, f *teamFixture) { f.StopAll() }, from: 1, asked: ask, want: chat.ErrAgentStopped,
		},
		"as one that was opened itself": {
			before: func(t *testing.T, f *teamFixture) {
				f.openFromFirst(t, ask)
				f.wait(t, "door of agent 2", func() bool { return f.doors.Of(2) != nil })
			}, from: 2, asked: ask, want: chat.ErrOpenedAgent,
		},
		"as the fifth": {
			before: func(t *testing.T, f *teamFixture) {
				for range chat.MaxAgents - 1 {
					f.openFromFirst(t, ask)
				}
			}, from: 1, asked: ask, want: chat.ErrTooManyAgents,
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := teamWithDoor(t)
			if test.before != nil {
				test.before(t, f)
			}
			if _, err := f.doors.Of(test.from).Open(test.asked); !errors.Is(err, test.want) {
				t.Errorf("Open() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestTheUserChangesTheEngineOfAnOpenedAgentAlone(t *testing.T) {
	f := teamWithDoor(t)
	f.openFromFirst(t, chat.NewAgent{Message: "hi", Engine: &chat.Engine{Model: "haiku"}})
	f.waitState(t, 2, chat.AgentDone)
	f.chatOf(t, 2)
	asked := chat.Message{Text: "again", Engine: chat.Engine{Model: "sonnet", Effort: "high"}}
	if err := f.Send(t.Context(), asked); err != nil {
		t.Fatal(err)
	}
	if got := f.second(t).OwnEngine; got == nil || *got != asked.Engine {
		t.Errorf("engine of agent 2 = %+v", got)
	}
	if got := f.doors.Of(1).UserEngine(); got != (chat.Engine{}) {
		t.Errorf("the engine of the user became %+v", got)
	}
	f.waitState(t, 2, chat.AgentDone)
	if err := f.ChooseEngine(2, chat.Engine{Model: "opus"}); err != nil || f.second(t).OwnEngine.Model != "opus" {
		t.Errorf("ChooseEngine() = %v, engine %+v", err, f.second(t).OwnEngine)
	}
	if err := f.ChooseEngine(4, chat.Engine{}); !errors.Is(err, chat.ErrUnknownAgent) {
		t.Errorf("ChooseEngine() of nobody: %v", err)
	}
	if err := f.ChooseEngine(2, chat.Engine{Model: "--x"}); !errors.Is(err, chat.ErrInvalidEngine) {
		t.Errorf("ChooseEngine() of an option: %v", err)
	}
}

func TestTheUserBringsBackAnAgentTheyClosed(t *testing.T) {
	f := teamWithDoor(t)
	small := chat.Engine{Model: "haiku"}
	f.openFromFirst(t, chat.NewAgent{Work: "Compare", Message: "Which release?", Engine: &small})
	f.waitState(t, 2, chat.AgentDone)
	before := f.chatOf(t, 2)
	if _, err := f.CloseAgent(2); err != nil {
		t.Fatal(err)
	}
	if got := f.Status().Closed; !slices.Equal(got, []chat.AgentNumber{2}) {
		t.Errorf("Closed = %v", got)
	}
	if _, err := f.doors.Of(1).Write(2, "again"); !errors.Is(err, chat.ErrAgentClosed) {
		t.Errorf("Write() to a closed agent: %v", err)
	}
	if opened, err := f.OpenAgent(); err != nil || opened.Agent != 3 {
		t.Errorf("OpenAgent() = agent %d, %v; want the number of the closed one left alone", opened.Agent, err)
	}
	back, err := f.ReopenAgent(t.Context(), 2)
	if err != nil || back.Agent != 2 || back.ID != before.ID || len(back.Items) != len(before.Items) {
		t.Fatalf("ReopenAgent() = %+v, %v; want %+v", back, err, before)
	}
	got := f.second(t)
	if got.OpenedBy != 1 || got.OwnEngine == nil || *got.OwnEngine != small || got.State != chat.AgentDone {
		t.Errorf("the agent came back as %+v", got)
	}
	if left := f.Status().Closed; len(left) != 0 {
		t.Errorf("Closed = %v after it came back", left)
	}
	if _, err := f.ReopenAgent(t.Context(), 2); !errors.Is(err, chat.ErrUnknownAgent) {
		t.Errorf("ReopenAgent() of an open one: %v", err)
	}
}

func TestADeletedChatDoesNotComeBack(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 2, "hello")
	f.waitState(t, 2, chat.AgentDone)
	id := f.Current().ID
	if _, err := f.CloseAgent(2); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if got := f.Status().Closed; len(got) != 0 {
		t.Errorf("Closed = %v", got)
	}
}
