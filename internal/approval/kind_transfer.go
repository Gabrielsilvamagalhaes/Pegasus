package approval

import (
	"strconv"
	"strings"
)

// TransferKind is a file to copy between this computer and a host. It is asked
// about every time: no answer to it is kept (issue #24).
const TransferKind Kind = "transfer"

// createsIt is the word in a summary for a destination that does not exist yet.
const createsIt = "new"

// TransferSummary is what the user is shown of a transfer. No field may hold a
// line break, except HostName, which comes last.
//
//	approval.TransferSummary{Direction: "upload", From: "/tmp/a", To: "/srv/a", Size: 3, HostName: "web-1"}
type TransferSummary struct {
	Direction  string
	From       string
	To         string
	Size       int64
	Overwrites bool
	// AskedRemote is the remote path as the agent sent it, when the server says
	// that it leads to another one. It is empty when they are the same.
	AskedRemote string
	HostName    string
}

// Text returns the summary one field a line, in the order the interface reads
// them in.
//
//	request.Text = summary.Text()
func (s TransferSummary) Text() string {
	destination := createsIt
	if s.Overwrites {
		destination = "overwrite"
	}
	return strings.Join([]string{
		s.Direction, s.From, s.To, strconv.FormatInt(s.Size, 10), destination, s.AskedRemote, s.HostName,
	}, "\n")
}
