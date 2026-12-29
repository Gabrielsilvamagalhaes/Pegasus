package approval_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func TestEditSummaryIsOneFieldALineWithTheHostLast(t *testing.T) {
	summary := approval.EditSummary{Path: "/srv/a", Size: 12, HostName: "web-1"}
	if got, want := summary.Text(), "/srv/a\n12\nexisting\n\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
	summary.Creates, summary.AskedPath = true, "/link"
	if got, want := summary.Text(), "/srv/a\n12\nnew\n/link\nweb-1"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
}
