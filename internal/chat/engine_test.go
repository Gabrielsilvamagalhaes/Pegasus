package chat_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

func (f *fixture) askWith(t *testing.T, engine chat.Engine, text string) chat.Snapshot {
	t.Helper()
	if err := f.chats.Send(context.Background(), chat.Message{Text: text, Engine: engine}); err != nil {
		t.Fatalf("Send(%q) error = %v", text, err)
	}
	return f.waitFor(t, "end of the answer to "+text, isIdle)
}

// valueOf returns what follows an option, or empty without it.
func valueOf(args []string, option string) string {
	if at := slices.Index(args, option); at >= 0 && at+1 < len(args) {
		return args[at+1]
	}
	return ""
}

func TestAnotherEngineTakesOverTheSameChat(t *testing.T) {
	f := newFixture(t)
	sonnet := chat.Engine{Model: "sonnet", Effort: "low"}
	f.ask(t, "one")
	f.askWith(t, sonnet, "two")
	f.askWith(t, sonnet, "three")
	got := f.askWith(t, chat.Engine{Model: "claude-opus-5-6[1m]"}, "four")
	if got.Failure != nil || len(got.Items) != 8 {
		t.Fatalf("chat = %+v", got)
	}
	started := f.programs.Started(t)
	if len(started) != 3 {
		t.Fatalf("%d processes, want one for each engine", len(started))
	}
	want := []struct{ model, effort, resumed string }{
		{"", "", ""}, {"sonnet", "low", string(got.ID)}, {"claude-opus-5-6[1m]", "", string(got.ID)},
	}
	for index, args := range started {
		if valueOf(args, "--model") != want[index].model || valueOf(args, "--effort") != want[index].effort ||
			valueOf(args, "--resume") != want[index].resumed {
			t.Errorf("process %d has %q, want %+v", index, args, want[index])
		}
	}
}

func TestSendRefusesAnEngineThatIsAnOption(t *testing.T) {
	f := newFixture(t)
	for _, engine := range []chat.Engine{{Model: "--dangerously-skip-permissions"}, {Effort: "high low"}, {Model: "a\nb"}} {
		err := f.chats.Send(context.Background(), chat.Message{Text: "hi", Engine: engine})
		if !errors.Is(err, chat.ErrInvalidEngine) {
			t.Errorf("Send() with %+v: error = %v, want ErrInvalidEngine", engine, err)
		}
	}
	if started := f.programs.Started(t); len(started) != 0 {
		t.Errorf("started %q", started)
	}
}

func (f *teamFixture) lastModel(t *testing.T) string {
	t.Helper()
	started := f.programs.Started(t)
	return valueOf(started[len(started)-1], "--model")
}

func TestTheEngineCountsForEveryAgent(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	if err := f.Send(context.Background(), chat.Message{Text: "again", Engine: chat.Engine{Model: "haiku"}}); err != nil {
		t.Fatal(err)
	}
	f.waitState(t, 1, chat.AgentDone)
	// The user never wrote to the other two, and the last one was opened after the choice.
	if _, err := f.OpenAgent(); err != nil {
		t.Fatal(err)
	}
	for _, number := range []chat.AgentNumber{2, 3} {
		before := len(f.programs.Started(t))
		f.write(t, 1, number, "look at the disk")
		f.wait(t, "process of agent "+number.String(), func() bool { return len(f.programs.Started(t)) > before })
		if model := f.lastModel(t); model != "haiku" {
			t.Errorf("agent %d was woken with the model %q, want haiku", number, model)
		}
	}
}
