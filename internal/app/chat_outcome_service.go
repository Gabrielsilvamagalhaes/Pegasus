package app

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

const (
	// chatOutcomeTold carries a ChatOutcome.
	chatOutcomeTold = "chat:outcome"
	// chatWanted carries a ChatWanted.
	chatWanted = "chat:wanted"
)

// codeChatNoticesNotSaved is translated under errors in locales/en/chatoutcome.json.
const codeChatNoticesNotSaved ErrorCode = "chatoutcome.not_saved"

// ChatOutcome tells the window that an agent of the chat finished, could not, or waits.
//
//	emit(chatOutcomeTold, ChatOutcome{Kind: chat.OutcomeFinished, Agent: 1, HostName: "web-1"})
type ChatOutcome struct {
	Kind           chat.OutcomeKind `json:"kind"`
	Agent          chat.AgentNumber `json:"agent"`
	IsOneOfSeveral bool             `json:"isOneOfSeveral"`
	Title          string           `json:"title"`
	HostName       string           `json:"hostName"`
	// Failure is null unless the answer ended early.
	Failure *chat.Failure `json:"failure"`
	// IsOnDesktop is whether a notification told the user already.
	IsOnDesktop bool `json:"isOnDesktop"`
}

// ChatWanted asks the window for the chat of an agent, whose notification was clicked.
//
//	emit(chatWanted, ChatWanted{Agent: 2})
type ChatWanted struct {
	Agent chat.AgentNumber `json:"agent"`
}

// openingNotifier is the part of DesktopNotifier this service uses.
type openingNotifier interface {
	NotifyOpening(notice OpeningNotice)
}

// chatNoticeSetting is the part of chat.NoticeSetting this service uses.
type chatNoticeSetting interface {
	Enabled() bool
	SetEnabled(ctx context.Context, isEnabled bool) error
}

// chatOutcomeDesk is where the user can be told.
type chatOutcomeDesk struct {
	notifier openingNotifier
	setting  chatNoticeSetting
	focus    *windowFocus
	// raise brings the window back, also from the system tray.
	raise func()
	emit  func(string, ...any) bool
}

// ChatOutcomeService tells the user that the agent is done: in the window, and on the
// desktop while they look elsewhere. A slow desktop holds no agent up.
//
//	service := composeChatOutcomes(deps, database, wails.Event.Emit, focus)
type ChatOutcomeService struct {
	desk chatOutcomeDesk

	mutex  sync.Mutex
	untold []chat.Outcome

	wake    chan struct{}
	closed  chan struct{}
	closing sync.Once
	telling sync.WaitGroup
}

func newChatOutcomeService(desk chatOutcomeDesk) *ChatOutcomeService {
	service := &ChatOutcomeService{desk: desk, wake: make(chan struct{}, 1), closed: make(chan struct{})}
	service.telling.Go(service.tellAll)
	return service
}

// composeChatOutcomes follows the agents of the chat from now on. It needs the chats and
// the guard of the window.
func composeChatOutcomes(
	deps *dependencies, database *sqlitedb.Database, emit func(string, ...any) bool, focus *windowFocus,
) *ChatOutcomeService {
	service := newChatOutcomeService(chatOutcomeDesk{
		notifier: deps.notifier, setting: chat.NewNoticeSetting(context.Background(), database),
		focus: focus, raise: deps.closeGuard.showWindow, emit: emit,
	})
	deps.chats.OnOutcome(service.add)
	return service
}

// add is called while a chat is locked, so it only notes the outcome.
func (c *ChatOutcomeService) add(outcome chat.Outcome) {
	c.mutex.Lock()
	c.untold = append(c.untold, outcome)
	c.mutex.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *ChatOutcomeService) tellAll() {
	for {
		select {
		case <-c.closed:
			return
		case <-c.wake:
		}
		for _, outcome := range c.takeUntold() {
			c.tell(outcome)
		}
	}
}

func (c *ChatOutcomeService) takeUntold() []chat.Outcome {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	untold := c.untold
	c.untold = nil
	return untold
}

func (c *ChatOutcomeService) tell(outcome chat.Outcome) {
	isOnDesktop := !c.desk.focus.hasFocus.Load() && c.desk.setting.Enabled()
	c.desk.emit(chatOutcomeTold, ChatOutcome{
		Kind: outcome.Kind, Agent: outcome.Agent, IsOneOfSeveral: outcome.IsOneOfSeveral, Title: outcome.Title,
		HostName: outcome.HostName, Failure: outcome.Failure, IsOnDesktop: isOnDesktop,
	})
	if !isOnDesktop {
		return
	}
	c.desk.notifier.NotifyOpening(OpeningNotice{
		ID: "chat-agent-" + outcome.Agent.String(), Title: approvalNoticeTitle, Body: chatNoticeText(outcome),
		OnClick: func() {
			c.desk.raise()
			c.desk.emit(chatWanted, ChatWanted{Agent: outcome.Agent})
		},
	})
}

// chatNoticeText names the host and nothing of the chat, as the text of an approval does.
func chatNoticeText(outcome chat.Outcome) string {
	if outcome.Kind == chat.OutcomePaused {
		return "The agents wait for you to let them go on."
	}
	who, what, where := "The agent", "finished", ""
	if outcome.IsOneOfSeveral {
		who = "Agent " + outcome.Agent.String()
	}
	if outcome.Kind == chat.OutcomeFailed {
		what = "could not finish"
	}
	if outcome.HostName != "" {
		where = " on " + outcome.HostName
	}
	return fmt.Sprintf("%s %s%s.", who, what, where)
}

// ServiceShutdown waits for the notification on its way. Wails calls it.
//
//	err := service.ServiceShutdown()
func (c *ChatOutcomeService) ServiceShutdown() error {
	c.closing.Do(func() { close(c.closed) })
	c.telling.Wait()
	return nil
}

// ChatNotices tells whether the desktop tells that an agent finished.
//
//	shown := service.ChatNotices()
func (c *ChatOutcomeService) ChatNotices() bool { return c.desk.setting.Enabled() }

// SetChatNotices saves whether the desktop tells that an agent finished.
//
//	err := service.SetChatNotices(ctx, false)
func (c *ChatOutcomeService) SetChatNotices(ctx context.Context, isEnabled bool) error {
	if err := c.desk.setting.SetEnabled(ctx, isEnabled); err != nil {
		return &CodedError{Code: codeChatNoticesNotSaved, Detail: err.Error()}
	}
	slog.Info("chat_notices_changed", "enabled", isEnabled)
	return nil
}
