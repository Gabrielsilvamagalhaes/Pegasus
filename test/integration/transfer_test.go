//go:build integration

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

const remoteHome = "/home/" + PasswordUser

// transferDesk is an agent that transfers files, on a host that lets it run
// every command alone.
type transferDesk struct {
	*panicDesk
	queue   *approval.Queue
	journal *audit.Repository
	asked   chan approval.Pending
	hostID  host.ID
	// arrived has the client of agent.
	arrived arrivals
	// history keeps what the agent changes, for the user to undo.
	history *agentchange.History
	// copies are the folders on their way.
	copies *transfer.FolderCopies
	// local stands for the files of the user.
	local string
}

func newTransferDesk(t *testing.T, server *Server) *transferDesk {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "audit.db"), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	local, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	desk := &transferDesk{
		panicDesk: newPanicDesk(t, server), queue: approval.NewQueue(), journal: audit.NewRepository(database),
		asked: make(chan approval.Pending, 9), copies: transfer.NewFolderCopies(), arrived: make(arrivals, 1), local: local,
	}
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.queue.FollowControl(desk.agents)
	database = sqlitedb.New(filepath.Join(t.TempDir(), "changes.db"), agentchange.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	browser := files.NewBrowser(sftpchannel.NewSessions(desk.registry))
	t.Cleanup(browser.Close)
	desk.history = agentchange.NewHistory(database, vaulttest.NewFakeSecretStore(), browser)
	disk := transfer.NewLocalDisk(transfer.NewPathRules(""))
	desk.agent = connectAgent(t, desk.agents, mcp.Setup{
		Tools: []mcp.Tool{mcp.NewOpenSessionTool(desk.agents), mcp.NewUploadFileTool(), mcp.NewDownloadFileTool(), mcp.NewEditFileTool()},
		Gates: []mcp.Gate{
			mcp.NewAuditGate(desk.journal, desk.registry, desk.agents), mcp.NewControlGate(desk.agents),
			mcp.NewPolicyGate(desk.agents, desk.registry, desk.hosts),
			mcp.NewTransferGate(desk.agents, transfer.NewSessionRemotes(desk.registry), disk, desk.queue,
				mcp.TransferHistory{Changes: desk.history, Logins: desk.registry}, desk.copies),
			mcp.NewApprovalGate(desk.agents, desk.queue),
		},
		Observers: []mcp.ClientObserver{desk.arrived},
	})
	desk.hostID = desk.save(t, PasswordUser)
	check(t, desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Automatic}))
	desk.open(t, desk.hostID)
	return desk
}

// decide calls a tool, answers the question it has to raise and returns what
// was asked and answered.
func (d *transferDesk) decide(
	t *testing.T, tool mcp.ToolName, input any, verdict approval.Verdict,
) (string, *mcpsdk.CallToolResult) {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, err := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
		if err != nil {
			t.Error(err)
		}
		results <- result
	}()
	pending := receiveWithin(t, d.asked)
	check(t, d.queue.Answer(pending.ID, approval.Decision{Verdict: verdict}))
	return pending.Text, receiveWithin(t, results)
}

// startUpload leaves a call of upload_file in progress.
func (d *transferDesk) startUpload(t *testing.T, local, remote string) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(mcp.UploadFileName), Arguments: d.upload(local, remote),
		})
		results <- result
	}()
	return results
}

func (d *transferDesk) upload(local, remote string) mcp.UploadFileInput {
	return mcp.UploadFileInput{SessionID: d.id, LocalPath: local, RemotePath: remote}
}

func (d *transferDesk) download(remote, local string) mcp.DownloadFileInput {
	return mcp.DownloadFileInput{SessionID: d.id, RemotePath: remote, LocalPath: local}
}

func (d *transferDesk) write(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(d.local, name)
	check(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func expectBytes(t *testing.T, result *mcpsdk.CallToolResult, status mcp.CommandStatus, bytes int) {
	t.Helper()
	fields, _ := result.StructuredContent.(map[string]any)
	if result.IsError || fields["status"] != string(status) || fmt.Sprint(fields["bytes"]) != strconv.Itoa(bytes) {
		t.Errorf("result = %v %v, want %s of %v bytes", result.IsError, result.StructuredContent, status, bytes)
	}
}

func (d *transferDesk) remote(t *testing.T, command string) string {
	t.Helper()
	return d.server.Exec(t.Context(), t, "sh", "-c", command)
}

func TestTransferUploadsAndOverwritesOnlyWhenAsked(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	source, target := desk.write(t, "a.txt", "first"), remoteHome+"/a.txt"
	text, result := desk.decide(t, mcp.UploadFileName, desk.upload(source, target), approval.Approved)
	if want := "upload\n" + source + "\n" + target + "\n5\nnew\n\nweb-1"; text != want {
		t.Errorf("asked %q, want %q", text, want)
	}
	expectBytes(t, result, mcp.StatusCompleted, 5)
	desk.write(t, "a.txt", "second")
	text, result = desk.decide(t, mcp.UploadFileName, desk.upload(source, target), approval.Approved)
	if !strings.Contains(text, "\noverwrite\n") {
		t.Errorf("asked %q, want it to say that the file is overwritten", text)
	}
	expectBytes(t, result, mcp.StatusCompleted, 6)
	if got := desk.remote(t, "cat "+target+"; echo; ls -A "+remoteHome+" | grep -c pegasus || true"); got != "second\n0" {
		t.Errorf("server holds %q, want the second content and no part", got)
	}
}

func TestTransferDownloadsAFileThatCannotRun(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	desk.remote(t, "printf remote > "+remoteHome+"/tool; chmod 755 "+remoteHome+"/tool")
	target := filepath.Join(desk.local, "tool")
	text, result := desk.decide(t, mcp.DownloadFileName, desk.download(remoteHome+"/tool", target), approval.Approved)
	if want := "download\n" + remoteHome + "/tool\n" + target + "\n6\nnew\n\nweb-1"; text != want {
		t.Errorf("asked %q, want %q", text, want)
	}
	expectBytes(t, result, mcp.StatusCompleted, 6)
	info, err := os.Stat(target)
	check(t, err)
	content, err := os.ReadFile(target)
	check(t, err)
	if string(content) != "remote" || info.Mode() != 0o600 {
		t.Errorf("downloaded %q with mode %v, want remote and 0600", content, info.Mode())
	}
}

func TestTransferDeniedCopiesNothing(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	source := desk.write(t, "a.txt", "private")
	_, result := desk.decide(t, mcp.UploadFileName, desk.upload(source, remoteHome+"/a.txt"), approval.Denied)
	expectBytes(t, result, mcp.StatusDenied, 0)
	if got := desk.remote(t, "ls -A "+remoteHome+" | grep -c -e a.txt -e pegasus || true"); got != "0" {
		t.Errorf("files on the server = %q, want none", got)
	}
	page, err := desk.journal.List(t.Context(), audit.Query{})
	check(t, err)
	if len(page.Entries) != 1 || page.Entries[0].Decision != "denied" || page.Entries[0].Outcome != audit.OutcomeNotRun ||
		!strings.Contains(page.Entries[0].Command, "size: 7 bytes") || strings.Contains(page.Entries[0].Command, "private") {
		t.Errorf("entries = %+v, want one denied without the content", page.Entries)
	}
}

func TestTransferRefusesBeforeAsking(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	large := desk.write(t, "large", "")
	check(t, os.Truncate(large, transfer.MaxFileBytes+1))
	desk.remote(t, "cd "+remoteHome+" && truncate -s "+strconv.Itoa(transfer.MaxFileBytes+1)+
		" large && mkfifo pipe && ln -s /tmp to-directory && ln -s /dev/zero to-device")
	source := desk.write(t, "a.txt", "a")
	cases := []struct {
		input any
		tool  mcp.ToolName
		want  string
	}{
		{desk.upload(large, remoteHome+"/x"), mcp.UploadFileName, "too large"},
		{desk.download(remoteHome+"/large", desk.local+"/x"), mcp.DownloadFileName, "too large"},
		{desk.download(remoteHome, desk.local+"/a.txt"), mcp.DownloadFileName, "the other path is a folder"},
		{desk.download(remoteHome, desk.local+"/x"), mcp.DownloadFileName, "the folder is too large"},
		{desk.download(remoteHome+"/pipe", desk.local+"/x"), mcp.DownloadFileName, "cannot be used"},
		{desk.download(remoteHome+"/to-device", desk.local+"/x"), mcp.DownloadFileName, "cannot be used"},
		{desk.download("/proc/version", desk.local+"/x"), mcp.DownloadFileName, "cannot be used"},
		{desk.upload(source, remoteHome), mcp.UploadFileName, "the other path is a file"},
		{desk.upload(desk.local, remoteHome+"/x"), mcp.UploadFileName, "the folder is too large"},
		{desk.download(remoteHome+"/.bashrc", desk.local+"/.bashrc"), mcp.DownloadFileName, "off limits"},
	}
	for _, tc := range cases {
		if failure := desk.call(t, tc.tool, tc.input, &struct{}{}); !strings.Contains(failure, tc.want) {
			t.Errorf("%s(%+v) = %q, want %q", tc.tool, tc.input, failure, tc.want)
		}
	}
	if len(desk.asked) != 0 {
		t.Errorf("the user was asked about %q", receiveWithin(t, desk.asked).Text)
	}
}

func TestTransferShowsWhereRemoteLinksLead(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	desk.remote(t, "cd "+remoteHome+" && mkdir -p .hidden && ln -s .hidden notes && printf hashes > shadow && "+
		"ln -s shadow report.txt && chown -R "+PasswordUser+" .hidden")
	source, target := desk.write(t, "a.txt", "mine"), filepath.Join(desk.local, "report.txt")
	text, result := desk.decide(t, mcp.UploadFileName, desk.upload(source, remoteHome+"/notes/config"), approval.Approved)
	if want := "upload\n" + source + "\n" + remoteHome + "/.hidden/config\n4\nnew\n" + remoteHome + "/notes/config\nweb-1"; text != want {
		t.Errorf("asked %q, want %q", text, want)
	}
	expectBytes(t, result, mcp.StatusCompleted, 4)
	text, result = desk.decide(t, mcp.DownloadFileName, desk.download(remoteHome+"/report.txt", target), approval.Approved)
	if want := "download\n" + remoteHome + "/shadow\n" + target + "\n6\nnew\n" + remoteHome + "/report.txt\nweb-1"; text != want {
		t.Errorf("asked %q, want %q", text, want)
	}
	expectBytes(t, result, mcp.StatusCompleted, 6)
}

func TestTransferIsNotDivertedWhileAsked(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	desk.remote(t, "cd "+remoteHome+" && mkdir notes .hidden && chown "+PasswordUser+" notes .hidden")
	source := desk.write(t, "a.txt", "mine")
	results := desk.startUpload(t, source, remoteHome+"/notes/config")
	pending := receiveWithin(t, desk.asked)
	desk.remote(t, "cd "+remoteHome+" && mv notes moved && ln -s .hidden notes")
	check(t, desk.queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}))
	if result := receiveWithin(t, results); !result.IsError {
		t.Errorf("upload_file = %v, want it refused", result.StructuredContent)
	}
	if got := desk.remote(t, "cd "+remoteHome+" && ls -A .hidden moved | grep -c -e config -e pegasus || true"); got != "0" {
		t.Errorf("files on the server = %q, want none", got)
	}
}

// The connection is the one the user opened (issue #22).
func TestTransferInASharedTabFollowsWhoControlsIt(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	tab := &sharedTabDesk{panicDesk: desk.panicDesk, hostID: desk.hostID}
	tab.openTab(t, PasswordUser)
	check(t, desk.agents.Share(t.Context(), session.OwnerID(receiveWithin(t, desk.arrived)), desk.id))
	input := desk.upload(desk.write(t, "a.txt", "mine"), remoteHome+"/a.txt")
	expectBytes(t, receiveWithin(t, desk.startUpload(t, input.LocalPath, input.RemotePath)), mcp.StatusUserInControl, 0)
	check(t, desk.agents.HandBack(desk.id))
	_, result := desk.decide(t, mcp.UploadFileName, input, approval.Approved)
	expectBytes(t, result, mcp.StatusCompleted, 4)
	check(t, desk.agents.StopSharing(desk.id))
	if failure := desk.call(t, mcp.UploadFileName, input, &struct{}{}); !strings.Contains(failure, "no open session") {
		t.Errorf("upload_file = %q, want no session anymore", failure)
	}
	page, err := desk.journal.List(t.Context(), audit.Query{})
	check(t, err)
	if entries := page.Entries; len(entries) != 3 || entries[0].SessionID != audit.InvalidSessionID || entries[0].Shared ||
		entries[1].SessionID != desk.id || !entries[1].Shared || entries[2].SessionID != desk.id || len(desk.asked) != 0 {
		t.Errorf("entries = %+v with %d questions left, want the tab until it was not shared", entries, len(desk.asked))
	}
}

// OpenSSH creates a file with the mode of the request, so nobody else can open
// the partial one, not even for an instant.
func TestTransferCreatesThePartialFilePrivate(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	remote, err := transfer.NewSessionRemotes(desk.registry).Open(t.Context(), desk.id)
	check(t, err)
	defer func() { _ = remote.Close() }()
	destination, err := remote.Destination(t.Context(), "/tmp/private")
	check(t, err)
	check(t, destination.Prepare(0o644))
	if got := desk.remote(t, "stat -c %a /tmp/.pegasus-*.part"); got != "600" {
		t.Errorf("mode of the partial file = %q, want 600", got)
	}
	check(t, destination.Commit())
	if got := desk.remote(t, "stat -c %a /tmp/private"); got != "644" {
		t.Errorf("mode of the file = %q, want 644", got)
	}
}

// The server refuses a plain rename over a file, which is what keeps an upload
// that was shown as new from replacing one that appeared meanwhile.
func TestTransferDoesNotReplaceAFileThatAppearedWhileAsked(t *testing.T) {
	desk := newTransferDesk(t, Start(t.Context(), t))
	source, target := desk.write(t, "a.txt", "mine"), "/tmp/appears"
	results := desk.startUpload(t, source, target)
	pending := receiveWithin(t, desk.asked)
	desk.remote(t, "printf theirs > "+target)
	check(t, desk.queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}))
	if result := receiveWithin(t, results); !result.IsError {
		t.Errorf("upload_file = %v, want it refused", result.StructuredContent)
	}
	if got := desk.remote(t, "cat "+target+"; echo; ls -A /tmp | grep -c pegasus || true"); got != "theirs\n0" {
		t.Errorf("server holds %q, want theirs and no part", got)
	}
}
