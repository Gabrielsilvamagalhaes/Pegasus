package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

// SavedAgent is an agent as it was last, to bring it back with Team.Restore.
//
//	team.Restore(ctx, []chat.SavedAgent{{Number: 1, ChatID: id, IsFront: true}})
type SavedAgent struct {
	Number AgentNumber `json:"number"`
	// ChatID is of no chat when nobody asked the agent anything yet.
	ChatID ID `json:"chatId"`
	// Title is for an agent that another one opened and that did not begin yet.
	Title string `json:"title,omitempty"`
	// OpenedBy is 0 for the user.
	OpenedBy AgentNumber `json:"openedBy,omitempty"`
	// Engine answers it. Unless HasOwnEngine, it is the one the user chose for every agent.
	Engine       Engine `json:"engine"`
	HasOwnEngine bool   `json:"hasOwnEngine,omitempty"`
	IsFront      bool   `json:"isFront,omitempty"`
	// IsCutOff is whether it was in the middle of a turn.
	IsCutOff bool `json:"isCutOff,omitempty"`
	// IsStopped is whether the user stopped it, so that only they can wake it.
	IsStopped bool `json:"isStopped,omitempty"`
	// Asked is nil unless the user waits for its answer.
	Asked *SavedRequest `json:"asked,omitempty"`
	// Awaits has the agents it asked, and Owes the ones that asked it.
	Awaits []AgentNumber `json:"awaits,omitempty"`
	Owes   []AgentNumber `json:"owes,omitempty"`
	// Letters were written to it and not delivered.
	Letters []SavedLetter `json:"letters,omitempty"`
}

// SavedRequest is what the user waits for from an agent, to tell them once it is done.
//
//	chat.SavedRequest{HostName: "web-prod-1"}
type SavedRequest struct {
	// HostName is empty when they asked about no host.
	HostName string `json:"hostName,omitempty"`
}

// SavedLetter is a message that did not reach its agent.
//
//	chat.SavedLetter{From: 2, Text: "It is the last commit."}
type SavedLetter struct {
	// From is 0 for a notice of Pegasus.
	From        AgentNumber `json:"from,omitempty"`
	Text        string      `json:"text"`
	WantsAnswer bool        `json:"wantsAnswer,omitempty"`
}

const (
	selectOpenAgents = `SELECT is_reopening, agents FROM chat_open_agents WHERE id = 1`
	upsertOpenAgents = `INSERT INTO chat_open_agents (id, agents) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET agents = excluded.agents`
	upsertReopening = `INSERT INTO chat_open_agents (id, is_reopening) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET is_reopening = excluded.is_reopening`
)

// Reopening is whether the agents that were open last come back when Pegasus starts,
// and where they are kept. They do unless the user turned it off.
//
//	reopening := chat.NewReopening(ctx, database, team)
type Reopening struct {
	database Database

	mu   sync.Mutex
	isOn bool
}

// NewReopening brings the agents back into team and keeps what becomes of them. What
// cannot be read does not come back. Call it after NewSeveralSetting, which says how many
// agents there can be.
//
//	reopening := chat.NewReopening(ctx, database, team)
func NewReopening(ctx context.Context, database Database, team *Team) *Reopening {
	r := &Reopening{database: database, isOn: true}
	isOn, agents, err := r.read(ctx)
	if err != nil {
		slog.Error("chat_open_agents_unreadable", "error", err.Error())
	} else {
		r.isOn = isOn
	}
	if r.isOn {
		team.Restore(ctx, agents)
	}
	team.keepIn(r)
	return r
}

func (r *Reopening) read(ctx context.Context) (isOn bool, agents []SavedAgent, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return true, nil, err
	}
	var encoded []byte
	err = handle.QueryRowContext(ctx, selectOpenAgents).Scan(&isOn, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil, nil
	}
	if err != nil {
		return true, nil, err
	}
	// The choice counts even when the agents are unreadable.
	if err := json.Unmarshal(encoded, &agents); err != nil {
		slog.Error("chat_open_agents_unreadable", "error", err.Error())
		return isOn, nil, nil
	}
	return isOn, agents, nil
}

// IsOn returns whether the agents come back.
//
//	checkbox.Checked = reopening.IsOn()
func (r *Reopening) IsOn() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.isOn
}

// Set saves the choice, which counts from the next start. When it cannot be saved nothing
// changes.
//
//	err := reopening.Set(ctx, false)
func (r *Reopening) Set(ctx context.Context, isOn bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.write(ctx, upsertReopening, isOn); err != nil {
		return fmt.Errorf("save whether the chat comes back: %w", err)
	}
	r.isOn = isOn
	return nil
}

// keep writes the agents that are open now over those of before.
func (r *Reopening) keep(ctx context.Context, agents []SavedAgent) error {
	encoded, err := json.Marshal(agents)
	if err != nil {
		return fmt.Errorf("save the open agents: %w", err)
	}
	if err := r.write(ctx, upsertOpenAgents, string(encoded)); err != nil {
		return fmt.Errorf("save the open agents: %w", err)
	}
	return r.keepEngines(ctx, agents)
}

// keepEngines has the agents come back with an earlier chat as they answer now.
func (r *Reopening) keepEngines(ctx context.Context, agents []SavedAgent) error {
	for _, each := range agents {
		if err := r.write(ctx, updateMemberEngine, each.HasOwnEngine, each.Engine.Model, each.Engine.Effort, each.ChatID); err != nil {
			return fmt.Errorf("save the engine of agent %d: %w", each.Number, err)
		}
	}
	return nil
}

func (r *Reopening) write(ctx context.Context, statement string, values ...any) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	_, err = handle.ExecContext(ctx, statement, values...)
	return err
}
