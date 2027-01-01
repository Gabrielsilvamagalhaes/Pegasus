//go:build integration

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// site writes a folder on this computer, by path and content.
func (d *transferDesk) site(t *testing.T, files map[string]string) string {
	t.Helper()
	folder := filepath.Join(d.local, "dist")
	for name, content := range files {
		check(t, os.MkdirAll(filepath.Dir(filepath.Join(folder, name)), 0o755))
		check(t, os.WriteFile(filepath.Join(folder, name), []byte(content), 0o644))
	}
	return folder
}

// asUser has the login of the agent own what command makes.
func (d *transferDesk) asUser(t *testing.T, command string) {
	t.Helper()
	d.remote(t, "cd "+remoteHome+" && "+command+" && chown -R "+PasswordUser+":"+PasswordUser+" "+remoteHome)
}

// Issue #36.
func TestAFolderIsUploadedMergedAndUndoneOnARealServer(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	desk.asUser(t, "mkdir -p releases/7 && ln -s releases/7 current && cd current && printf 'old\\n' > index.html && "+
		"printf same > robots.txt && printf stays > theirs.txt && chmod 640 index.html")
	folder := desk.site(t, map[string]string{
		"index.html": "new\n", "robots.txt": "same", "assets/fonts/a.woff": "font", "with space/ü.txt": "ü", ".env": "secret",
	})
	text, result := desk.decide(t, mcp.UploadFileName, desk.upload(folder, remoteHome+"/current"), approval.Approved)
	if want := "upload\n" + folder + "\n" + remoteHome + "/releases/7\n3\n10\n1\nmerge\n" + remoteHome + "/current\nweb-1"; text != want {
		t.Errorf("asked %q, want %q", text, want)
	}
	expectBytes(t, result, mcp.StatusCompleted, 10)
	const list = "cd " + remoteHome + "/current/ && find . -type f | sort | tr '\\n' ' '; cat index.html; stat -c %a index.html"
	if got, want := desk.remote(t, list), "./assets/fonts/a.woff ./index.html ./robots.txt ./theirs.txt ./with space/ü.txt new\n640"; got != want {
		t.Errorf("server holds %q, want %q", got, want)
	}
	changes, err := desk.history.List(t.Context())
	check(t, err)
	if len(changes) != 3 {
		t.Fatalf("the history has %d changes, want 3", len(changes))
	}
	desk.expectTurned(t, changes[0].Batch.ID, 3)
	if got, want := desk.remote(t, list), "./index.html ./robots.txt ./theirs.txt old\n640"; got != want {
		t.Errorf("after the undo the server holds %q, want %q", got, want)
	}
}

func (d *transferDesk) expectTurned(t *testing.T, batch agentchange.BatchID, files int) {
	t.Helper()
	outcome, err := d.history.UndoBatch(t.Context(), batch, d.id)
	check(t, err)
	if outcome.Turned != files || len(outcome.Changed)+len(outcome.Failed) != 0 {
		t.Errorf("UndoBatch() = %+v, want %d files", outcome, files)
	}
}

func TestAFolderIsDownloadedFromARealServer(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	desk.asUser(t, "mkdir -p logs/old && printf a > logs/a.log && printf b > logs/old/b.log && printf run > logs/.bashrc && "+
		"ln -s /etc/passwd logs/link && printf x > logs/root.log")
	desk.remote(t, "cd "+remoteHome+"/logs && chown root root.log && chmod 600 root.log")
	target := filepath.Join(desk.local, "logs")
	_, result := desk.decide(t, mcp.DownloadFileName, desk.download(remoteHome+"/logs", target), approval.Approved)
	expectBytes(t, result, mcp.StatusCompleted, 2)
	content, err := os.ReadFile(filepath.Join(target, "old", "b.log"))
	check(t, err)
	entries, err := os.ReadDir(target)
	check(t, err)
	if string(content) != "b" || len(entries) != 2 {
		t.Errorf("downloaded %v with b.log %q, want a.log and old", entries, content)
	}
}

func TestAFolderStopsWhenTheConnectionEnds(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	files := map[string]string{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		files[name] = strings.Repeat(name, 8<<20)
	}
	var hasBegun sync.Once
	desk.copies.OnChanged(func() {
		// The first change is the start, when the server may not have been asked for anything.
		if listed := desk.copies.List(); len(listed) != 1 || listed[0].DoneBytes == 0 {
			return
		}
		hasBegun.Do(func() { go func() { _ = desk.registry.Sessions().Close(desk.id) }() })
	})
	_, result := desk.decide(t, mcp.UploadFileName, desk.upload(desk.site(t, files), "/tmp/public"), approval.Approved)
	copied := desk.copies.List()
	if !result.IsError || len(copied) != 1 || copied[0].State != transfer.FolderCutOff || copied[0].DoneFiles == 6 {
		t.Errorf("result = %+v, copies = %+v, want it cut off", result.Content, copied)
	}
}
