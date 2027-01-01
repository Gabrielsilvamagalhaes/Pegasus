package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// countedModels is a FakeChatAccount that counts the questions.
type countedModels struct {
	FakeChatAccount
	asked int
}

func (c *countedModels) Models(ctx context.Context) ([]claudecode.Model, error) {
	c.asked++
	return c.FakeChatAccount.Models(ctx)
}

// openingTeam returns what agent 1 reaches the others by.
func openingTeam(t *testing.T) (chatTeam, *chat.Team, *countedModels) {
	t.Helper()
	doors, programs, folder := chattest.NewDoors(), chattest.NewPrograms(t), t.TempDir()
	team := chat.NewTeam(func() *chat.Conversations {
		return chat.NewConversations(programs, &chattest.FakeStore{}, folder)
	}, doors)
	t.Cleanup(team.Close)
	team.SetSeveral(true)
	if err := team.Send(t.Context(), chat.Message{Text: chattest.AskSlow}); err != nil {
		t.Fatal(err)
	}
	models := &countedModels{FakeChatAccount: FakeChatAccount{Listed: []claudecode.Model{
		{Name: "Opus", Efforts: []string{"low", "high"}}, {Value: "haiku", Name: "Haiku"},
		{Value: "sonnet", Name: "Sonnet", Efforts: []string{"low", "high"}},
	}}}
	return chatTeam{colleague: doors.Of(1), models: &chatModelList{source: models}}, team, models
}

func TestAnAgentOfTheChatOpensOneWithAModelOfClaudeCode(t *testing.T) {
	first, team, models := openingTeam(t)
	if got := first.Models(t.Context()); len(got) != 2 || got[0].Model != "haiku" || len(got[1].Efforts) != 2 {
		t.Errorf("Models() = %+v, want those with a value", got)
	}
	for wanted, input := range map[string]mcp.OpenAgentInput{
		"with a model and an effort":       {Model: "sonnet", Effort: "high"},
		"with an effort of the user's own": {Effort: "low"},
		"as the user has it":               {},
	} {
		input.Message = chattest.AskSlow
		got, err := first.Open(t.Context(), input)
		if err != nil || got.Status != "sent" || got.Model != input.Model || got.Effort != input.Effort {
			t.Errorf("Open() %s = %+v, %v", wanted, got, err)
		}
	}
	if agents := team.Status().Agents; len(agents) != chat.MaxAgents {
		t.Errorf("there are %d agents", len(agents))
	}
	if models.asked != 1 {
		t.Errorf("Claude Code was asked %d times for its models", models.asked)
	}
}

func TestAnAgentReadsWhyItCannotOpenAnother(t *testing.T) {
	first, team, models := openingTeam(t)
	refused := func(input mcp.OpenAgentInput, want string) {
		t.Helper()
		var readable *mcp.AgentError
		if _, err := first.Open(t.Context(), input); !errors.As(err, &readable) || !strings.Contains(readable.Message, want) {
			t.Errorf("Open(%+v) error = %v, want %q", input, err, want)
		}
	}
	refused(mcp.OpenAgentInput{Message: "hi", Model: "gpt"}, "take one of haiku, sonnet")
	refused(mcp.OpenAgentInput{Message: "hi", Model: "haiku", Effort: "high"}, "no effort to choose")
	refused(mcp.OpenAgentInput{Message: "hi", Model: "sonnet", Effort: "most"}, "take one of low, high")
	refused(mcp.OpenAgentInput{}, "is empty")
	first.models = &chatModelList{source: models}
	models.Listed, models.Err = nil, errors.New("too old")
	refused(mcp.OpenAgentInput{Message: "hi", Model: "haiku"}, "leave model and effort out")
	if got := first.Models(t.Context()); len(got) != 0 {
		t.Errorf("Models() = %+v", got)
	}
	team.SetOpening(false)
	refused(mcp.OpenAgentInput{Message: "hi"}, "does not let agents open others")
	team.SetOpening(true)
	for range chat.MaxAgents - 1 {
		if _, err := team.OpenAgent(); err != nil {
			t.Fatal(err)
		}
	}
	refused(mcp.OpenAgentInput{Message: "hi"}, "4 agents already")
	team.StopAll()
	refused(mcp.OpenAgentInput{Message: "hi"}, "stopped the agents")
}

func TestChatAgentsServiceBringsAnAgentBackAndChoosesItsEngine(t *testing.T) {
	f := newChatAgentsFixture(t)
	if err := f.SetSeveralChatAgents(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	if err := f.ChooseChatAgentEngine(1, chat.Engine{Model: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if got := f.ChatAgents().Agents[0].OwnEngine; got == nil || got.Model != "haiku" {
		t.Errorf("OwnEngine = %+v", got)
	}
	if err := f.ChooseChatAgentEngine(1, chat.Engine{Model: "--x"}); codeOf(err) != codeChatEngine {
		t.Errorf("ChooseChatAgentEngine() error = %v", err)
	}
	if _, err := f.ReopenChatAgent(t.Context(), 2); codeOf(err) != codeChatUnknownAgent {
		t.Errorf("ReopenChatAgent() error = %v", err)
	}
	if err := f.SetChatAgentsOpening(t.Context(), false); err != nil || f.ChatAgents().CanOpen {
		t.Errorf("SetChatAgentsOpening() = %v", err)
	}
	f.setting.Err = errors.New("disk full")
	if err := f.SetChatAgentsOpening(t.Context(), true); codeOf(err) != codeChatStorage {
		t.Errorf("SetChatAgentsOpening() error = %v", err)
	}
}
