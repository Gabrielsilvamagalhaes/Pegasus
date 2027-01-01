package chat

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// Engine is the model that answers and how much it thinks before it does. What is empty
// is as Claude Code has it on this computer.
//
//	chat.Engine{Model: "sonnet", Effort: "high"}
type Engine struct {
	Model string `json:"model"`
	// Effort is one of the levels Claude Code lists for the model.
	Effort string `json:"effort"`
}

// ErrInvalidEngine means a model or an effort that Claude Code cannot have listed.
var ErrInvalidEngine = errors.New("invalid model or effort")

// engineValue keeps a value from being read as another option of `claude`. The names of
// models and levels are of Claude Code, which refuses those it does not know.
var engineValue = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._:/@\[\]-]{0,255})?$`)

func (e Engine) check() error {
	for name, value := range map[string]string{"model": e.Model, "effort": e.Effort} {
		if !engineValue.MatchString(value) {
			return fmt.Errorf("%w: %s %q: expected a value that Claude Code lists", ErrInvalidEngine, name, value)
		}
	}
	return nil
}

func (e Engine) arguments() []string {
	var args []string
	if e.Model != "" {
		args = append(args, "--model", e.Model)
	}
	if e.Effort != "" {
		args = append(args, "--effort", e.Effort)
	}
	return args
}

// environment has the effort too: Claude Code takes the variable before the argument, so
// one of the user would win over what they chose in the chat
// (code.claude.com/docs/en/model-config, "Adjust effort level").
func (e Engine) environment() []string {
	if e.Effort == "" {
		return nil
	}
	return []string{"CLAUDE_CODE_EFFORT_LEVEL=" + e.Effort}
}

// choose has the next message answered by the engine, also one of another agent. The
// answer that is given now goes on.
func (c *Conversations) choose(engine Engine) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.engine = engine
}

// choose takes the engine of the last message of the user for every agent without one of
// its own: one can be woken by another before the user writes to it. To an agent that has
// its own it counts for that one alone.
func (t *Team) choose(engine Engine) {
	t.mu.Lock()
	chosen := []*seat{t.front}
	if t.front.own != nil {
		t.front.own = &engine
	} else {
		t.engine = engine
		chosen = slices.DeleteFunc(slices.Clone(t.seats), func(s *seat) bool { return s.own != nil })
	}
	t.mu.Unlock()
	for _, s := range chosen {
		s.chats.choose(engine)
	}
}

// ChooseEngine gives an agent an engine of its own, from its next turn on.
//
//	err := team.ChooseEngine(2, chat.Engine{Model: "haiku", Effort: "low"})
func (t *Team) ChooseEngine(number AgentNumber, engine Engine) error {
	if err := engine.check(); err != nil {
		return err
	}
	t.mu.Lock()
	s := t.seatOf(number)
	if s != nil {
		s.own = &engine
	}
	t.mu.Unlock()
	if s == nil {
		return fmt.Errorf("agent %d: %w", number, ErrUnknownAgent)
	}
	s.chats.choose(engine)
	t.noteAgents()
	return nil
}
