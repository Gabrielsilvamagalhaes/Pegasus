package approval

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
)

const (
	selectNotices = `SELECT is_enabled FROM approval_notice_settings WHERE id = 1`
	upsertNotices = `INSERT INTO approval_notice_settings (id, is_enabled) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET is_enabled = excluded.is_enabled`
)

// NoticeSetting is whether the desktop tells the user of a request that waits,
// as they chose. It does unless they turned it off.
//
//	setting := approval.NewNoticeSetting(ctx, database)
//	err := setting.SetEnabled(ctx, false)
type NoticeSetting struct {
	database  Database
	isEnabled atomic.Bool
}

// NewNoticeSetting reads what was saved last. When that cannot be read it is on:
// a notification too many costs less than an agent nobody answers.
//
//	setting := approval.NewNoticeSetting(ctx, database)
func NewNoticeSetting(ctx context.Context, database Database) *NoticeSetting {
	setting := &NoticeSetting{database: database}
	isEnabled, err := setting.read(ctx)
	if err != nil {
		slog.Error("approval_notices_unreadable", "error", err.Error())
	}
	setting.isEnabled.Store(isEnabled || err != nil)
	return setting
}

func (n *NoticeSetting) read(ctx context.Context) (isEnabled bool, err error) {
	handle, err := n.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	err = handle.QueryRowContext(ctx, selectNotices).Scan(&isEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return isEnabled, err
}

// Enabled tells whether the desktop tells of a request.
//
//	shown := setting.Enabled()
func (n *NoticeSetting) Enabled() bool { return n.isEnabled.Load() }

// SetEnabled saves the choice. When it cannot be saved nothing changes.
//
//	err := setting.SetEnabled(ctx, false)
func (n *NoticeSetting) SetEnabled(ctx context.Context, isEnabled bool) error {
	handle, err := n.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the approval notices: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertNotices, isEnabled); err != nil {
		return fmt.Errorf("save the approval notices: %w", err)
	}
	n.isEnabled.Store(isEnabled)
	return nil
}
