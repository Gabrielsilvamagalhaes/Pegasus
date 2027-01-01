package app

import (
	"context"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// chatAgentsChanged says that ChatAgents would answer something else. It has no data,
// as "agentclients:changed".
const chatAgentsChanged = "chat:agents-changed"

// chatAgentSetting is the part of chat.SeveralSetting this service uses.
type chatAgentSetting interface {
	Set(ctx context.Context, isSeveral bool) error
	SetOpening(ctx context.Context, canOpen bool) error
}

// chatReopening is the part of chat.Reopening this service uses.
type chatReopening interface {
	IsOn() bool
	Set(ctx context.Context, isOn bool) error
}

// chatAgentTerminals tells in which terminals an agent of the chat works.
type chatAgentTerminals interface {
	sessionsOf(number chat.AgentNumber) []session.ID
	clientOf(number chat.AgentNumber) session.OwnerID
}

// ChatAgentsService is the agents of the chat: several when the user turned that on, which
// is an experiment and off by default, and back as they were when Pegasus starts.
//
//	service := NewChatAgentsService(team, setting, reopening, deps.panicGate, doors)
type ChatAgentsService struct {
	team      *chat.Team
	setting   chatAgentSetting
	reopening chatReopening
	block     chatBlock
	terminals chatAgentTerminals
}

// NewChatAgentsService returns the service.
//
//	application.NewService(NewChatAgentsService(team, setting, reopening, deps.panicGate, doors))
func NewChatAgentsService(
	team *chat.Team, setting chatAgentSetting, reopening chatReopening, block chatBlock, terminals chatAgentTerminals,
) *ChatAgentsService {
	return &ChatAgentsService{team: team, setting: setting, reopening: reopening, block: block, terminals: terminals}
}

// chatAgentTabs is the part of session.AgentSessions that the agents of the chat need.
type chatAgentTabs interface {
	NoteChatTab(owner session.OwnerID, id session.ID)
	OwnedIDs(owner session.OwnerID) []session.ID
	ownershipNews
}

// composeChats builds the chats. Their processes run in a folder beside the database.
func composeChats(deps *dependencies, database *sqlitedb.Database, emit func(string, ...any) bool) {
	folder, chats := filepath.Join(filepath.Dir(sqlitedb.DefaultPath()), "chat"), chat.NewRepository(database)
	tell := func() { emit(chatAgentsChanged) }
	sockets := filepath.Dir(agentsocket.DefaultPath())
	doors := newChatAgentDoors(deps.agentServer, deps.agentSessions, newClaudeCodeClient(), sockets, userSkills(), tell)
	team := chat.NewTeam(func() *chat.Conversations {
		return chat.NewConversations(newClaudeCodeClient(), chats, folder)
	}, doors)
	team.OnChanged(func(change chat.Change) {
		doors.noteTab(change.Agent, change.SessionID)
		emit(chatChanged, change)
	})
	team.OnAgentsChanged(tell)
	team.OnCompacted(deps.agentRules.Repeat)
	followChatTerminals(deps.agentSessions, tell)
	setting := chat.NewSeveralSetting(context.Background(), database, team)
	// After the setting, which says how many agents can come back.
	reopening := chat.NewReopening(context.Background(), database, team)
	deps.chats, deps.chatAgents = team, NewChatAgentsService(team, setting, reopening, deps.panicGate, doors)
}

// followChatTerminals tells when an agent may have got or lost a terminal.
func followChatTerminals(tabs chatAgentTabs, tell func()) {
	tabs.OnOwned(tell)
	tabs.OnClosed(func(session.ClosedByAgent) { tell() })
}

// ChatAgents returns the agents of the chat with the terminals they work in. A
// "chat:agents-changed" event follows every change but the end of a session by itself.
//
//	status := service.ChatAgents()
func (c *ChatAgentsService) ChatAgents() chat.Status {
	status := c.team.Status()
	for index := range status.Agents {
		number := status.Agents[index].Number
		status.Agents[index].Sessions, status.Agents[index].Client = c.terminals.sessionsOf(number), c.terminals.clientOf(number)
	}
	return status
}

// SetSeveralChatAgents turns the experiment on or off. Off closes every agent but the
// one in front.
//
//	err := service.SetSeveralChatAgents(ctx, true)
func (c *ChatAgentsService) SetSeveralChatAgents(ctx context.Context, isSeveral bool) error {
	return codeChatAgents(c.setting.Set(ctx, isSeveral))
}

// SetChatAgentsOpening lets agents open others, or keeps that to the user.
//
//	err := service.SetChatAgentsOpening(ctx, false)
func (c *ChatAgentsService) SetChatAgentsOpening(ctx context.Context, canOpen bool) error {
	return codeChatAgents(c.setting.SetOpening(ctx, canOpen))
}

// ChooseChatAgentEngine gives one agent a model and an effort of its own.
//
//	err := service.ChooseChatAgentEngine(2, chat.Engine{Model: "haiku"})
func (c *ChatAgentsService) ChooseChatAgentEngine(number chat.AgentNumber, engine chat.Engine) error {
	return codeChatAgents(c.team.ChooseEngine(number, engine))
}

// ReopenChatAgent brings back an agent that the user closed, in front, and returns its chat.
//
//	snapshot, err := service.ReopenChatAgent(ctx, 2)
func (c *ChatAgentsService) ReopenChatAgent(ctx context.Context, number chat.AgentNumber) (chat.Snapshot, error) {
	snapshot, err := c.team.ReopenAgent(ctx, number)
	return snapshot, codeChatAgents(err)
}

// OpenChatAgent adds an agent, brings it to the front and returns its empty chat.
//
//	snapshot, err := service.OpenChatAgent()
func (c *ChatAgentsService) OpenChatAgent() (chat.Snapshot, error) {
	snapshot, err := c.team.OpenAgent()
	return snapshot, codeChatAgents(err)
}

// SelectChatAgent brings an agent to the front and returns its chat.
//
//	snapshot, err := service.SelectChatAgent(2)
func (c *ChatAgentsService) SelectChatAgent(number chat.AgentNumber) (chat.Snapshot, error) {
	snapshot, err := c.team.SelectAgent(number)
	return snapshot, codeChatAgents(err)
}

// CloseChatAgent ends an agent, after the user confirmed it when it works, and returns
// the chat in front.
//
//	snapshot, err := service.CloseChatAgent(2)
func (c *ChatAgentsService) CloseChatAgent(number chat.AgentNumber) (chat.Snapshot, error) {
	snapshot, err := c.team.CloseAgent(number)
	return snapshot, codeChatAgents(err)
}

// LetChatAgentsGoOn delivers what agents that were paused wrote to each other, and lets
// those that were cut off when Pegasus closed take up their work. Nothing goes on while
// the agent is blocked.
//
//	err := service.LetChatAgentsGoOn(ctx)
func (c *ChatAgentsService) LetChatAgentsGoOn(ctx context.Context) error {
	if c.block.Status().Blocked {
		return &CodedError{Code: codeChatBlocked, Detail: "the user stopped the agent"}
	}
	err := c.team.LetGoOn(ctx)
	// As in SendChatMessage: who stopped the agent meanwhile meant this too.
	if c.block.Status().Blocked {
		c.team.StopAll()
	}
	return codeChatAgents(err)
}

// ReopensChat returns whether the chat and its agents come back when Pegasus starts.
//
//	isOn := service.ReopensChat()
func (c *ChatAgentsService) ReopensChat() bool { return c.reopening.IsOn() }

// SetReopensChat saves that choice, which counts from the next start.
//
//	err := service.SetReopensChat(ctx, false)
func (c *ChatAgentsService) SetReopensChat(ctx context.Context, isOn bool) error {
	return codeChatAgents(c.reopening.Set(ctx, isOn))
}

func codeChatAgents(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, chatFailureCode)
}
