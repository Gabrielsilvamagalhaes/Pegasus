package approval_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func TestAFolderIsSummarizedOneFieldALine(t *testing.T) {
	summary := approval.FolderSummary{
		Direction: "upload", From: "/home/u/dist", To: "/srv/release-7", Files: 35, Bytes: 4600, Overwritten: 6,
		AskedRemote: "/srv/current", HostName: "web-1",
	}
	if got, want := summary.Text(), "upload\n/home/u/dist\n/srv/release-7\n35\n4600\n6\nmerge\n/srv/current\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
	summary.Creates, summary.AskedRemote = true, ""
	if got, want := summary.Text(), "upload\n/home/u/dist\n/srv/release-7\n35\n4600\n6\nnew\n\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
}
