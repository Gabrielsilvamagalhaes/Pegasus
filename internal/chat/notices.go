package chat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
)

const (
	selectNotifies = `SELECT notifies FROM chat_notice_settings WHERE id = 1`
	upsertNotifies = `INSERT INTO chat_notice_settings (id, notifies) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET notifies = excluded.notifies`
)

// NoticeSetting is whether the desktop tells of an agent that finished, as the user chose. It does
// unless they turned it off.
//
//	setting := chat.NewNoticeSetting(ctx, database)
//	err := setting.SetEnabled(ctx, false)
type NoticeSetting struct {
	database  Database
	isEnabled atomic.Bool
}

// NewNoticeSetting reads what was saved last. When that cannot be read it is on.
//
//	setting := chat.NewNoticeSetting(ctx, database)
func NewNoticeSetting(ctx context.Context, database Database) *NoticeSetting {
	setting := &NoticeSetting{database: database}
	isEnabled, err := setting.read(ctx)
	if err != nil {
		slog.Error("chat_notices_unreadable", "error", err.Error())
	}
	setting.isEnabled.Store(isEnabled || err != nil)
	return setting
}

func (n *NoticeSetting) read(ctx context.Context) (isEnabled bool, err error) {
	handle, err := n.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	err = handle.QueryRowContext(ctx, selectNotifies).Scan(&isEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return isEnabled, err
}

// Enabled tells whether the desktop tells of an agent that finished.
//
//	if setting.Enabled() { notifier.Notify(title, text) }
func (n *NoticeSetting) Enabled() bool { return n.isEnabled.Load() }

// SetEnabled saves the choice. When it cannot be saved nothing changes.
//
//	err := setting.SetEnabled(ctx, false)
func (n *NoticeSetting) SetEnabled(ctx context.Context, isEnabled bool) error {
	handle, err := n.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the notices of the chat: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertNotifies, isEnabled); err != nil {
		return fmt.Errorf("save the notices of the chat: %w", err)
	}
	n.isEnabled.Store(isEnabled)
	return nil
}
