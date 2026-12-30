package app

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// chatChanged is the event with what is new in the open chat.
const chatChanged = "chat:changed"

// Failures of the chat, translated under errors in locales/en/chat.json. Those of
// package claudecode, when a program is missing, keep their own code.
const (
	codeChatBlocked        ErrorCode = "chat.blocked"
	codeChatHostNotAllowed ErrorCode = "chat.host_not_allowed"
	codeChatAnswering      ErrorCode = "chat.answering"
	codeChatEmpty          ErrorCode = "chat.empty"
	codeChatTooLong        ErrorCode = "chat.too_long"
	codeChatUnknown        ErrorCode = "chat.unknown_chat"
	codeChatNotStarted     ErrorCode = "chat.not_started"
	codeChatStorage        ErrorCode = "chat.storage"
	codeChatSkillsUnread   ErrorCode = "chat.skills_unread"
)

// chatHosts is the part of host.Repository the chat uses.
type chatHosts interface {
	ListAgentAllowed(ctx context.Context) ([]host.Host, error)
}

// chatBlock is the part of mcp.PanicGate the chat uses.
type chatBlock interface {
	Status() mcp.PanicStatus
}

// chatSignIn is the part of claudecode.Client the chat uses.
type chatSignIn interface {
	SignIn(ctx context.Context) claudecode.SignIn
}

// ChatMessage is what the user sends, with the tab they chose.
//
//	service.SendChatMessage(ctx, ChatMessage{Text: "Is the disk full?", HostID: saved.ID, Directory: "/srv"})
type ChatMessage struct {
	Text string `json:"text"`
	// HostID is empty when no tab is chosen.
	HostID host.ID `json:"hostId"`
	// Directory is empty when the terminal does not tell.
	Directory string `json:"directory"`
	// SessionID is the terminal of the tab, and empty with none.
	SessionID session.ID `json:"sessionId"`
}

// ChatService is the chat with the agent beside the terminal. What the agent says is
// sent as "chat:changed".
//
//	service := NewChatService(deps.chats, deps.hosts, deps.panicGate, newClaudeCodeClient())
type ChatService struct {
	chats  *chat.Conversations
	hosts  chatHosts
	block  chatBlock
	signIn chatSignIn
}

// NewChatService returns the service.
//
//	application.NewService(NewChatService(deps.chats, deps.hosts, deps.panicGate, newClaudeCodeClient()))
func NewChatService(chats *chat.Conversations, hosts chatHosts, block chatBlock, signIn chatSignIn) *ChatService {
	return &ChatService{chats: chats, hosts: hosts, block: block, signIn: signIn}
}

// chatTabs is the part of session.AgentSessions that hears where the chat works.
type chatTabs interface{ NoteChatTab(id session.ID) }

// composeChats builds the chats. Their processes run in a folder beside the
// database.
func composeChats(database *sqlitedb.Database, tabs chatTabs, emit func(string, ...any) bool) *chat.Conversations {
	folder := filepath.Join(filepath.Dir(sqlitedb.DefaultPath()), "chat")
	chats := chat.NewConversations(newClaudeCodeClient(), chat.NewRepository(database), folder)
	chats.OnChanged(func(change chat.Change) {
		tabs.NoteChatTab(change.SessionID)
		emit(chatChanged, change)
	})
	return chats
}

// CurrentChat returns the open chat.
//
//	snapshot := service.CurrentChat()
func (c *ChatService) CurrentChat() chat.Snapshot { return c.chats.Current() }

// ChatSignIn tells whether the user is signed in to Claude Code. It runs `claude`,
// so ask on demand and not in a loop.
//
//	signIn := service.ChatSignIn(ctx)
func (c *ChatService) ChatSignIn(ctx context.Context) claudecode.SignIn { return c.signIn.SignIn(ctx) }

// SendChatMessage asks the agent. It fails without sending anything while the agent
// is blocked, or when it may not use the host of the chosen tab.
//
//	err := service.SendChatMessage(ctx, ChatMessage{Text: "Is the disk full?"})
func (c *ChatService) SendChatMessage(ctx context.Context, message ChatMessage) error {
	if c.block.Status().Blocked {
		return &CodedError{Code: codeChatBlocked, Detail: "the user stopped the agent"}
	}
	place, err := c.placeOf(ctx, message)
	if err != nil {
		return err
	}
	if err := c.chats.Send(ctx, chat.Message{Text: message.Text, Place: place}); err != nil {
		return codeError(err, chatFailureCode)
	}
	// Someone who stopped the agent while the message was on its way meant this
	// answer too.
	if c.block.Status().Blocked {
		c.chats.Stop()
	}
	return nil
}

// placeOf looks the name of the host up, and whether the agent may use it.
func (c *ChatService) placeOf(ctx context.Context, message ChatMessage) (chat.Place, error) {
	if message.HostID == "" {
		return chat.Place{}, nil
	}
	allowed, err := c.hosts.ListAgentAllowed(ctx)
	if err != nil {
		return chat.Place{}, codeError(err, chatFailureCode)
	}
	for _, saved := range allowed {
		if saved.ID == message.HostID {
			return chat.Place{
				SessionID: message.SessionID, HostID: saved.ID, HostName: saved.Name, Directory: message.Directory,
			}, nil
		}
	}
	return chat.Place{}, &CodedError{Code: codeChatHostNotAllowed, Detail: "host " + string(message.HostID)}
}

// ChatSkills returns the skills the user can begin a message with. It runs `claude`, so
// ask on demand and not in a loop.
//
//	skills, err := service.ChatSkills(ctx)
func (c *ChatService) ChatSkills(ctx context.Context) ([]chat.Skill, error) {
	skills, err := c.chats.Skills(ctx)
	if err != nil {
		return nil, codeError(err, chatFailureCode)
	}
	return skills, nil
}

// StopChatAnswer ends the answer that is being written. It returns at once.
//
//	service.StopChatAnswer()
func (c *ChatService) StopChatAnswer() { c.chats.Stop() }

// StartNewChat leaves the open chat and returns an empty one.
//
//	snapshot := service.StartNewChat()
func (c *ChatService) StartNewChat() chat.Snapshot { return c.chats.New() }

// EarlierChats returns the chats the user can go on with, the latest first.
//
//	earlier, err := service.EarlierChats(ctx)
func (c *ChatService) EarlierChats(ctx context.Context) ([]chat.Summary, error) {
	earlier, err := c.chats.List(ctx)
	if err != nil {
		return nil, codeError(err, chatFailureCode)
	}
	return earlier, nil
}

// OpenEarlierChat goes on with an earlier chat.
//
//	snapshot, err := service.OpenEarlierChat(ctx, earlier[0].ID)
func (c *ChatService) OpenEarlierChat(ctx context.Context, id chat.ID) (chat.Snapshot, error) {
	snapshot, err := c.chats.Open(ctx, id)
	if err != nil {
		return chat.Snapshot{}, codeError(err, chatFailureCode)
	}
	return snapshot, nil
}

// DeleteChat forgets a chat, after the user confirmed it, and returns the open one.
//
//	snapshot, err := service.DeleteChat(ctx, id)
func (c *ChatService) DeleteChat(ctx context.Context, id chat.ID) (chat.Snapshot, error) {
	snapshot, err := c.chats.Delete(ctx, id)
	if err != nil {
		return chat.Snapshot{}, codeError(err, chatFailureCode)
	}
	return snapshot, nil
}

// ServiceShutdown ends the process of the open chat and waits for it. Wails calls
// it.
//
//	err := service.ServiceShutdown()
func (c *ChatService) ServiceShutdown() error {
	if c.chats != nil {
		c.chats.Close()
	}
	return nil
}

// chatCodes gives the refusals of package chat a code. The rest is the database.
var chatCodes = []struct {
	cause error
	code  ErrorCode
}{
	{chat.ErrAnswering, codeChatAnswering},
	{chat.ErrEmptyMessage, codeChatEmpty},
	{chat.ErrMessageTooLong, codeChatTooLong},
	{chat.ErrUnknownChat, codeChatUnknown},
	{chat.ErrNotStarted, codeChatNotStarted},
	{chat.ErrSkillsUnread, codeChatSkillsUnread},
}

func chatFailureCode(err error) ErrorCode {
	for _, known := range chatCodes {
		if errors.Is(err, known.cause) {
			return known.code
		}
	}
	return codeChatStorage
}
