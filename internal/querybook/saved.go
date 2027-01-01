package querybook

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
)

const (
	maxNameLength = 100
	// maxTextBytes leaves room for any query, and none for a dump of a database.
	maxTextBytes = 100_000
)

const (
	selectSaved = `SELECT id, name, text, database, connection_id IS NULL FROM saved_queries
		WHERE connection_id = ? OR connection_id IS NULL ORDER BY name COLLATE NOCASE, id`
	insertSaved = `INSERT INTO saved_queries (connection_id, name, text, database, id) VALUES (?, ?, ?, ?, ?)`
	updateSaved = `UPDATE saved_queries SET connection_id = ?, name = ?, text = ?, database = ? WHERE id = ?`
	deleteSaved = `DELETE FROM saved_queries WHERE id = ?`
)

// SavedID identifies a saved query.
//
//	var id querybook.SavedID = "K7Q2..."
type SavedID string

// Details is what the user says about a saved query.
//
//	details := querybook.Details{Name: "Best customers", Text: "SELECT ...", Database: "shop"}
type Details struct {
	Name string `json:"name"`
	Text string `json:"text"`
	// Database is where it runs. It is empty for a query of all connections, and for the
	// one in use.
	Database string `json:"database"`
	// InAll offers it in every connection, and not only in the one it was saved from.
	InAll bool `json:"inAll"`
}

// SavedQuery is a query that the user gave a name.
//
//	for _, query := range queries { show(query.Name) }
type SavedQuery struct {
	ID SavedID `json:"id"`
	Details
}

// Saved stores the queries that the user saved.
//
//	saved := querybook.NewSaved(storage)
type Saved struct{ storage Storage }

// NewSaved returns the saved queries in storage.
//
//	saved := querybook.NewSaved(storage)
func NewSaved(storage Storage) *Saved { return &Saved{storage: storage} }

// List returns the queries of a connection and those of all connections, by name.
//
//	queries, err := saved.List(ctx, connection.ID)
func (s *Saved) List(ctx context.Context, connection database.ID) ([]SavedQuery, error) {
	read := func(rows *sql.Rows) (SavedQuery, error) {
		var next SavedQuery
		return next, rows.Scan(&next.ID, &next.Name, &next.Text, &next.Database, &next.InAll)
	}
	listed, err := listRows(ctx, s.storage, read, selectSaved, connection)
	if err != nil {
		return nil, fmt.Errorf("list the saved queries of connection %q: %w", connection, err)
	}
	return listed, nil
}

// Save keeps a query as one of connection, or of all. An empty id makes a new one. It
// fails with ErrNameTaken when another one in the list of the connection has the name.
//
//	query, err := saved.Save(ctx, connection.ID, "", details)
func (s *Saved) Save(ctx context.Context, connection database.ID, id SavedID, details Details) (SavedQuery, error) {
	details = details.normalized()
	if err := details.validate(); err != nil {
		return SavedQuery{}, err
	}
	if err := s.checkName(ctx, connection, id, details.Name); err != nil {
		return SavedQuery{}, err
	}
	statement := updateSaved
	if id == "" {
		statement, id = insertSaved, SavedID(rand.Text())
	}
	owner := sql.NullString{String: string(connection), Valid: !details.InAll}
	if err := s.changeOne(ctx, id, statement, owner, details.Name, details.Text, details.Database, id); err != nil {
		return SavedQuery{}, err
	}
	return SavedQuery{ID: id, Details: details}, nil
}

// Delete removes a saved query.
//
//	err := saved.Delete(ctx, query.ID)
func (s *Saved) Delete(ctx context.Context, id SavedID) error {
	return s.changeOne(ctx, id, deleteSaved, id)
}

// checkName compares in Go: SQLite ignores the case of ASCII alone.
func (s *Saved) checkName(ctx context.Context, connection database.ID, id SavedID, name string) error {
	listed, err := s.List(ctx, connection)
	if err != nil {
		return err
	}
	for _, other := range listed {
		if other.ID != id && strings.EqualFold(other.Name, name) {
			return &Failure{code: "name_taken", value: name, expected: "a name that no other query has", cause: ErrNameTaken}
		}
	}
	return nil
}

func (s *Saved) changeOne(ctx context.Context, id SavedID, statement string, arguments ...any) error {
	changed, err := change(ctx, s.storage, statement, arguments...)
	if err != nil {
		return fmt.Errorf("write saved query %q: %w", id, err)
	}
	if changed == 0 {
		return &Failure{code: "not_found", value: string(id), expected: "the ID of a saved query", cause: ErrNotFound}
	}
	return nil
}

func (d Details) normalized() Details {
	d.Name = strings.TrimSpace(d.Name)
	if d.InAll {
		d.Database = ""
	}
	return d
}

func (d Details) validate() error {
	if d.Name == "" || utf8.RuneCountInString(d.Name) > maxNameLength {
		return &Failure{code: "invalid_name", value: d.Name, expected: "a name of 1-100 characters", cause: ErrInvalid}
	}
	if strings.TrimSpace(d.Text) == "" || len(d.Text) > maxTextBytes {
		value := fmt.Sprintf("%d bytes", len(d.Text))
		return &Failure{code: "invalid_text", value: value, expected: "a query of up to 100000 bytes", cause: ErrInvalid}
	}
	return nil
}
