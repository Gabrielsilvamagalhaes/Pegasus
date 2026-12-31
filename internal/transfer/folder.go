package transfer

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Limits of a folder that is copied in one go (issue #36). Everything in it is looked at
// before the question, and one approval covers it.
const (
	MaxFolderBytes = 500 << 20
	MaxFolderFiles = 2000
	// maxFolderEntries is where a folder that is too large stops being counted.
	maxFolderEntries = 20_000
	// maxBesideEntries is how much may be in one folder of the destination.
	maxBesideEntries = 200_000
)

// Reasons a folder is refused that callers branch on with errors.Is.
var (
	// ErrNotDirectory means that a file is where the folder is to be written.
	ErrNotDirectory = errors.New("path is not a directory")
	// ErrHardLinks means that a file has more than one name. A second one could be the
	// name of a key, which the path would not show.
	ErrHardLinks = errors.New("file has more than one name")
	// ErrTooManyEntries means that a listing was longer than the limit that was asked for.
	ErrTooManyEntries = errors.New("the folder has too many entries")
)

// FolderFiles is one side of a transfer that can also be a folder. LocalDisk and SFTP
// implement it.
//
//	var files transfer.FolderFiles = transfer.NewLocalDisk(rules)
type FolderFiles interface {
	Files
	// Allows tells whether a path may be used at all, without looking at it.
	Allows(path string) error
	// Folder returns where the folder at path really is. exists is false when nothing is
	// there, in a folder that is.
	Folder(ctx context.Context, path string) (real string, exists bool, err error)
	// List returns what is in a folder that Folder returned, or one below it.
	List(ctx context.Context, real string, limit int) ([]FolderEntry, error)
	// Stamp looks at a file that would be the source of a copy.
	Stamp(ctx context.Context, path string) (Stamp, error)
	// CreateFolder makes a folder in one that exists. One that is there already is fine.
	CreateFolder(ctx context.Context, real string) error
}

// EntryKind is what a FolderEntry is.
//
//	if entry.Kind == transfer.FolderInside { descend(entry.Name) }
type EntryKind int

// The kinds of entries. A link is never followed.
const (
	SpecialInside EntryKind = iota
	FileInside
	FolderInside
	LinkInside
)

// FolderEntry is one name in a folder. A server chose the name, so check it before use.
//
//	transfer.FolderEntry{Name: "index.html", Kind: transfer.FileInside, Stamp: transfer.Stamp{Size: 12}}
type FolderEntry struct {
	Name string
	Kind EntryKind
	Stamp
}

// Stamp tells one version of a file from another.
//
//	stamp, err := files.Stamp(ctx, "/srv/app/index.html")
type Stamp struct {
	Size       int64
	ModifiedAt time.Time
	// Digest is the SHA-256 of the content, or empty where that was not read.
	Digest string
}

// IsSame compares the contents when both were read, and what is known otherwise.
//
//	if !now.IsSame(file.Stamp) { return transfer.ErrChanged }
func (s Stamp) IsSame(other Stamp) bool {
	if s.Digest != "" && other.Digest != "" {
		return s.Digest == other.Digest
	}
	return s.Size == other.Size && s.ModifiedAt.Equal(other.ModifiedAt)
}

// LeftOutReason is why something in a folder is not copied. The interface has a text for
// each.
//
//	transfer.LeftOut{Name: ".env", Reason: transfer.OffLimits}
type LeftOutReason string

// The reasons to leave something out.
const (
	// OffLimits is for what PathRules keep from agents on this computer.
	OffLimits  LeftOutReason = "off_limits"
	IsLink     LeftOutReason = "link"
	IsSpecial  LeftOutReason = "special"
	HasLinks   LeftOutReason = "hard_links"
	Unreadable LeftOutReason = "unreadable"
	// OddName is for names that cannot be a path on the other side, or be shown.
	OddName LeftOutReason = "name"
)

// LeftOut is a file or a folder that is not copied. Nothing is said of what is in such a
// folder, because nobody looked.
//
//	for _, left := range plan.LeftOut { tell(left.Name, left.Reason) }
type LeftOut struct {
	// Name is the path in the folder, with slashes.
	Name   string
	Reason LeftOutReason
}

// FolderFile is a file to copy.
//
//	transfer.FolderFile{Name: "assets/app.css", Stamp: transfer.Stamp{Size: 12}}
type FolderFile struct {
	// Name is the path in the folder, with slashes.
	Name string
	Stamp
	// Exists tells whether a file is replaced, which is Before.
	Exists bool
	Before Stamp
}

// FolderSize is how much would be copied.
//
//	size := plan.Size()
type FolderSize struct {
	Files   int
	Folders int
	Bytes   int64
	// IsCut is set when the count stopped, because there is more.
	IsCut bool
	// TooLarge is the first file over MaxFileBytes, or empty.
	TooLarge string
}

func (s FolderSize) isTooLarge() bool {
	return s.IsCut || s.TooLarge != "" || s.Files > MaxFolderFiles || s.Folders > MaxFolderFiles || s.Bytes > MaxFolderBytes
}

// FolderTooLargeError refuses a folder over the limits.
//
//	var refused *transfer.FolderTooLargeError
//	if errors.As(err, &refused) { tell(refused.Size.Files) }
type FolderTooLargeError struct{ Size FolderSize }

// Error implements error.
func (e *FolderTooLargeError) Error() string {
	return fmt.Sprintf("folder is too large: %d bytes in %d files and %d folders: expected at most %d bytes and %d of each",
		e.Size.Bytes, e.Size.Files, e.Size.Folders, MaxFolderBytes, MaxFolderFiles)
}

// Unwrap has callers treat it as ErrTooLarge.
func (e *FolderTooLargeError) Unwrap() error { return ErrTooLarge }

// FolderClashError refuses a folder that has a file where the destination has a folder, or
// the other way round. Nothing is ever removed to make room.
//
//	var clash *transfer.FolderClashError
//	if errors.As(err, &clash) { tell(clash.Name) }
type FolderClashError struct{ Name string }

// Error implements error.
func (e *FolderClashError) Error() string {
	return fmt.Sprintf("%q is of another kind at the destination: expected a file for a file and a folder for a folder", e.Name)
}

// Unwrap has callers treat it as ErrUnusable.
func (e *FolderClashError) Unwrap() error { return ErrUnusable }
