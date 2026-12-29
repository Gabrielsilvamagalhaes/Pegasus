//go:build integration

package integration

import (
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

func (d *transferDesk) edit(path, before, after string) mcp.EditFileInput {
	return mcp.EditFileInput{SessionID: d.id, RemotePath: path, OldText: before, NewText: after}
}

// lastChange returns the newest change of the agent.
func (d *transferDesk) lastChange(t *testing.T) agentchange.Change {
	t.Helper()
	changes, err := d.history.List(t.Context())
	check(t, err)
	if len(changes) == 0 {
		t.Fatal("no change was kept")
	}
	return changes[0]
}

// expectRemote compares the mode and the text, whose last line end Exec cuts off.
func (d *transferDesk) expectRemote(t *testing.T, path, want string) {
	t.Helper()
	if got := d.remote(t, "stat -c %a "+path+" && cat "+path); got != want {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
}

func TestAnEditIsUndoneAndRedoneWithItsMode(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	target := remoteHome + "/run.sh"
	desk.remote(t, `printf 'one\ntwo\n' > `+target+` && chmod 750 `+target+` && chown `+PasswordUser+":"+PasswordUser+" "+target)
	_, result := desk.decide(t, mcp.EditFileName, desk.edit(target, "two", "2"), approval.Approved)
	if result.IsError {
		t.Fatalf("edit failed: %v", result.Content[0].(*mcpsdk.TextContent).Text)
	}
	desk.expectRemote(t, target, "750\none\n2")
	change := desk.lastChange(t)
	outcome, err := desk.history.Undo(t.Context(), change.ID, desk.id, "")
	check(t, err)
	if outcome.Changed != nil {
		t.Fatalf("undo found %+v, want the file as the agent left it", outcome.Changed)
	}
	desk.expectRemote(t, target, "750\none\ntwo")
	_, err = desk.history.Redo(t.Context(), change.ID, desk.id, "")
	check(t, err)
	desk.expectRemote(t, target, "750\none\n2")
}

func TestUndoRemovesAFileThatTheAgentUploaded(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	target := remoteHome + "/new.txt"
	desk.decide(t, mcp.UploadFileName, desk.upload(desk.write(t, "new.txt", "text\n"), target), approval.Approved)
	_, err := desk.history.Undo(t.Context(), desk.lastChange(t).ID, desk.id, "")
	check(t, err)
	if left := desk.remote(t, "ls -A "+remoteHome+" | grep -c new.txt || true"); left != "0" {
		t.Errorf("%q files are left, want none", left)
	}
}

func TestUndoAsksBeforeALaterChangeIsLost(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	target := remoteHome + "/shared.txt"
	desk.remote(t, `printf 'one\n' > `+target+` && chmod 644 `+target+` && chown `+PasswordUser+":"+PasswordUser+" "+target)
	desk.decide(t, mcp.EditFileName, desk.edit(target, "one", "two"), approval.Approved)
	desk.remote(t, "echo later >> "+target)
	id := desk.lastChange(t).ID
	outcome, err := desk.history.Undo(t.Context(), id, desk.id, "")
	check(t, err)
	if outcome.Changed == nil || !outcome.Changed.Exists {
		t.Fatalf("undo found %+v, want the later change", outcome.Changed)
	}
	desk.expectRemote(t, target, "644\ntwo\nlater")
	_, err = desk.history.Undo(t.Context(), id, desk.id, outcome.Changed.Version)
	check(t, err)
	desk.expectRemote(t, target, "644\none")
}

func TestADeniedEditChangesAndKeepsNothing(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	target := remoteHome + "/kept.txt"
	desk.remote(t, `printf 'one\n' > `+target+` && chmod 644 `+target+` && chown `+PasswordUser+":"+PasswordUser+" "+target)
	desk.decide(t, mcp.EditFileName, desk.edit(target, "one", "two"), approval.Denied)
	desk.expectRemote(t, target, "644\none")
	changes, err := desk.history.List(t.Context())
	check(t, err)
	if len(changes) != 0 {
		t.Errorf("kept %d changes, want none", len(changes))
	}
}
