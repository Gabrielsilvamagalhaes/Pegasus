package audit

import (
	"context"
	"fmt"
)

const describeEntry = `UPDATE audit_entries SET command = ?, cut = ? WHERE seq = ?`

// Describe replaces what an entry says was asked for, for what is only known
// once it was looked at, such as where a path leads (issue #24). Call it before
// anything happens. Its errors never quote the text.
//
//	err := journal.Describe(ctx, id, "upload_file\nsize: 12 bytes")
func (r *Repository) Describe(ctx context.Context, id EntryID, text string) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	command, cut := bounded(text, MaxCommandBytes)
	if _, err := handle.ExecContext(ctx, describeEntry, []byte(command), cut, id); err != nil {
		return fmt.Errorf("describe audit entry %d: %w", id, err)
	}
	return nil
}
