package host

import (
	"context"
	"database/sql"
	"errors"
)

func readHosts(ctx context.Context, handle *sql.DB, tags map[ID][]Tag) (listed []Host, err error) {
	rows, err := handle.QueryContext(ctx, selectHosts)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []Host{}
	for rows.Next() {
		var next Host
		if err := rows.Scan(&next.ID, &next.Name, &next.Address, &next.Port, &next.User); err != nil {
			return nil, err
		}
		// An empty slice, not nil, so the frontend always receives a list.
		next.Tags = append([]Tag{}, tags[next.ID]...)
		listed = append(listed, next)
	}
	return listed, rows.Err()
}

func readTags(ctx context.Context, handle *sql.DB) (tags map[ID][]Tag, err error) {
	rows, err := handle.QueryContext(ctx, selectTags)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	tags = map[ID][]Tag{}
	for rows.Next() {
		var id ID
		var tag Tag
		if err := rows.Scan(&id, &tag); err != nil {
			return nil, err
		}
		tags[id] = append(tags[id], tag)
	}
	return tags, rows.Err()
}
