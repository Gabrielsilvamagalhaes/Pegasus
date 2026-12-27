package host

import (
	"context"
	"database/sql"
	"errors"
)

// readHosts reads hosts and tags in one statement, which sees one snapshot: a
// host saved meanwhile cannot show up without its tags.
func readHosts(ctx context.Context, handle *sql.DB) (listed []Host, err error) {
	rows, err := handle.QueryContext(ctx, selectHosts)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []Host{}
	for rows.Next() {
		if listed, err = scanRow(rows, listed); err != nil {
			return nil, err
		}
	}
	return listed, rows.Err()
}

// scanRow appends the host of the row, or only its tag when the row belongs to
// the last host.
func scanRow(rows *sql.Rows, listed []Host) ([]Host, error) {
	// An empty slice, not nil, so the frontend always receives a list.
	next := Host{Details: Details{Tags: []Tag{}}}
	var tag sql.Null[Tag]
	if err := rows.Scan(&next.ID, &next.Name, &next.Address, &next.Port, &next.User, &tag); err != nil {
		return nil, err
	}
	if len(listed) == 0 || listed[len(listed)-1].ID != next.ID {
		listed = append(listed, next)
	}
	if tag.Valid {
		last := &listed[len(listed)-1]
		last.Tags = append(last.Tags, tag.V)
	}
	return listed, nil
}
