package approval

import (
	"strconv"
	"strings"
)

// EditKind is a text that an agent wants to put in a file of a host. It is asked about
// every time, as a transfer is (issue #91).
const EditKind Kind = "edit"

// EditSummary is what the user is shown of an edit, beside Request.Changes. No field may
// hold a line break, except HostName, which comes last.
//
//	approval.EditSummary{Path: "/srv/app.conf", Size: 120, HostName: "web-1"}
type EditSummary struct {
	Path string
	// Size is that of the file after the edit.
	Size int64
	// Creates is set when there is no file at Path yet.
	Creates bool
	// AskedPath is the path as the agent sent it, when the server says that it leads to
	// another one. It is empty when they are the same.
	AskedPath string
	HostName  string
}

// Text returns the summary one field a line, in the order the interface reads them in.
//
//	request.Text = summary.Text()
func (s EditSummary) Text() string {
	target := "existing"
	if s.Creates {
		target = createsIt
	}
	return strings.Join([]string{s.Path, strconv.FormatInt(s.Size, 10), target, s.AskedPath, s.HostName}, "\n")
}
