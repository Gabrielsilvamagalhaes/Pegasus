package approval

import (
	"strconv"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
)

// FolderKind is a folder to copy between this computer and a host. It is asked about every
// time, once for everything in it (issue #36).
const FolderKind Kind = "folder"

// FolderSummary is what the user is shown first of a folder. No field may hold a line
// break, except HostName, which comes last.
//
//	approval.FolderSummary{Direction: "upload", From: "/home/u/dist", To: "/srv/public", Files: 35, Bytes: 4_600_000, HostName: "web-1"}
type FolderSummary struct {
	Direction string
	From      string
	To        string
	// Files and Bytes are what is copied, Overwritten how many of them replace another.
	Files       int
	Bytes       int64
	Overwritten int
	// Creates is set when the folder itself does not exist at the destination.
	Creates bool
	// AskedRemote is the remote path as the agent sent it, when the server says that it
	// leads to another one. It is empty when they are the same.
	AskedRemote string
	HostName    string
}

// Text returns the summary one field a line, in the order the interface reads them in.
//
//	request.Text = summary.Text()
func (s FolderSummary) Text() string {
	destination := "merge"
	if s.Creates {
		destination = createsIt
	}
	return strings.Join([]string{
		s.Direction, s.From, s.To, strconv.Itoa(s.Files), strconv.FormatInt(s.Bytes, 10),
		strconv.Itoa(s.Overwritten), destination, s.AskedRemote, s.HostName,
	}, "\n")
}

// FolderContents is what a folder does to the destination, file by file. Names are paths
// in the folder, with slashes.
//
//	request.Folder = &approval.FolderContents{Created: created, Overwritten: overwritten}
type FolderContents struct {
	Overwritten []FolderOverwrite
	Created     []FolderItem
	// NewFolders do not exist at the destination yet.
	NewFolders []string
	// Unchanged are the same on both sides, and not copied.
	Unchanged []FolderItem
	LeftOut   []FolderLeftOut
}

// FolderItem is one file with its size in bytes.
//
//	approval.FolderItem{Name: "pages/cart.html", Size: 2048}
type FolderItem struct {
	Name string
	Size int64
}

// FolderOverwrite is a file that is replaced.
//
//	approval.FolderOverwrite{FolderItem: item, BeforeSize: 4100, Changes: &compared, IsKept: true}
type FolderOverwrite struct {
	FolderItem
	BeforeSize int64
	// Changes tells what changes in the file, or is nil when nobody compared it.
	Changes *linediff.Comparison
	// IsKept tells whether the earlier version is kept, so that the user can undo it.
	IsKept bool
}

// FolderLeftOut is a file or a folder that is not copied, and why. The interface has a text
// for every reason of package transfer.
//
//	approval.FolderLeftOut{Name: ".env", Reason: "off_limits"}
type FolderLeftOut struct{ Name, Reason string }
