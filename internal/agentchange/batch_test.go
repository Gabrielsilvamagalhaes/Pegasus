package agentchange

import (
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const folder = "/srv/public"

// agentCopies has an agent copy files into folder, as one batch.
func (d *desk) agentCopies(t *testing.T, batch BatchID, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path, before := folder+"/"+name, NoFile()
		if content, exists := d.server.content[path]; exists {
			before = VersionOf([]byte(content), 0o644)
		}
		_, err := d.Begin(t.Context(), Attempt{
			Tool: Uploaded, Approval: ByUser, HostName: "web-1", Path: path, Batch: Batch{ID: batch, Folder: folder},
			Login: Login{HostID: "h1"}, Before: before, After: VersionOf([]byte(text), 0o644),
		})
		must(t, err)
		d.server.content[path] = text
	}
}

func TestAFolderIsUndoneAndRedoneTogether(t *testing.T) {
	desk := newDesk(t)
	desk.server.content[folder+"/old"] = "before"
	desk.agentWrites(t, "not of the folder")
	desk.agentCopies(t, "b1", map[string]string{"old": "after", "new": "created", "deep/er": "too"})
	outcome, err := desk.UndoBatch(t.Context(), "b1", sessionID)
	must(t, err)
	if outcome.Turned != 3 || len(outcome.Changed)+len(outcome.Failed) != 0 {
		t.Errorf("UndoBatch() = %+v, want 3 files", outcome)
	}
	if len(desk.server.content) != 2 || desk.server.content[folder+"/old"] != "before" {
		t.Errorf("the server holds %v, want the earlier file and the one of no folder", desk.server.content)
	}
	outcome, err = desk.RedoBatch(t.Context(), "b1", sessionID)
	must(t, err)
	if outcome.Turned != 3 || desk.server.content[folder+"/old"] != "after" || desk.server.content[folder+"/deep/er"] != "too" {
		t.Errorf("RedoBatch() = %+v, the server holds %v", outcome, desk.server.content)
	}
}

func TestUndoOfAFolderLeavesWhatSomebodyChangedSince(t *testing.T) {
	desk := newDesk(t)
	desk.agentCopies(t, "b1", map[string]string{"a": "agent", "b": "agent", "c": "agent"})
	desk.server.content[folder+"/b"] = "somebody"
	outcome, err := desk.UndoBatch(t.Context(), "b1", sessionID)
	must(t, err)
	if outcome.Turned != 2 || !slices.Equal(outcome.Changed, []string{folder + "/b"}) {
		t.Errorf("UndoBatch() = %+v, want b left alone", outcome)
	}
	changes, err := desk.List(t.Context())
	must(t, err)
	for _, change := range changes {
		if change.IsUndone() == (change.Path == folder+"/b") || change.Batch != (Batch{ID: "b1", Folder: folder}) {
			t.Errorf("%s: undone = %t, batch = %+v", change.Path, change.IsUndone(), change.Batch)
		}
	}
}

func TestUndoOfAFolderEndsWithTheConnection(t *testing.T) {
	desk := newDesk(t)
	desk.agentCopies(t, "b1", map[string]string{"a": "agent"})
	desk.server.writeErr = session.ErrUnknownSession
	if _, err := desk.UndoBatch(t.Context(), "b1", sessionID); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("UndoBatch() error = %v, want ErrUnknownSession", err)
	}
	desk.server.writeErr = errors.New("disk full")
	if outcome, err := desk.UndoBatch(t.Context(), "b1", sessionID); err != nil || len(outcome.Failed) != 1 {
		t.Errorf("UndoBatch() = %+v, %v; want one file that failed", outcome, err)
	}
	for _, unknown := range []BatchID{"", "b2"} {
		if _, err := desk.UndoBatch(t.Context(), unknown, sessionID); !errors.Is(err, ErrUnknownChange) {
			t.Errorf("UndoBatch(%q) error = %v, want ErrUnknownChange", unknown, err)
		}
		if _, err := desk.BatchLogin(t.Context(), unknown); !errors.Is(err, ErrUnknownChange) {
			t.Errorf("BatchLogin(%q) error = %v, want ErrUnknownChange", unknown, err)
		}
	}
	if login, err := desk.BatchLogin(t.Context(), "b1"); err != nil || login.HostID != "h1" {
		t.Errorf("BatchLogin() = %+v, %v", login, err)
	}
}
