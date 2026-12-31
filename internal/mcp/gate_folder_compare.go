package mcp

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// maxComparedBytes bounds the changed files whose lines wait in memory for the user.
const maxComparedBytes = 32 << 20

// comparedFile is a file that an upload replaces, as the user is shown it.
type comparedFile struct {
	// before is empty when the earlier version was not read.
	before  files.Version
	changes *linediff.Comparison
	isKept  bool
	// isSame means that the copy would change nothing.
	isSame bool
}

// folderComparison reads the files of a server that an upload replaces.
type folderComparison struct {
	plan *transfer.FolderPlan

	mutex    sync.Mutex
	compared map[string]comparedFile
	// room is what is left of maxComparedBytes.
	room int64
}

// compare finds out what changes in the files that are replaced, and takes those out of the
// plan that are the same already.
func (f *folderAttempt) compare(ctx context.Context) error {
	comparison := &folderComparison{plan: f.plan, compared: f.compared, room: maxComparedBytes}
	if err := f.plan.EachFile(ctx, comparison.compareFile); err != nil {
		return err
	}
	f.plan.Files = slices.DeleteFunc(f.plan.Files, func(file transfer.FolderFile) bool {
		if !f.compared[file.Name].isSame {
			return false
		}
		f.unchanged = append(f.unchanged, approval.FolderItem{Name: file.Name, Size: file.Size})
		return true
	})
	return nil
}

func (c *folderComparison) compareFile(ctx context.Context, index int) error {
	file := c.plan.Files[index]
	if !file.Exists || file.Before.Size > agentchange.MaxContentBytes {
		return nil
	}
	opened, err := c.plan.OpenFile(ctx, file)
	if err != nil {
		return ofSomeSide(err)
	}
	defer func() { _ = opened.Close() }()
	before, err := opened.Before(ctx, agentchange.MaxContentBytes)
	if err != nil {
		return &transfer.PathError{Err: err}
	}
	after, err := opened.After(ctx, agentchange.MaxContentBytes)
	if err != nil {
		return &transfer.PathError{Local: true, Err: err}
	}
	c.note(file.Name, before, after)
	return nil
}

// ofSomeSide is for a file that changed between two looks: the agent is told one of the two
// folders.
func ofSomeSide(err error) error {
	var failed *transfer.PathError
	if errors.As(err, &failed) {
		return err
	}
	return &transfer.PathError{Err: err}
}

func (c *folderComparison) note(name string, before, after transfer.Snapshot) {
	if before.Content == nil {
		return
	}
	seen := comparedFile{before: files.VersionOf(before.Content), isKept: true}
	seen.isSame = after.Content != nil && bytes.Equal(before.Content, after.Content)
	if !seen.isSame && c.hasRoom(before.Size+int64(len(after.Content))) {
		changes := agentchange.Compare(versionOf(before), versionOf(after))
		seen.changes = &changes
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.compared[name] = seen
}

func (c *folderComparison) hasRoom(size int64) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.room < size {
		return false
	}
	c.room -= size
	return true
}
