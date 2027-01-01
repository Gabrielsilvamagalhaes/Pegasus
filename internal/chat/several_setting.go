package chat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

const (
	selectSeveral = `SELECT is_several, can_open FROM chat_agent_settings WHERE id = 1`
	upsertSeveral = `INSERT INTO chat_agent_settings (id, is_several) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET is_several = excluded.is_several`
	upsertOpening = `INSERT INTO chat_agent_settings (id, is_several, can_open) VALUES (1, 0, ?)
		ON CONFLICT (id) DO UPDATE SET can_open = excluded.can_open`
)

// SeveralSetting is whether the chat can have several agents, and whether those can open
// others, as the user chose. There is one agent unless they turned it on. With several,
// each can open others until they turn that off.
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
	isSeveral, canOpen, err := setting.read(ctx)
	if err != nil {
		slog.Error("chat_agent_setting_unreadable", "error", err.Error())
	}
	team.SetOpening(canOpen && err == nil)
	team.SetSeveral(isSeveral && err == nil)
	return setting
}

func (s *SeveralSetting) read(ctx context.Context) (isSeveral, canOpen bool, err error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return false, false, err
	}
	err = handle.QueryRowContext(ctx, selectSeveral).Scan(&isSeveral, &canOpen)
	if errors.Is(err, sql.ErrNoRows) {
		return false, true, nil
	}
	return isSeveral, canOpen, err
}

// Set saves the choice and applies it. Turning it off closes every agent but the one in
// front. When it cannot be saved nothing changes.
//
//	err := setting.Set(ctx, false)
func (s *SeveralSetting) Set(ctx context.Context, isSeveral bool) error {
	if err := s.save(ctx, upsertSeveral, isSeveral); err != nil {
		return fmt.Errorf("save whether the chat has several agents: %w", err)
	}
	s.team.SetSeveral(isSeveral)
	return nil
}

// SetOpening saves whether agents can open others, and applies it. Those that are open
// stay. When it cannot be saved nothing changes.
//
//	err := setting.SetOpening(ctx, false)
func (s *SeveralSetting) SetOpening(ctx context.Context, canOpen bool) error {
	if err := s.save(ctx, upsertOpening, canOpen); err != nil {
		return fmt.Errorf("save whether agents can open others: %w", err)
	}
	s.team.SetOpening(canOpen)
	return nil
}

func (s *SeveralSetting) save(ctx context.Context, statement string, choice bool) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return err
	}
	_, err = handle.ExecContext(ctx, statement, choice)
	return err
}
