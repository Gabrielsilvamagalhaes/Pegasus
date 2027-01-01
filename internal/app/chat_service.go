package app

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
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
	codeChatOneAgent       ErrorCode = "chat.one_agent"
	codeChatTooManyAgents  ErrorCode = "chat.too_many_agents"
	codeChatUnknownAgent   ErrorCode = "chat.unknown_agent"
	codeChatAgentsWorking  ErrorCode = "chat.agents_working"
	codeChatLastAgent      ErrorCode = "chat.last_agent"
	codeChatModels         ErrorCode = "chat.models_unread"
	codeChatEngine         ErrorCode = "chat.invalid_engine"
	codeChatSkillsUnread   ErrorCode = "chat.skills_unread"
	codeChatAttachmentGone ErrorCode = "chat.attachment_gone"
	codeChatTooManyFiles   ErrorCode = "chat.too_many_files"
	codeChatAlreadyRead    ErrorCode = "chat.already_read"
	codeChatTooManyWaiting ErrorCode = "chat.too_many_waiting"
)

// chatHosts is the part of host.Repository the chat uses.
type chatHosts interface {
	ListAgentAllowed(ctx context.Context) ([]host.Host, error)
}

// chatBlock is the part of mcp.PanicGate the chat uses.
type chatBlock interface {
	Status() mcp.PanicStatus
}

// chatAccount is the part of claudecode.Client the chat uses: what the user has there.
type chatAccount interface {
	SignIn(ctx context.Context) claudecode.SignIn
	Models(ctx context.Context) ([]claudecode.Model, error)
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
	// Model is the Value of one of ChatModels, and empty for the default.
	Model string `json:"model"`
	// Effort is one of the Efforts of the model, and empty for the default.
	Effort string `json:"effort"`
	// Attachments are the IDs of what AttachmentService attached. Text can be empty with
	// them.
	Attachments []attachment.ID `json:"attachments"`
}

// ChatService is the chat with the agent beside the terminal. What the agent says is
// sent as "chat:changed".
//
//	service := NewChatService(deps.chats, deps.hosts, deps.panicGate, newClaudeCodeClient(), deps.attachments)
type ChatService struct {
	chats   *chat.Team
	hosts   chatHosts
	block   chatBlock
	account chatAccount
	// attachments has the files of the messages that are not sent yet.
	attachments *attachment.Shelf
}

// NewChatService returns the service.
//
//	application.NewService(NewChatService(deps.chats, deps.hosts, deps.panicGate, newClaudeCodeClient(), deps.attachments))
func NewChatService(
	chats *chat.Team, hosts chatHosts, block chatBlock, account chatAccount, attachments *attachment.Shelf,
) *ChatService {
	return &ChatService{chats: chats, hosts: hosts, block: block, account: account, attachments: attachments}
}

// CurrentChat returns the open chat.
//
//	snapshot := service.CurrentChat()
func (c *ChatService) CurrentChat() chat.Snapshot { return c.chats.Current() }

// ChatSignIn tells whether the user is signed in to Claude Code. It runs `claude`,
// so ask on demand and not in a loop.
//
//	signIn := service.ChatSignIn(ctx)
func (c *ChatService) ChatSignIn(ctx context.Context) claudecode.SignIn { return c.account.SignIn(ctx) }

// ChatModels returns the models the user can choose, the default first. It runs
// `claude`, so ask on demand and not in a loop.
//
//	models, err := service.ChatModels(ctx)
func (c *ChatService) ChatModels(ctx context.Context) ([]claudecode.Model, error) {
	models, err := c.account.Models(ctx)
	if err != nil {
		return nil, codeError(err, func(error) ErrorCode { return codeChatModels })
	}
	return models, nil
}

// SendChatMessage asks the agent, or writes to it while it works. It fails without sending anything while the agent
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
	if err := c.sendWithFiles(ctx, message, place); err != nil {
		return codeError(err, chatFailureCode)
	}
	// Someone who stopped the agent while the message was on its way meant this
	// answer too.
	if c.block.Status().Blocked {
		c.chats.StopAll()
	}
	return nil
}

// sendWithFiles leaves the files attached when the message was not sent.
func (c *ChatService) sendWithFiles(ctx context.Context, message ChatMessage, place chat.Place) error {
	files, err := c.attachments.Get(message.Attachments)
	if err != nil {
		return err
	}
	engine := chat.Engine{Model: message.Model, Effort: message.Effort}
	asked := chat.Message{Text: message.Text, Attachments: files, Place: place, Engine: engine}
	if err := c.chats.Send(ctx, asked); err != nil {
		return err
	}
	c.attachments.NoteSent(files)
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

// TakeBackChatMessage takes back a message that waits for the agent, with its files. It
// fails when the agent read it meanwhile.
//
//	err := service.TakeBackChatMessage(ctx, snapshot.Waiting[0].ID)
func (c *ChatService) TakeBackChatMessage(ctx context.Context, id chat.WaitingID) error {
	message, err := c.chats.TakeBack(ctx, id)
	if err != nil {
		return codeError(err, chatFailureCode)
	}
	c.attachments.PutBack(message.Attachments)
	return nil
}

// SendChatMessageNow has the agent read a message that waits at once, which ends the step
// it is at.
//
//	err := service.SendChatMessageNow(snapshot.Waiting[0].ID)
func (c *ChatService) SendChatMessageNow(id chat.WaitingID) error {
	if err := c.chats.SendNow(id); err != nil {
		return codeError(err, chatFailureCode)
	}
	return nil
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

// OpenEarlierChat goes on with an earlier chat and the agents that worked beside it. It
// fails with "chat.agents_working" when one of the agents of now would be ended in its
// work.
//
//	snapshot, err := service.OpenEarlierChat(ctx, earlier[0].ID)
func (c *ChatService) OpenEarlierChat(ctx context.Context, id chat.ID) (chat.Snapshot, error) {
	return codeOpenedChat(c.chats.Open(ctx, id))
}

// OpenEarlierChatInstead is OpenEarlierChat once the user agreed to end that work.
//
//	snapshot, err := service.OpenEarlierChatInstead(ctx, earlier[0].ID)
func (c *ChatService) OpenEarlierChatInstead(ctx context.Context, id chat.ID) (chat.Snapshot, error) {
	return codeOpenedChat(c.chats.OpenInstead(ctx, id))
}

func codeOpenedChat(snapshot chat.Snapshot, err error) (chat.Snapshot, error) {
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

// ServiceShutdown ends the process of every agent of the chat and waits for them. Wails calls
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
	{chat.ErrOneAgentOnly, codeChatOneAgent},
	{chat.ErrTooManyAgents, codeChatTooManyAgents},
	{chat.ErrUnknownAgent, codeChatUnknownAgent},
	{chat.ErrAgentsWorking, codeChatAgentsWorking},
	{chat.ErrLastAgent, codeChatLastAgent},
	{chat.ErrInvalidEngine, codeChatEngine},
	{chat.ErrSkillsUnread, codeChatSkillsUnread},
	{chat.ErrAlreadyRead, codeChatAlreadyRead},
	{chat.ErrTooManyWaiting, codeChatTooManyWaiting},
	{attachment.ErrGone, codeChatAttachmentGone},
	{attachment.ErrTooMany, codeChatTooManyFiles},
}

func chatFailureCode(err error) ErrorCode {
	for _, known := range chatCodes {
		if errors.Is(err, known.cause) {
			return known.code
		}
	}
	return codeChatStorage
}
