package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// chatModelSource is the part of claudecode.Client that knows the models.
type chatModelSource interface {
	Models(ctx context.Context) ([]claudecode.Model, error)
}

// chatModelList asks for the models once: each question runs `claude`.
type chatModelList struct {
	source chatModelSource
	mutex  sync.Mutex
	known  []claudecode.Model
}

func (l *chatModelList) list(ctx context.Context) ([]claudecode.Model, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if len(l.known) > 0 {
		return l.known, nil
	}
	known, err := l.source.Models(ctx)
	l.known = known
	return known, err
}

// What an agent reads when it cannot open another one.
const (
	openingOffText   = "The user does not let agents open others. Work with those that are open, or do the work yourself"
	openedAgentText  = "Another agent opened you, so you cannot open more. Do the work yourself, or say what is missing"
	tooManyText      = "There are %d agents already, which is the most. Give the work to one that is done, or do it yourself"
	allStoppedText   = "The user stopped the agents. Do not work around that"
	modelsUnreadText = "Claude Code does not tell its models right now: leave model and effort out"
	modelUnknownText = "There is no model %q: take one of %s, or leave it out"
	effortlessText   = "This model has no effort to choose: leave effort out"
	effortWrongText  = "The model has no effort %q: take one of %s, or leave it out"
)

// Models implements mcp.AgentTeam. Without the models an agent opens others with the one
// of the user.
func (c chatTeam) Models(ctx context.Context) []mcp.ListedAgentModel {
	if !c.colleague.CanOpen() {
		return nil
	}
	known, err := c.models.list(ctx)
	if err != nil {
		slog.Warn("chat_models_unread", "error", err.Error())
	}
	listed := []mcp.ListedAgentModel{}
	for _, model := range known {
		// The one without a value is what the agent gets by leaving the model out.
		if model.Value != "" {
			listed = append(listed, mcp.ListedAgentModel{
				Model: model.Value, Name: model.Name, Note: model.Note, Efforts: model.Efforts,
			})
		}
	}
	return listed
}

// Open implements mcp.AgentTeam.
func (c chatTeam) Open(ctx context.Context, input mcp.OpenAgentInput) (mcp.OpenAgentOutput, error) {
	engine, err := c.engineOf(ctx, input)
	if err != nil {
		return mcp.OpenAgentOutput{}, err
	}
	opened, err := c.colleague.Open(chat.NewAgent{Work: input.Work, Message: input.Message, Engine: engine})
	if err != nil {
		return mcp.OpenAgentOutput{}, refusedOpening(err)
	}
	output := mcp.OpenAgentOutput{Agent: int(opened.Number), Status: string(opened.Delivery), Notice: messageSentText}
	if opened.Delivery == chat.DeliveryHeld {
		output.Notice = messageHeldText
	}
	if engine != nil {
		output.Model, output.Effort = engine.Model, engine.Effort
	}
	return output, nil
}

// engineOf returns nil when the agent leaves the choice to the user. An effort alone is
// for the model of the user.
func (c chatTeam) engineOf(ctx context.Context, input mcp.OpenAgentInput) (*chat.Engine, error) {
	if input.Model == "" && input.Effort == "" {
		return nil, nil //nolint:nilnil // No engine of its own is an answer.
	}
	known, err := c.models.list(ctx)
	if err != nil {
		return nil, &mcp.AgentError{Message: modelsUnreadText}
	}
	engine := &chat.Engine{Model: input.Model, Effort: input.Effort}
	if engine.Model == "" {
		engine.Model = c.colleague.UserEngine().Model
	}
	return engine, checkEngine(*engine, known)
}

func checkEngine(engine chat.Engine, known []claudecode.Model) error {
	at := slices.IndexFunc(known, func(model claudecode.Model) bool { return model.Value == engine.Model })
	if at < 0 {
		values := []string{}
		for _, model := range known {
			if model.Value != "" {
				values = append(values, model.Value)
			}
		}
		return &mcp.AgentError{Message: fmt.Sprintf(modelUnknownText, engine.Model, strings.Join(values, ", "))}
	}
	efforts := known[at].Efforts
	switch {
	case engine.Effort == "" || slices.Contains(efforts, engine.Effort):
		return nil
	case len(efforts) == 0:
		return &mcp.AgentError{Message: effortlessText}
	default:
		return &mcp.AgentError{Message: fmt.Sprintf(effortWrongText, engine.Effort, strings.Join(efforts, ", "))}
	}
}

func refusedOpening(err error) error {
	switch {
	case errors.Is(err, chat.ErrOpeningOff), errors.Is(err, chat.ErrOneAgentOnly):
		return &mcp.AgentError{Message: openingOffText}
	case errors.Is(err, chat.ErrOpenedAgent):
		return &mcp.AgentError{Message: openedAgentText}
	case errors.Is(err, chat.ErrTooManyAgents):
		return &mcp.AgentError{Message: fmt.Sprintf(tooManyText, chat.MaxAgents)}
	case errors.Is(err, chat.ErrAgentStopped):
		return &mcp.AgentError{Message: allStoppedText}
	default:
		return refusedText(err)
	}
}
