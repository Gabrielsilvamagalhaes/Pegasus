package approval_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func TestTransferSummaryIsOneFieldALineWithTheHostLast(t *testing.T) {
	summary := approval.TransferSummary{Direction: "upload", From: "/a", To: "/b", Size: 12, HostName: "web-1"}
	if got, want := summary.Text(), "upload\n/a\n/b\n12\nnew\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
	summary.Overwrites = true
	if got, want := summary.Text(), "upload\n/a\n/b\n12\noverwrite\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
}
