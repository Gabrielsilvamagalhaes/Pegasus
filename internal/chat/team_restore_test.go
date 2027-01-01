package chat_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// computer is what outlives Pegasus.
type computer struct {
	disk
	database *sqlitedb.Database
}

func newComputer(t *testing.T) *computer {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), chat.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return &computer{database: database, disk: newDisk(t)}
}

// start opens Pegasus with what was left the last time.
func (c *computer) start(t *testing.T) (*teamFixture, *chat.Reopening) {
	t.Helper()
	f := newTeamOn(t, c.disk)
	chat.NewSeveralSetting(t.Context(), c.database, f.Team)
	return f, chat.NewReopening(t.Context(), c.database, f.Team)
}

// startSeveral opens Pegasus for the first time with as many agents.
func (c *computer) startSeveral(t *testing.T, count int) *teamFixture {
	t.Helper()
	f := newTeamOn(t, c.disk)
	if err := chat.NewSeveralSetting(t.Context(), c.database, f.Team).Set(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	chat.NewReopening(t.Context(), c.database, f.Team)
	for range count - 1 {
		if _, err := f.OpenAgent(); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *teamFixture) states() []chat.AgentState {
	states := []chat.AgentState{}
	for _, agent := range f.Status().Agents {
		states = append(states, agent.State)
	}
	return states
}

func (f *teamFixture) expectStates(t *testing.T, wanted ...chat.AgentState) {
	t.Helper()
	if states := f.states(); !slices.Equal(states, wanted) {
		t.Errorf("states = %q, want %q", states, wanted)
	}
}

func TestTheAgentsComeBackAndNothingStarts(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 3)
	first.ask(t, 2, "two")
	first.waitState(t, 2, chat.AgentDone)
	first.ask(t, 3, chattest.AskSlow)
	first.chatOf(t, 2)
	first.Close()
	before := len(first.programs.Started(t))

	next, _ := computer.start(t)
	next.expectStates(t, chat.AgentReady, chat.AgentDone, chat.AgentCutOff)
	status := next.Status()
	if status.Front != 2 || !status.IsResting || status.Agents[1].Title != "two" {
		t.Errorf("status = %+v", status)
	}
	if items := next.Current().Items; len(items) != 2 {
		t.Errorf("the chat in front has %+v", items)
	}
	if started := next.programs.Started(t); len(started) != before {
		t.Errorf("started %d before the user said so", len(started)-before)
	}
}

func TestAnAgentThatWasCutOffGoesOnWhenTheUserLetsIt(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 2)
	first.ask(t, 2, chattest.AskSlow)
	first.wait(t, "answer", func() bool { return len(first.Current().Items) == 2 })
	first.Close()

	next, _ := computer.start(t)
	if err := next.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	next.waitState(t, 2, chat.AgentDone)
	letters := next.received(t, 2)
	if len(letters) != 1 || next.Status().IsResting || next.Current().IsCutOff {
		t.Errorf("letters = %q, status = %+v", letters, next.Status())
	}
	if started := next.programs.Started(t); len(started) != 2 || !slices.Contains(started[1], "--resume") {
		t.Errorf("started %q, want the one chat to go on", started)
	}
}

// Claude Code may not have the message when everything ended right after it was sent.
func TestAQuestionWithoutAnAnswerIsAskedAgain(t *testing.T) {
	computer := newComputer(t)
	summary := chat.Summary{ID: "c", Title: "How full?"}
	question := chat.Item{Kind: chat.KindUser, State: chat.StateDone, Text: "How full?"}
	if err := computer.store.Save(t.Context(), summary, []chat.Item{question}); err != nil {
		t.Fatal(err)
	}
	f := newTeamOn(t, computer.disk)
	f.Restore(t.Context(), []chat.SavedAgent{{Number: 1, ChatID: "c", IsCutOff: true}})
	if err := f.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.waitState(t, 1, chat.AgentDone)
	if said := f.Current().Items[2].Text; !hasAll(said, "Pegasus closed", "|How full?") {
		t.Errorf("the agent heard %q", said)
	}
}

func TestAMessageOfTheUserWakesOnlyThatAgent(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 2)
	for _, number := range []chat.AgentNumber{1, 2} {
		first.ask(t, number, chattest.AskSlow)
		first.wait(t, "answer", func() bool { return len(first.Current().Items) == 2 })
	}
	first.Close()
	f, _ := computer.start(t)
	f.ask(t, 2, "only look")
	f.waitState(t, 2, chat.AgentDone)
	f.expectStates(t, chat.AgentCutOff, chat.AgentDone)
	items := f.Current().Items
	if said := items[len(items)-1].Text; !hasAll(said, "Pegasus closed", "|only look") {
		t.Errorf("the agent heard %q, want that it was cut off too", said)
	}
	if delivery := f.write(t, 2, 1, "Go on!"); delivery != chat.DeliveryHeld {
		t.Errorf("a message to an agent that rests is %q", delivery)
	}
}

func TestLettersAndWhoWaitsComeBack(t *testing.T) {
	f := newTeam(t)
	f.SetSeveral(true)
	f.Restore(t.Context(), []chat.SavedAgent{
		{Number: 1, ChatID: "gone", IsFront: true, Awaits: []chat.AgentNumber{3, 4}},
		{Number: 3, ChatID: "gone too", Letters: []chat.SavedLetter{{From: 1, Text: "Which release?", WantsAnswer: true}}},
	})
	f.expectStates(t, chat.AgentWaiting, chat.AgentPaused)
	if waits := f.Status().Agents[0].WaitsFor; !slices.Equal(waits, []chat.AgentNumber{3}) {
		t.Errorf("agent 1 waits for %v, and 4 did not come back", waits)
	}
	if err := f.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.wait(t, "answer of agent 3", func() bool { return len(f.received(t, 1)) == 1 })
}

func TestAnAnswerThatWasNotOnItsWayIsSent(t *testing.T) {
	left := newDisk(t)
	answer := chat.Item{Kind: chat.KindAgent, State: chat.StateDone, Text: "0.18 s"}
	if err := left.store.Save(t.Context(), chat.Summary{ID: "b", Title: "b"}, []chat.Item{answer}); err != nil {
		t.Fatal(err)
	}
	f := newTeamOn(t, left)
	f.SetSeveral(true)
	f.Restore(t.Context(), []chat.SavedAgent{
		{Number: 1, ChatID: "a", Awaits: []chat.AgentNumber{2}}, {Number: 2, ChatID: "b", Owes: []chat.AgentNumber{1}},
	})
	if err := f.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.wait(t, "answer", func() bool { return slices.Equal(f.received(t, 1), []string{"2:0.18 s"}) })
}

func TestAnAgentTheUserStoppedStaysStopped(t *testing.T) {
	f := newTeam(t)
	f.SetSeveral(true)
	f.Restore(t.Context(), []chat.SavedAgent{{Number: 1}, {Number: 2, IsStopped: true}})
	f.expectStates(t, chat.AgentReady, chat.AgentStopped)
	if f.Status().IsResting {
		t.Error("a stopped agent waits to go on")
	}
}

func TestWithoutSeveralAgentsOnlyTheOneInFrontComesBack(t *testing.T) {
	computer := newComputer(t)
	first, _ := computer.start(t)
	first.ask(t, 1, chattest.AskSlow)
	first.Close()
	next, _ := computer.start(t)
	next.expectStates(t, chat.AgentCutOff)

	next.Restore(t.Context(), []chat.SavedAgent{{Number: 1}, {Number: 2, IsFront: true}, {Number: 2}, {Number: 9}})
	if status := next.Status(); len(status.Agents) != 1 || status.Front != 2 {
		t.Errorf("status = %+v", status)
	}
}

func TestTheAgentsAreKeptWithoutAnOrderlyEnd(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 2)
	first.ask(t, 2, chattest.AskSlow)
	first.wait(t, "agent 2 to be kept as cut off", func() bool {
		return strings.Contains(computer.keptAgents(t), `"isCutOff":true`)
	})
	// Nobody closes the first one: the next comes after a crash.
	next, _ := computer.start(t)
	next.expectStates(t, chat.AgentReady, chat.AgentCutOff)
}

// keptAgents reads what is on the disk. Starting Pegasus for that would write there too.
func (c *computer) keptAgents(t *testing.T) string {
	t.Helper()
	handle, err := c.database.Handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var agents string
	if err := handle.QueryRowContext(t.Context(), `SELECT agents FROM chat_open_agents`).Scan(&agents); err != nil {
		t.Fatal(err)
	}
	return agents
}

func TestTheChatDoesNotComeBackWhenTurnedOff(t *testing.T) {
	computer := newComputer(t)
	first, reopening := computer.start(t)
	if !reopening.IsOn() {
		t.Error("the chat does not come back by default")
	}
	first.ask(t, 1, "hello")
	first.waitState(t, 1, chat.AgentDone)
	if err := reopening.Set(t.Context(), false); err != nil || reopening.IsOn() {
		t.Errorf("Set() = %v, on %t", err, reopening.IsOn())
	}
	first.Close()
	next, reopening := computer.start(t)
	if items := next.Current().Items; len(items) != 0 || reopening.IsOn() {
		t.Errorf("came back with %+v, on %t", items, reopening.IsOn())
	}
}

func TestAnAgentThatCannotStartStillRests(t *testing.T) {
	f := newTeam(t)
	if err := f.store.Save(t.Context(), chat.Summary{ID: "a", Title: "a"}, nil); err != nil {
		t.Fatal(err)
	}
	f.Restore(t.Context(), []chat.SavedAgent{{Number: 1, ChatID: "a", IsCutOff: true}})
	f.store.FailWith(chat.ErrUnknownChat)
	if err := f.LetGoOn(t.Context()); err == nil || !f.Status().IsResting {
		t.Errorf("LetGoOn() = %v, resting %t", err, f.Status().IsResting)
	}
}

func TestDeletingAChatEndsItsRest(t *testing.T) {
	f := newTeam(t)
	if err := f.store.Save(t.Context(), chat.Summary{ID: "a", Title: "a"}, nil); err != nil {
		t.Fatal(err)
	}
	f.Restore(t.Context(), []chat.SavedAgent{{Number: 1, ChatID: "a", IsCutOff: true}})
	if _, err := f.Delete(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	if f.Status().IsResting {
		t.Error("an empty chat waits to go on")
	}
}

func hasAll(text string, parts ...string) bool {
	return !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(text, part) })
}

func TestWhoOpenedAnAgentAndWhatAnswersComeBack(t *testing.T) {
	computer := newComputer(t)
	first := computer.startSeveral(t, 1)
	sonnet, haiku := chat.Engine{Model: "sonnet"}, chat.Engine{Model: "haiku", Effort: "low"}
	if err := first.Send(t.Context(), chat.Message{Text: chattest.AskSlow, Engine: sonnet}); err != nil {
		t.Fatal(err)
	}
	asked := chat.NewAgent{Work: "Compare", Message: chattest.AskSlow, Engine: &haiku}
	if _, err := first.doors.Of(1).Open(asked); err != nil {
		t.Fatal(err)
	}
	// Closed before or after the process of agent 2 began to answer, the work is not lost.
	first.Close()
	before := len(first.programs.Started(t))

	next, _ := computer.start(t)
	if opened := next.Status().Agents[1]; opened.OpenedBy != 1 || opened.OwnEngine == nil || *opened.OwnEngine != haiku {
		t.Errorf("the opened agent is %+v", opened)
	}
	if err := next.LetGoOn(t.Context()); err != nil {
		t.Fatal(err)
	}
	// A process that closed before it knew the chat is started once more.
	models := func() []string {
		names := []string{}
		for _, arguments := range next.programs.Started(t)[before:] {
			names = append(names, arguments[slices.Index(arguments, "--model")+1])
		}
		slices.Sort(names)
		return slices.Compact(names)
	}
	next.wait(t, "answers", func() bool { return slices.Equal(models(), []string{"haiku", "sonnet"}) })
}
