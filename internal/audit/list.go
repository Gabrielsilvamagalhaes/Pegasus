package audit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	selectEntries = `SELECT seq, recorded_at, client_id, session_id, host_id, host_name,
		command, cut, invalid_input, is_transfer, shared, is_input, is_query, database_name, decision, outcome, exit_code FROM audit_entries`
	ofHost      = `host_id = ?`
	olderThan   = `(recorded_at, seq) < (SELECT recorded_at, seq FROM audit_entries WHERE seq = ?)`
	newestFirst = ` ORDER BY recorded_at DESC, seq DESC LIMIT ?`
	// With max, SQLite takes host_name from the row of the latest entry.
	selectHosts = `SELECT host_id, host_name, max(seq) FROM audit_entries WHERE host_id <> ''
		GROUP BY host_id ORDER BY host_name COLLATE NOCASE, host_id`
)

// List returns up to PageSize entries, newest first.
//
//	page, err := journal.List(ctx, audit.Query{})
func (r *Repository) List(ctx context.Context, query Query) (page Page, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Page{}, err
	}
	statement, arguments := listStatement(query)
	rows, err := handle.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return Page{}, fmt.Errorf("list audit entries of host %q: %w", query.HostID, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	entries, err := readEntries(rows)
	if err != nil {
		return Page{}, fmt.Errorf("read audit entries of host %q: %w", query.HostID, err)
	}
	kept := min(len(entries), PageSize)
	return Page{Entries: entries[:kept], More: len(entries) > kept}, nil
}

// listStatement asks for one entry more than a page, which tells whether there
// are older ones. The arguments are what database/sql takes untyped.
func listStatement(query Query) (statement string, arguments []any) {
	var conditions []string
	if query.HostID != "" {
		conditions, arguments = append(conditions, ofHost), append(arguments, query.HostID)
	}
	if query.Before != 0 {
		conditions, arguments = append(conditions, olderThan), append(arguments, query.Before)
	}
	statement = selectEntries
	if len(conditions) > 0 {
		statement += " WHERE " + strings.Join(conditions, " AND ")
	}
	return statement + newestFirst, append(arguments, PageSize+1)
}

func readEntries(rows *sql.Rows) ([]Entry, error) {
	entries := []Entry{}
	for rows.Next() {
		next, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, next)
	}
	return entries, rows.Err()
}

func scanEntry(rows *sql.Rows) (Entry, error) {
	var next Entry
	var recordedAt int64
	var command []byte
	var exitCode sql.Null[int]
	err := rows.Scan(&next.ID, &recordedAt, &next.ClientID, &next.SessionID, &next.HostID, &next.HostName,
		&command, &next.Cut, &next.InvalidInput, &next.IsTransfer, &next.Shared, &next.IsInput, &next.IsQuery,
		&next.DatabaseName, &next.Decision, &next.Outcome, &exitCode)
	next.At, next.Command = time.UnixMilli(recordedAt).UTC(), string(command)
	if exitCode.Valid {
		next.ExitCode = &exitCode.V
	}
	return next, err
}

// Hosts returns every host that has entries, deleted ones too, ordered by name.
//
//	recorded, err := journal.Hosts(ctx)
func (r *Repository) Hosts(ctx context.Context) (recorded []RecordedHost, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectHosts)
	if err != nil {
		return nil, fmt.Errorf("list the hosts of the audit log: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	recorded = []RecordedHost{}
	for rows.Next() {
		var next RecordedHost
		var latest EntryID
		if err := rows.Scan(&next.ID, &next.Name, &latest); err != nil {
			return nil, fmt.Errorf("read a host of the audit log: %w", err)
		}
		recorded = append(recorded, next)
	}
	return recorded, rows.Err()
}
