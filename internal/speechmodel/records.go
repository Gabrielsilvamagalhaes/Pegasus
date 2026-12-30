package speechmodel

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns.
//
//	database := sqlitedb.New(path, speechmodel.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	selectRecords = `SELECT id, phrase_milliseconds, is_chosen FROM speech_models`
	upsertTime    = `INSERT INTO speech_models (id, phrase_milliseconds) VALUES (?, ?)
		ON CONFLICT (id) DO UPDATE SET phrase_milliseconds = excluded.phrase_milliseconds`
	addRecord    = `INSERT INTO speech_models (id) VALUES (?) ON CONFLICT (id) DO NOTHING`
	updateChosen = `UPDATE speech_models SET is_chosen = (id = ?)`
)

// Database is where the records are. *sqlitedb.Database implements it.
//
//	records := speechmodel.NewRecords(database)
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Record is what the user chose and what was measured for one model.
//
//	Record{PhraseTime: 2 * time.Second, IsChosen: true}
type Record struct {
	PhraseTime time.Duration
	IsChosen   bool
}

// Records keeps what the files of the models do not tell.
//
//	records := speechmodel.NewRecords(database)
type Records struct{ database Database }

// NewRecords returns the records in database.
//
//	records := speechmodel.NewRecords(database)
func NewRecords(database Database) *Records { return &Records{database: database} }

// Read returns what is known of every model.
//
//	known, err := records.Read(ctx)
func (r *Records) Read(ctx context.Context) (map[ID]Record, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectRecords)
	if err != nil {
		return nil, fmt.Errorf("read the speech models: %w", err)
	}
	defer func() { _ = rows.Close() }()
	return scanRecords(rows)
}

func scanRecords(rows *sql.Rows) (map[ID]Record, error) {
	known := map[ID]Record{}
	for rows.Next() {
		var id ID
		var milliseconds int64
		var record Record
		if err := rows.Scan(&id, &milliseconds, &record.IsChosen); err != nil {
			return nil, fmt.Errorf("read a speech model: %w", err)
		}
		record.PhraseTime = time.Duration(milliseconds) * time.Millisecond
		known[id] = record
	}
	return known, rows.Err()
}

// SaveTime keeps how long a short phrase takes with a model.
//
//	err := records.SaveTime(ctx, model.ID, 1900*time.Millisecond)
func (r *Records) SaveTime(ctx context.Context, id ID, phraseTime time.Duration) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, upsertTime, id, phraseTime.Milliseconds()); err != nil {
		return fmt.Errorf("save the speed of a speech model: %w", err)
	}
	return nil
}

// Choose makes a model the one in use, in place of any other.
//
//	err := records.Choose(ctx, model.ID)
func (r *Records) Choose(ctx context.Context, id ID) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, addRecord, id); err != nil {
		return fmt.Errorf("choose a speech model: %w", err)
	}
	if _, err := handle.ExecContext(ctx, updateChosen, id); err != nil {
		return fmt.Errorf("choose a speech model: %w", err)
	}
	return nil
}
