// Package agentchange keeps what agents changed in the files of servers for a few days,
// so that the user can compare the versions and go back to the earlier one. It knows the
// changes that go through Pegasus alone: what a command did is not among them.
//
// The contents are encrypted before they are written, with a key that only the keyring of
// the system holds. They are in no log and no error. No agent reaches this package.
package agentchange

import (
	"embed"
	"io/fs"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns, for sqlitedb.New.
//
//	database := sqlitedb.New(path, agentchange.Migrations())
func Migrations() fs.FS { return migrationFiles }

// Limits of what is kept.
const (
	// KeptFor is how long a change is listed and can be undone.
	KeptFor = 7 * 24 * time.Hour
	// MaxContentBytes is the largest version of a file whose content is kept.
	MaxContentBytes = files.MaxTextBytes
	// maxKeptBytes bounds all contents together. The oldest changes make room.
	maxKeptBytes = 256 << 20
)

// ID identifies a change. A later change has a higher one.
//
//	outcome, err := history.Undo(ctx, id, sessionID, "")
type ID int64

// Tool is the tool of the agent that made a change.
//
//	agentchange.Attempt{Tool: agentchange.Edited}
type Tool string

// The tools that change files.
const (
	Uploaded Tool = "upload"
	Edited   Tool = "edit"
)

// Approval is who let a change through.
//
//	if change.Approval == agentchange.ByAutoMode { tellThatNobodyWasAsked() }
type Approval string

// Who approves a change.
const (
	ByUser     Approval = "user"
	ByAutoMode Approval = "auto_mode"
)

// Missing is why the earlier content of a file is not kept.
//
//	if change.Missing == agentchange.TooLarge { explainTheLimit(change.Before.Size) }
type Missing string

// The reasons, the first of which is that nothing is missing.
const (
	NothingMissing Missing = ""
	// TooLarge means that the version has more than MaxContentBytes.
	TooLarge Missing = "too_large"
	// Unreadable means that the login may replace the file and not read it.
	Unreadable Missing = "unreadable"
	// NoKeyring means that there was no key to encrypt the content with.
	NoKeyring Missing = "no_keyring"
)

// Login is the account on a server that a file was changed with.
//
//	agentchange.Login{HostID: "h1", Address: "10.0.0.1", Port: 22, User: "deploy"}
type Login struct {
	HostID  host.ID
	Address string
	Port    int
	User    string
}

// Version is a file before or after a change.
//
//	agentchange.Version{Exists: true, Size: 3, Mark: files.VersionOf(content), Mode: 0o644, Content: content}
type Version struct {
	Exists bool
	Size   int64
	// Mark tells this version from others, see files.Version.
	Mark files.Version
	Mode fs.FileMode
	// Content is nil when it is not known.
	Content []byte
}

// VersionOf returns the version of a file with a content that is known.
//
//	after := agentchange.VersionOf(content, 0o644)
func VersionOf(content []byte, mode fs.FileMode) Version {
	if content == nil {
		content = []byte{}
	}
	return Version{Exists: true, Size: int64(len(content)), Mark: files.VersionOf(content), Mode: mode, Content: content}
}

// NoFile is the version before a file is created.
//
//	agentchange.Attempt{Before: agentchange.NoFile()}
func NoFile() Version { return Version{Mark: files.NoFile} }

func (v Version) file() linediff.File {
	return linediff.File{Exists: v.Exists, Size: v.Size, Content: v.Content}
}

// Compare tells how one version became the other.
//
//	comparison := agentchange.Compare(attempt.Before, attempt.After)
func Compare(before, after Version) linediff.Comparison {
	return linediff.CompareFiles(before.file(), after.file())
}

// Attempt is a change that is about to be made.
//
//	id, err := history.Begin(ctx, agentchange.Attempt{Tool: agentchange.Uploaded, Path: "/srv/a", Before: before, After: after})
type Attempt struct {
	Tool     Tool
	Approval Approval
	Login    Login
	HostName string
	// Path is where the file really is.
	Path          string
	Before, After Version
	// Missing is why Before has no content.
	Missing Missing
	// Batch is the copy of a folder that this file came with, or the zero Batch.
	Batch Batch
}

// Change is what an agent did to a file, without the contents.
//
//	for _, change := range changes { show(change.Path, change.LinesAdded, change.LinesRemoved) }
type Change struct {
	ID ID
	At time.Time
	// UndoneAt is the zero time unless the earlier version is back.
	UndoneAt time.Time
	Attempt
	// HasLines is set when both versions are text, whose changed lines were counted.
	HasLines                 bool
	LinesAdded, LinesRemoved int
	// keepsBefore and keepsAfter tell which contents are there.
	keepsBefore, keepsAfter bool
}

// IsUndone tells whether the earlier version is back.
//
//	if change.IsUndone() { offerRedo() }
func (c Change) IsUndone() bool { return !c.UndoneAt.IsZero() }

// CanTurn tells whether the change can be undone, or made again once it is undone. A file
// that the agent created can always be removed.
//
//	if !change.CanTurn() { explain(change.Missing) }
func (c Change) CanTurn() bool {
	if c.IsUndone() {
		return c.keepsAfter
	}
	return c.keepsBefore || !c.Before.Exists
}
