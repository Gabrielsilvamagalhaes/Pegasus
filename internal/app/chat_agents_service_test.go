package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

// FakeChatAgentServer keeps each door until it is closed.
type FakeChatAgentServer struct{ Doors chan mcp.Door }

func (f *FakeChatAgentServer) ServeDoor(ctx context.Context, door mcp.Door) error {
	f.Doors <- door
	<-ctx.Done()
	return door.Listener.Close()
}

// FakeChatAgentTabs notes which tab was chosen for whom.
type FakeChatAgentTabs struct {
	mutex  sync.Mutex
	Chosen map[session.OwnerID]session.ID
}

func (f *FakeChatAgentTabs) NoteChatTab(owner session.OwnerID, id session.ID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Chosen[owner] = id
}

func (f *FakeChatAgentTabs) OwnedIDs(owner session.OwnerID) []session.ID {
	return []session.ID{session.ID("tab of " + owner)}
}

func (f *FakeChatAgentTabs) OnOwned(func())                       {}
func (f *FakeChatAgentTabs) OnClosed(func(session.ClosedByAgent)) {}

func (f *FakeChatAgentTabs) chosenFor(owner session.OwnerID) session.ID {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.Chosen[owner]
}

// FakeSeveralSetting applies the choice, or fails with Err.
type FakeSeveralSetting struct {
	Team *chat.Team
	Err  error
}

func (f *FakeSeveralSetting) Set(_ context.Context, isSeveral bool) error {
	if f.Err == nil {
		f.Team.SetSeveral(isSeveral)
	}
	return f.Err
}

func (f *FakeSeveralSetting) SetOpening(_ context.Context, canOpen bool) error {
	if f.Err == nil {
		f.Team.SetOpening(canOpen)
	}
	return f.Err
}

// FakeChatReopening keeps the choice in memory, or fails with Err.
type FakeChatReopening struct {
	Chosen bool
	Err    error
}

func (f *FakeChatReopening) IsOn() bool { return f.Chosen }

func (f *FakeChatReopening) Set(_ context.Context, isOn bool) error {
	if f.Err == nil {
		f.Chosen = isOn
	}
	return f.Err
}

type chatAgentsFixture struct {
	*ChatAgentsService
	server  *FakeChatAgentServer
	tabs    *FakeChatAgentTabs
	setting *FakeSeveralSetting
	reopens *FakeChatReopening
	block   *FakeAgentBlock
	folder  string
	told    atomic.Int64
}

func newChatAgentsFixture(t *testing.T) *chatAgentsFixture {
	t.Helper()
	f := &chatAgentsFixture{
		server: &FakeChatAgentServer{Doors: make(chan mcp.Door, chat.MaxAgents)},
		tabs:   &FakeChatAgentTabs{Chosen: map[session.OwnerID]session.ID{}}, folder: filepath.Join(t.TempDir(), "p"),
	}
	library := skillfiles.NewLibrary(t.TempDir())
	doors := newChatAgentDoors(f.server, f.tabs, &FakeChatAccount{}, f.folder, library, func() { f.told.Add(1) })
	programs, store, folder := chattest.NewPrograms(t), &chattest.FakeStore{}, t.TempDir()
	team := chat.NewTeam(func() *chat.Conversations { return chat.NewConversations(programs, store, folder) }, doors)
	team.OnChanged(func(change chat.Change) { doors.noteTab(change.Agent, change.SessionID) })
	t.Cleanup(team.Close)
	f.reopens, f.block = &FakeChatReopening{Chosen: true}, &FakeAgentBlock{}
	f.setting = &FakeSeveralSetting{Team: team}
	f.ChatAgentsService = NewChatAgentsService(team, f.setting, f.reopens, f.block, doors)
	return f
}

func (f *chatAgentsFixture) send(t *testing.T, tab session.ID) {
	t.Helper()
	message := chat.Message{Text: chattest.AskSlow, Place: chat.Place{HostID: "h1", SessionID: tab}}
	if err := f.team.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
}

func TestEachAgentOfTheChatHasADoorOfItsOwn(t *testing.T) {
	f := newChatAgentsFixture(t)
	if err := f.SetSeveralChatAgents(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	f.send(t, "s1")
	door := <-f.server.Doors
	if door.Name != "agent-1" || len(door.Tools) != 4 {
		t.Errorf("door = %q with %d tools", door.Name, len(door.Tools))
	}
	socket := filepath.Join(f.folder, "agent-1.sock")
	connection, err := agentsocket.Dial(t.Context(), socket)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	_ = connection.Close()
	if got := f.tabs.chosenFor(""); got != "" {
		t.Errorf("the tab %q counts for every client", got)
	}
	door.Arrived("agent-1-A")
	if got := f.tabs.chosenFor("agent-1-A"); got != "s1" {
		t.Errorf("chosen tab = %q, want the one of before it came", got)
	}
	if got := f.ChatAgents().Agents[0]; !slices.Equal(got.Sessions, []session.ID{"tab of agent-1-A"}) || got.Client != "agent-1-A" {
		t.Errorf("agent = %+v, want the one that came", got)
	}
	if got := f.told.Load(); got != 1 {
		t.Errorf("told %d times that an agent came", got)
	}
	if _, err := f.OpenChatAgent(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.CloseChatAgent(1); err != nil {
		t.Fatal(err)
	}
	if _, err := agentsocket.Dial(t.Context(), socket); !errors.Is(err, agentsocket.ErrNotRunning) {
		t.Errorf("Dial() after the agent was closed: %v", err)
	}
}

func TestTheOnlyAgentHasADoorWithoutTheToolsOfATeam(t *testing.T) {
	f := newChatAgentsFixture(t)
	f.send(t, "s1")
	door := <-f.server.Doors
	if door.Name != "agent-1" || len(door.Tools) != 1 {
		t.Errorf("door = %q with %d tools, want the one for skills", door.Name, len(door.Tools))
	}
	if got := f.ChatAgents().Agents[0].Sessions; len(got) != 0 {
		t.Errorf("Sessions = %v of an agent that did not come yet", got)
	}
	door.Arrived("agent-1-A")
	if got := f.tabs.chosenFor("agent-1-A"); got != "s1" {
		t.Errorf("chosen tab = %q", got)
	}
}

func TestAgentsOfTheChatReadWhatBecomesOfAMessage(t *testing.T) {
	doors := chattest.NewDoors()
	programs, folder := chattest.NewPrograms(t), t.TempDir()
	team := chat.NewTeam(func() *chat.Conversations {
		return chat.NewConversations(programs, &chattest.FakeStore{}, folder)
	}, doors)
	t.Cleanup(team.Close)
	team.SetSeveral(true)
	if err := team.Send(t.Context(), chat.Message{Text: chattest.AskSlow}); err != nil {
		t.Fatal(err)
	}
	if _, err := team.OpenAgent(); err != nil {
		t.Fatal(err)
	}
	first := chatTeam{colleague: doors.Of(1)}
	if got := first.Others(); len(got) != 1 || got[0] != (mcp.ListedAgent{Agent: 2, State: "ready"}) {
		t.Errorf("Others() = %+v", got)
	}
	for text, wrong := range map[string]struct {
		agent   int
		message string
	}{
		"No agent 3": {3, "hi"}, "your own number": {1, "hi"}, "is empty": {2, ""},
		"more than": {2, strings.Repeat("a", chat.MaxAgentMessageBytes+1)},
	} {
		var readable *mcp.AgentError
		if _, err := first.Write(wrong.agent, wrong.message); !errors.As(err, &readable) || !strings.Contains(readable.Message, text) {
			t.Errorf("Write() error = %v, want %q", err, text)
		}
	}
	for sent := 1; sent <= chat.MaxUnattendedMessages; sent++ {
		if got, err := first.Write(2, chattest.AskSlow); err != nil || got.Status != "sent" {
			t.Fatalf("Write() = %+v, %v", got, err)
		}
	}
	if got, err := first.Write(2, "more"); err != nil || got.Status != "held" {
		t.Errorf("Write() = %+v, %v after the limit", got, err)
	}
	team.StopAll()
	if _, err := first.Write(2, "more"); err == nil || !strings.Contains(err.Error(), "stopped agent 2") {
		t.Errorf("Write() to a stopped agent: %v", err)
	}
}

func TestChatAgentsServiceCodesEveryRefusal(t *testing.T) {
	f := newChatAgentsFixture(t)
	if _, err := f.OpenChatAgent(); codeOf(err) != codeChatOneAgent {
		t.Errorf("OpenChatAgent() error = %v", err)
	}
	if _, err := f.SelectChatAgent(2); codeOf(err) != codeChatUnknownAgent {
		t.Errorf("SelectChatAgent() error = %v", err)
	}
	if _, err := f.CloseChatAgent(1); codeOf(err) != codeChatLastAgent {
		t.Errorf("CloseChatAgent() error = %v", err)
	}
	f.setting.Err = errors.New("disk full")
	if err := f.SetSeveralChatAgents(t.Context(), true); codeOf(err) != codeChatStorage {
		t.Errorf("SetSeveralChatAgents() error = %v", err)
	}
	f.setting.Err = nil
	_ = f.SetSeveralChatAgents(t.Context(), true)
	for range chat.MaxAgents - 1 {
		_, _ = f.OpenChatAgent()
	}
	if _, err := f.OpenChatAgent(); codeOf(err) != codeChatTooManyAgents {
		t.Errorf("OpenChatAgent() error = %v", err)
	}
	if err := f.LetChatAgentsGoOn(t.Context()); err != nil {
		t.Errorf("LetChatAgentsGoOn() error = %v", err)
	}
	if f.ChatAgents().IsPaused {
		t.Error("the agents are paused")
	}
}

func TestAgentsCutOffGoOnOnlyWhileTheAgentIsNotBlocked(t *testing.T) {
	f := newChatAgentsFixture(t)
	f.send(t, "s1")
	f.team.Restore(t.Context(), []chat.SavedAgent{{Number: 1, ChatID: f.team.Current().ID, IsFront: true, IsCutOff: true}})
	f.block.Blocked = true
	if err := f.LetChatAgentsGoOn(t.Context()); codeOf(err) != codeChatBlocked || !f.ChatAgents().IsResting {
		t.Fatalf("LetChatAgentsGoOn() error = %v, status = %+v", err, f.ChatAgents())
	}
	f.block.Blocked = false
	if err := f.LetChatAgentsGoOn(t.Context()); err != nil || f.ChatAgents().IsResting {
		t.Errorf("LetChatAgentsGoOn() error = %v, status = %+v", err, f.ChatAgents())
	}
}

func TestChoosingWhetherTheChatComesBack(t *testing.T) {
	f := newChatAgentsFixture(t)
	if err := f.SetReopensChat(t.Context(), false); err != nil || f.ReopensChat() {
		t.Fatalf("SetReopensChat() error = %v, on = %t", err, f.ReopensChat())
	}
	f.reopens.Err = errors.New("disk full")
	if err := f.SetReopensChat(t.Context(), true); codeOf(err) != codeChatStorage || f.ReopensChat() {
		t.Errorf("SetReopensChat() error = %v, on = %t", err, f.ReopensChat())
	}
}
