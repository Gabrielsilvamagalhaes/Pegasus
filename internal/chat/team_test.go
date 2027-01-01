package chat_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

type teamFixture struct {
	*chat.Team
	doors    *chattest.FakeDoors
	programs *chattest.FakePrograms
	store    *chattest.FakeStore
	news     chan struct{}
}

func newTeam(t *testing.T) *teamFixture {
	t.Helper()
	return newTeamOn(t, newDisk(t))
}

// disk is what outlives Pegasus and its agents.
type disk struct {
	store    *chattest.FakeStore
	programs *chattest.FakePrograms
	folder   string
}

func newDisk(t *testing.T) disk {
	t.Helper()
	return disk{store: &chattest.FakeStore{}, programs: chattest.NewPrograms(t), folder: t.TempDir()}
}

func newTeamOn(t *testing.T, left disk) *teamFixture {
	t.Helper()
	f := &teamFixture{
		doors: chattest.NewDoors(), programs: left.programs, store: left.store, news: make(chan struct{}, 1),
	}
	f.Team = chat.NewTeam(func() *chat.Conversations {
		chats := chat.NewConversations(f.programs, f.store, left.folder)
		chats.WithPatience(time.Second, time.Second, time.Second)
		return chats
	}, f.doors)
	note := func() {
		select {
		case f.news <- struct{}{}:
		default:
		}
	}
	f.OnChanged(func(chat.Change) { note() })
	f.OnAgentsChanged(note)
	t.Cleanup(f.Close)
	return f
}

// severalAgents has as many agents, the last one in front.
func severalAgents(t *testing.T, count int) *teamFixture {
	t.Helper()
	f := newTeam(t)
	f.SetSeveral(true)
	for range count - 1 {
		if _, err := f.OpenAgent(); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *teamFixture) wait(t *testing.T, what string, isSo func() bool) {
	t.Helper()
	timeout := time.After(enough)
	for !isSo() {
		select {
		case <-f.news:
		case <-time.After(20 * time.Millisecond):
		case <-timeout:
			t.Fatalf("no %s; the agents are %+v", what, f.Status())
		}
	}
}

func (f *teamFixture) stateOf(number chat.AgentNumber) chat.AgentState {
	for _, agent := range f.Status().Agents {
		if agent.Number == number {
			return agent.State
		}
	}
	return ""
}

func (f *teamFixture) waitState(t *testing.T, number chat.AgentNumber, wanted chat.AgentState) {
	t.Helper()
	f.wait(t, "agent "+number.String()+" "+string(wanted), func() bool { return f.stateOf(number) == wanted })
}

// ask brings the agent to the front and sends it a text.
func (f *teamFixture) ask(t *testing.T, number chat.AgentNumber, text string) {
	t.Helper()
	f.chatOf(t, number)
	if err := f.Send(context.Background(), chat.Message{Text: text}); err != nil {
		t.Fatalf("Send(%q) to agent %d: %v", text, number, err)
	}
}

func (f *teamFixture) chatOf(t *testing.T, number chat.AgentNumber) chat.Snapshot {
	t.Helper()
	snapshot, err := f.SelectAgent(number)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func (f *teamFixture) write(t *testing.T, from, to chat.AgentNumber, text string) chat.Delivery {
	t.Helper()
	delivery, err := f.doors.Of(from).Write(to, text)
	if err != nil {
		t.Fatalf("agent %d to %d: %v", from, to, err)
	}
	return delivery
}

// received returns what other agents and Pegasus wrote to an agent, as "2:text".
func (f *teamFixture) received(t *testing.T, number chat.AgentNumber) []string {
	t.Helper()
	letters := []string{}
	for _, item := range f.chatOf(t, number).Items {
		if item.Kind == chat.KindFromAgent {
			letters = append(letters, item.Tool+":"+item.Text)
		}
	}
	return letters
}

func TestTheOnlyAgentHearsNothingOfOthers(t *testing.T) {
	f := newTeam(t)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	args := strings.Join(f.programs.Started(t)[0], " ")
	if !strings.Contains(args, `"args":["/run/pegasus/agent-1.sock"]`) || f.doors.Of(1) == nil {
		t.Errorf("the only agent has no door of its own: %s", args)
	}
	if strings.Contains(args, "message_agent") || f.doors.Of(1).IsOneOfSeveral() {
		t.Errorf("the only agent hears of others: %s", args)
	}
	if _, err := f.OpenAgent(); !errors.Is(err, chat.ErrOneAgentOnly) {
		t.Errorf("OpenAgent() error = %v while several agents are off", err)
	}
}

func TestAProcessIsStartedAnewOnceThereCanBeOthers(t *testing.T) {
	f := newTeam(t)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	f.SetSeveral(true)
	f.ask(t, 1, "again")
	f.waitState(t, 1, chat.AgentDone)
	if !f.doors.Of(1).IsOneOfSeveral() {
		t.Error("the door is still the one of the only agent")
	}
	f.SetSeveral(false)
	f.ask(t, 1, "alone")
	f.waitState(t, 1, chat.AgentDone)
	started := f.programs.Started(t)
	if len(started) != 3 {
		t.Fatalf("started %d processes, want one for each kind of launch", len(started))
	}
	several, alone := strings.Join(started[1], " "), strings.Join(started[2], " ")
	if !strings.Contains(several, `"args":["/run/pegasus/agent-1.sock"]`) || !strings.Contains(several, "You are Agent 1.") {
		t.Errorf("arguments = %s, want the own socket and the number", several)
	}
	if strings.Contains(alone, "You are Agent 1.") || f.doors.Of(1).IsOneOfSeveral() {
		t.Error("the door is still the one of several agents")
	}
}

func TestAnAnswerGoesByItselfToWhoAsked(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.waitState(t, 1, chat.AgentWorking)
	if got := f.write(t, 1, 2, "Which release?"); got != chat.DeliverySent {
		t.Errorf("Write() = %q", got)
	}
	f.waitState(t, 2, chat.AgentDone)
	asked := f.chatOf(t, 2)
	if got := asked.Items[0]; got.Kind != chat.KindFromAgent || got.Tool != "1" || got.Text != "Which release?" || asked.Title != "Which release?" {
		t.Errorf("the chat of agent 2 begins with %+v", got)
	}
	if said := asked.Items[1].Text; !strings.Contains(said, `[{"from":"Agent 1","text":"Which release?"}]`) || !strings.Contains(said, "not the user") {
		t.Errorf("agent 2 read %q", said)
	}
	// Agent 1 still works, so the answer waits for the end of its turn.
	f.chatOf(t, 1)
	f.Stop()
	f.waitState(t, 1, chat.AgentStopped)
	if got := f.received(t, 1); len(got) != 0 {
		t.Errorf("a stopped agent was woken with %q", got)
	}
	f.ask(t, 1, "go on")
	f.wait(t, "answer for agent 1", func() bool { return len(f.received(t, 1)) == 1 })
	if got := f.received(t, 1)[0]; !strings.HasPrefix(got, "2:You said: ") {
		t.Errorf("agent 1 got %q", got)
	}
}

func TestAnAgentThatAskedShowsForWhomItWaits(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	f.ask(t, 2, chattest.AskSlow)
	f.write(t, 1, 2, "Later, please.")
	f.waitState(t, 1, chat.AgentWaiting)
	if got := f.Status().Agents[0].WaitsFor; !slices.Equal(got, []chat.AgentNumber{2}) {
		t.Errorf("WaitsFor = %v", got)
	}
	// It answers in the middle of its turn, which ends the request.
	f.write(t, 2, 1, "never")
	f.wait(t, "message", func() bool { return len(f.received(t, 1)) == 1 })
}

func TestWhoWaitsHearsOfAnAgentThatIsGone(t *testing.T) {
	cases := map[string]struct {
		end  func(t *testing.T, f *teamFixture)
		want string
	}{
		"closed":   {func(_ *testing.T, f *teamFixture) { _, _ = f.CloseAgent(2) }, "closed Agent 2"},
		"new chat": {func(t *testing.T, f *teamFixture) { f.chatOf(t, 2); f.New() }, "conversation of Agent 2"},
		"stopped":  {func(t *testing.T, f *teamFixture) { f.chatOf(t, 2); f.Stop() }, "Agent 2 ended before it was done (stopped)"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := severalAgents(t, 2)
			f.ask(t, 1, "hello")
			f.waitState(t, 1, chat.AgentDone)
			f.write(t, 1, 2, "hi")
			f.waitState(t, 2, chat.AgentDone)
			f.wait(t, "first answer", func() bool { return len(f.received(t, 1)) == 1 })
			f.waitState(t, 1, chat.AgentDone)
			f.ask(t, 2, chattest.AskSlow)
			f.write(t, 1, 2, "wait for me")
			tc.end(t, f)
			if name == "stopped" {
				// Its request was not read yet, so it is still to be answered.
				f.waitState(t, 2, chat.AgentStopped)
				if _, err := f.doors.Of(1).Write(2, "more"); !errors.Is(err, chat.ErrAgentStopped) {
					t.Errorf("Write() to a stopped agent: %v", err)
				}
				return
			}
			f.wait(t, "notice", func() bool { return len(f.received(t, 1)) == 2 })
			if got := f.received(t, 1)[1]; !strings.HasPrefix(got, ":") || !strings.Contains(got, tc.want) {
				t.Errorf("agent 1 read %q, want %q of Pegasus", got, tc.want)
			}
		})
	}
}

func TestAnAgentThatFailsSaysSo(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	f.programs.Err = errors.New("no claude")
	f.write(t, 1, 2, "hi")
	f.wait(t, "end of the request", func() bool { return len(f.Status().Agents[0].WaitsFor) == 0 })
}

func TestAgentsThatWaitInACircleGoOn(t *testing.T) {
	f := severalAgents(t, 3)
	for number := chat.AgentNumber(1); number <= 3; number++ {
		f.ask(t, number, chattest.AskSlow)
	}
	f.write(t, 1, 2, "a")
	f.write(t, 2, 3, "b")
	f.write(t, 3, 1, "c")
	for number := chat.AgentNumber(1); number <= 3; number++ {
		f.chatOf(t, number)
		f.Stop()
		f.waitState(t, number, chat.AgentStopped)
		f.ask(t, number, "go on")
	}
	f.wait(t, "end of the circle", func() bool {
		return !slices.ContainsFunc(f.Status().Agents, func(a chat.Agent) bool { return a.State != chat.AgentDone })
	})
}

// Found in the CI of PR 122: the letters began a turn first, and the user was refused.
func TestTheUserIsHeardBeforeTheLettersOfAStoppedAgent(t *testing.T) {
	f := severalAgents(t, 2)
	told, letGo := f.holdSendAfterStop(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.ask(t, 2, chattest.AskSlow)
	f.write(t, 1, 2, "a")
	f.Stop()
	f.wait(t, "news of the stop", func() bool { return told.Load() == 1 })
	sent := make(chan error, 1)
	go func() { sent <- f.Send(context.Background(), chat.Message{Text: "go on"}) }()
	f.wait(t, "message on its way", func() bool { return told.Load() == 2 })
	f.write(t, 1, 2, "b")
	time.Sleep(50 * time.Millisecond)
	letGo()
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	f.wait(t, "letters", func() bool { return slices.Equal(f.received(t, 2), []string{"1:a", "1:b"}) })
	items := f.chatOf(t, 2).Items
	isMessage := func(item chat.Item) bool { return item.Text == "go on" }
	isLetter := func(item chat.Item) bool { return item.Kind == chat.KindFromAgent }
	if slices.IndexFunc(items, isMessage) > slices.IndexFunc(items, isLetter) {
		t.Errorf("the letters came before the message of the user: %+v", items)
	}
}

// holdSendAfterStop counts what is told while the agent is stopped: first the stop, and
// then the next message of the user, which stays on its way until the function is called.
func (f *teamFixture) holdSendAfterStop(t *testing.T, number chat.AgentNumber) (*atomic.Int32, func()) {
	t.Helper()
	told, held := &atomic.Int32{}, make(chan struct{})
	f.OnAgentsChanged(func() {
		if f.stateOf(number) == chat.AgentStopped && told.Add(1) == 2 {
			<-held
		}
	})
	letGo := sync.OnceFunc(func() { close(held) })
	t.Cleanup(letGo)
	return told, letGo
}

func TestTheAgentsPauseUntilTheUserLetsThemGoOn(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.ask(t, 2, chattest.AskSlow)
	for sent := 1; sent <= chat.MaxUnattendedMessages; sent++ {
		if got := f.write(t, 1, 2, "more"); got != chat.DeliverySent {
			t.Fatalf("message %d: %q", sent, got)
		}
	}
	if got := f.write(t, 1, 2, "too much"); got != chat.DeliveryHeld || !f.Status().IsPaused {
		t.Fatalf("Write() = %q, paused %t", got, f.Status().IsPaused)
	}
	f.GoOn()
	if f.Status().IsPaused || f.write(t, 1, 2, "on") != chat.DeliverySent {
		t.Error("the agents are still paused")
	}
}

func TestStopAllEndsAPause(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.ask(t, 2, chattest.AskSlow)
	for range chat.MaxUnattendedMessages + 1 {
		f.write(t, 1, 2, "more")
	}
	f.StopAll()
	if f.Status().IsPaused {
		t.Error("the user is asked to let agents go on that have nothing to go on with")
	}
}

func TestStopAllEndsEveryAnswerAndWhatTheyWrote(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, chattest.AskSlow)
	f.ask(t, 2, chattest.AskSlow)
	f.write(t, 1, 2, "work")
	f.StopAll()
	f.waitState(t, 1, chat.AgentStopped)
	f.waitState(t, 2, chat.AgentStopped)
	if _, err := f.doors.Of(1).Write(2, "work"); !errors.Is(err, chat.ErrAgentStopped) {
		t.Errorf("Write() after StopAll: %v", err)
	}
	f.ask(t, 1, "again")
	f.waitState(t, 1, chat.AgentDone)
	f.write(t, 1, 2, "again")
	f.waitState(t, 2, chat.AgentDone)
	if got := f.received(t, 2); !slices.Equal(got, []string{"1:again"}) {
		t.Errorf("agent 2 got %q", got)
	}
}

func TestMessagesThatAreRefused(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	from := f.doors.Of(1)
	for text, want := range map[string]error{" ": chat.ErrEmptyMessage, strings.Repeat("a", chat.MaxAgentMessageBytes+1): chat.ErrMessageTooLong} {
		if _, err := from.Write(2, text); !errors.Is(err, want) {
			t.Errorf("Write() error = %v, want %v", err, want)
		}
	}
	for to, want := range map[chat.AgentNumber]error{1: chat.ErrOwnMessage, 3: chat.ErrUnknownAgent} {
		if _, err := from.Write(to, "hi"); !errors.Is(err, want) {
			t.Errorf("Write(%d) error = %v, want %v", to, err, want)
		}
	}
	if others := from.Others(); len(others) != 1 || others[0].Number != 2 || others[0].State != chat.AgentReady {
		t.Errorf("Others() = %+v", others)
	}
}

func TestOpeningAndClosingAgents(t *testing.T) {
	f := severalAgents(t, chat.MaxAgents)
	if _, err := f.OpenAgent(); !errors.Is(err, chat.ErrTooManyAgents) {
		t.Errorf("OpenAgent() error = %v", err)
	}
	if left, err := f.CloseAgent(2); err != nil || left.Agent != 4 {
		t.Errorf("CloseAgent(2) = agent %d in front, %v", left.Agent, err)
	}
	if opened, err := f.OpenAgent(); err != nil || opened.Agent != 2 || f.Status().Agents[1].Number != 2 {
		t.Errorf("OpenAgent() = agent %d, %v; want the free number", opened.Agent, err)
	}
	if left, err := f.CloseAgent(2); err != nil || left.Agent != 1 {
		t.Errorf("CloseAgent() = agent %d in front, %v; want the one before it", left.Agent, err)
	}
	f.SetSeveral(false)
	if status := f.Status(); len(status.Agents) != 1 || status.IsSeveral {
		t.Errorf("Status() = %+v", status)
	}
	if _, err := f.CloseAgent(1); !errors.Is(err, chat.ErrLastAgent) {
		t.Errorf("CloseAgent() of the last one: %v", err)
	}
	if _, err := f.SelectAgent(3); !errors.Is(err, chat.ErrUnknownAgent) {
		t.Errorf("SelectAgent() of a closed one: %v", err)
	}
}

func TestAnEarlierChatThatAnAgentHasOpenBringsThatAgent(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "hello")
	f.waitState(t, 1, chat.AgentDone)
	held := f.Current().ID
	f.chatOf(t, 2)
	if opened, err := f.Open(t.Context(), held); err != nil || opened.Agent != 1 {
		t.Errorf("Open() = agent %d, %v", opened.Agent, err)
	}
	f.chatOf(t, 2)
	if left, err := f.Delete(t.Context(), held); err != nil || left.Agent != 2 || f.stateOf(1) != chat.AgentReady {
		t.Errorf("Delete() = agent %d, %v; agent 1 is %s", left.Agent, err, f.stateOf(1))
	}
	if _, err := f.Open(t.Context(), held); !errors.Is(err, chat.ErrUnknownChat) {
		t.Errorf("Open() of a deleted chat: %v", err)
	}
}

func TestSeveralAgentsAreOffUntilTurnedOn(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), chat.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	f := newTeam(t)
	setting := chat.NewSeveralSetting(t.Context(), database, f.Team)
	if f.Status().IsSeveral {
		t.Error("several agents are on by default")
	}
	if err := setting.Set(t.Context(), true); err != nil || !f.Status().IsSeveral {
		t.Errorf("Set() = %v, several %t", err, f.Status().IsSeveral)
	}
	next := newTeam(t)
	if chat.NewSeveralSetting(t.Context(), database, next.Team); !next.Status().IsSeveral || !next.Status().CanOpen {
		t.Error("the choice was not kept")
	}
}

func TestItIsToldWhenAChatWasSummedUp(t *testing.T) {
	f := severalAgents(t, 2)
	compacted := make(chan struct{}, 1)
	f.OnCompacted(func() { compacted <- struct{}{} })
	f.ask(t, 2, chattest.AskLong)
	f.waitState(t, 2, chat.AgentDone)
	if len(compacted) != 1 {
		t.Errorf("heard of %d chats that were summed up, want 1", len(compacted))
	}
}

func TestAMessageToAnAgentThatWorksWaitsAtThatAgent(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, chattest.AskInSteps)
	f.waitState(t, 1, chat.AgentWorking)
	f.ask(t, 1, "never mind")
	if now := f.chatOf(t, 2); len(now.Waiting) != 0 {
		t.Errorf("agent 2 has %+v waiting", now.Waiting)
	}
	waiting := f.chatOf(t, 1).Waiting
	f.chatOf(t, 2)
	if message, err := f.TakeBack(t.Context(), waiting[0].ID); err != nil || message.Text != "never mind" {
		t.Errorf("TakeBack() = %+v, %v", message, err)
	}
	if err := f.SendNow(waiting[0].ID); !errors.Is(err, chat.ErrAlreadyRead) {
		t.Errorf("SendNow() of what was taken back: error = %v", err)
	}
	f.ask(t, 1, chattest.EndStep)
	f.waitState(t, 1, chat.AgentDone)
}
