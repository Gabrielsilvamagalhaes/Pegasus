package chat

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	// selectRoom finds the last team of one chat that has room for the number of the other.
	selectRoom = `SELECT MAX(m.team_id) FROM chat_team_members m
		WHERE (m.chat_id = ?1 AND m.number = ?2 AND NOT EXISTS
			(SELECT 1 FROM chat_team_members o WHERE o.team_id = m.team_id AND o.number = ?4))
		OR (m.chat_id = ?3 AND m.number = ?4 AND NOT EXISTS
			(SELECT 1 FROM chat_team_members o WHERE o.team_id = m.team_id AND o.number = ?2))`
	selectTogether = `SELECT MAX(m.team_id) FROM chat_team_members m
		JOIN chat_team_members o ON o.team_id = m.team_id WHERE m.chat_id = ? AND o.chat_id = ?`
	insertTeam   = `INSERT INTO chat_teams DEFAULT VALUES`
	insertMember = `INSERT OR IGNORE INTO chat_team_members
		(team_id, chat_id, number, opened_by, has_own_engine, engine_model, engine_effort) VALUES (?, ?, ?, ?, ?, ?, ?)`
	selectTeam = `SELECT m.number, m.chat_id, c.title, m.opened_by, m.has_own_engine, m.engine_model, m.engine_effort
		FROM chat_last_teams l JOIN chat_team_members m ON m.team_id = l.team_id JOIN chats c ON c.id = m.chat_id
		WHERE l.chat_id = ? ORDER BY m.number`
	updateMemberEngine = `UPDATE chat_team_members SET has_own_engine = ?, engine_model = ?, engine_effort = ?
		WHERE chat_id = ?`
)

// Link notes that two agents worked together, so that the chat of one brings back the
// other. Both chats were saved before.
//
//	err := chats.Link(ctx, chat.SavedAgent{Number: 1, ChatID: first}, chat.SavedAgent{Number: 2, ChatID: second})
func (r *Repository) Link(ctx context.Context, from, to SavedAgent) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	writing, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("link chats %q and %q: %w", from.ChatID, to.ChatID, err)
	}
	defer func() { _ = writing.Rollback() }()
	if err := link(ctx, writing, from, to); err != nil {
		return fmt.Errorf("link chats %q and %q: %w", from.ChatID, to.ChatID, err)
	}
	return writing.Commit()
}

func link(ctx context.Context, writing *sql.Tx, from, to SavedAgent) error {
	var together sql.NullInt64
	if err := writing.QueryRowContext(ctx, selectTogether, from.ChatID, to.ChatID).Scan(&together); err != nil || together.Valid {
		return err
	}
	team, err := teamFor(ctx, writing, from, to)
	if err != nil {
		return err
	}
	for _, member := range []SavedAgent{from, to} {
		if _, err := writing.ExecContext(ctx, insertMember, team, member.ChatID, member.Number, member.OpenedBy,
			member.HasOwnEngine, member.Engine.Model, member.Engine.Effort); err != nil {
			return err
		}
	}
	return nil
}

// teamFor returns the team one of the two has with room for the other, or a new one.
func teamFor(ctx context.Context, writing *sql.Tx, from, to SavedAgent) (int64, error) {
	var room sql.NullInt64
	err := writing.QueryRowContext(ctx, selectRoom, from.ChatID, from.Number, to.ChatID, to.Number).Scan(&room)
	if err != nil || room.Valid {
		return room.Int64, err
	}
	added, err := writing.ExecContext(ctx, insertTeam)
	if err != nil {
		return 0, err
	}
	return added.LastInsertId()
}

// TeamOf returns the agents that worked in a chat and beside it, in the order of their
// numbers. It is empty for a chat that worked alone.
//
//	team, err := chats.TeamOf(ctx, earlier[0].ID)
func (r *Repository) TeamOf(ctx context.Context, id ID) ([]SavedAgent, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectTeam, id)
	if err != nil {
		return nil, fmt.Errorf("read the team of chat %q: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	team := []SavedAgent{}
	for rows.Next() {
		var member SavedAgent
		if err := rows.Scan(&member.Number, &member.ChatID, &member.Title, &member.OpenedBy, &member.HasOwnEngine,
			&member.Engine.Model, &member.Engine.Effort); err != nil {
			return nil, fmt.Errorf("read the team of chat %q: %w", id, err)
		}
		team = append(team, member)
	}
	return team, rows.Err()
}
