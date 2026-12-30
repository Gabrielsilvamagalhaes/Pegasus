package chat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

const (
	selectSeveral = `SELECT is_several FROM chat_agent_settings WHERE id = 1`
	upsertSeveral = `INSERT INTO chat_agent_settings (id, is_several) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET is_several = excluded.is_several`
)

// SeveralSetting is whether the chat can have several agents, as the user chose. It
// cannot unless they turned it on.
//
//	setting := chat.NewSeveralSetting(ctx, database, team)
//	err := setting.Set(ctx, true)
type SeveralSetting struct {
	database Database
	team     *Team
}

// NewSeveralSetting applies what was saved last to team. When that cannot be read the
// chat has one agent.
//
//	setting := chat.NewSeveralSetting(ctx, database, team)
func NewSeveralSetting(ctx context.Context, database Database, team *Team) *SeveralSetting {
	setting := &SeveralSetting{database: database, team: team}
	isSeveral, err := setting.read(ctx)
	if err != nil {
		slog.Error("chat_agent_setting_unreadable", "error", err.Error())
	}
	team.SetSeveral(isSeveral && err == nil)
	return setting
}

func (s *SeveralSetting) read(ctx context.Context) (isSeveral bool, err error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	err = handle.QueryRowContext(ctx, selectSeveral).Scan(&isSeveral)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return isSeveral, err
}

// Set saves the choice and applies it. Turning it off closes every agent but the one in
// front. When it cannot be saved nothing changes.
//
//	err := setting.Set(ctx, false)
func (s *SeveralSetting) Set(ctx context.Context, isSeveral bool) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save whether the chat has several agents: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertSeveral, isSeveral); err != nil {
		return fmt.Errorf("save whether the chat has several agents: %w", err)
	}
	s.team.SetSeveral(isSeveral)
	return nil
}
