package update

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	selectSeen = `SELECT version FROM seen_version WHERE id = 1`
	upsertSeen = `INSERT INTO seen_version (id, version) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET version = excluded.version`
)

// Replaced tells whether the running version took the place of an older one since
// Pegasus last ran.
//
//	if replaced.IsUpdate { offerWhatIsNew(replaced.Previous) }
type Replaced struct {
	IsUpdate bool
	// Previous is the older version, or "" when it did not save which one it was.
	Previous string
}

// SeenVersion remembers which version ran last, whatever installed it.
//
//	replaced, err := update.NewSeenVersion(database).Replace(ctx, build)
type SeenVersion struct{ database Database }

// NewSeenVersion returns the memory in database.
//
//	seen := update.NewSeenVersion(database)
func NewSeenVersion(database Database) *SeenVersion { return &SeenVersion{database: database} }

// Replace saves build as the version that ran last and tells what it replaced. It tells
// of an update once. A development build neither reads nor saves anything.
//
//	replaced, err := seen.Replace(ctx, build)
func (s *SeenVersion) Replace(ctx context.Context, build Build) (Replaced, error) {
	if !build.IsUpdatable() {
		return Replaced{}, nil
	}
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return Replaced{}, fmt.Errorf("read the version that ran last: %w", err)
	}
	var seen string
	err = handle.QueryRowContext(ctx, selectSeen).Scan(&seen)
	isFirst := errors.Is(err, sql.ErrNoRows)
	if err != nil && !isFirst {
		return Replaced{}, fmt.Errorf("read the version that ran last: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertSeen, build.Version()); err != nil {
		return Replaced{}, fmt.Errorf("save the version that runs: %w", err)
	}
	if isFirst || !isOlder(seen, build.version) {
		return Replaced{}, nil
	}
	return Replaced{IsUpdate: true, Previous: seen}, nil
}

// isOlder takes a version that was not saved for an older one.
func isOlder(seen string, running Version) bool {
	version, err := ParseVersion(seen)
	return err != nil || version.Compare(running) < 0
}
