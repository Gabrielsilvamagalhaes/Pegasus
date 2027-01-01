package mcp

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

// newFolderDesk has /home/u/dist on this computer and /srv/public on the host.
func newFolderDesk(t *testing.T) *transferDesk {
	t.Helper()
	desk := newTransferDesk(t)
	for name, content := range map[string]string{
		"index.html": "new\n", "robots.txt": "same", "assets/app.css": "css", "zoo.txt": "zoo", ".env": "secret",
	} {
		desk.local.Put("/home/u/dist/"+name, content)
	}
	desk.local.Refuses = map[string]error{"/home/u/dist/.env": transfer.ErrProtected}
	desk.remote.Put("/srv/public/index.html", "old\n")
	desk.remote.Put("/srv/public/robots.txt", "same")
	desk.remote.Put("/srv/public/theirs.txt", "stays")
	return desk
}

func (d *transferDesk) uploadFolder() UploadFileInput {
	return UploadFileInput{SessionID: d.id, LocalPath: "/home/u/dist", RemotePath: "/srv/public"}
}

// told is the text of an answer, without the quotes of JSON.
func told(t *testing.T, result *mcpsdk.CallToolResult) string {
	t.Helper()
	return result.Content[0].(*mcpsdk.TextContent).Text
}

func itemNames(items []approval.FolderItem) []string {
	names := []string{}
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names
}

func TestAFolderIsAskedAboutOnceAndCopiedFileByFile(t *testing.T) {
	desk := newFolderDesk(t)
	pending, result := desk.decide(t, UploadFileName, desk.uploadFolder(), approval.Approved)
	if want := "upload\n/home/u/dist\n/srv/public\n3\n10\n1\nmerge\n\nweb-1"; pending.Kind != approval.FolderKind || pending.Text != want {
		t.Errorf("asked %s %q, want %q", pending.Kind, pending.Text, want)
	}
	shown := pending.Folder
	if len(shown.Overwritten) != 1 || shown.Overwritten[0].Changes.Diff.Added != 1 || !shown.Overwritten[0].IsKept {
		t.Errorf("Overwritten = %+v, want index.html with one changed line", shown.Overwritten)
	}
	if got := itemNames(shown.Created); !slices.Equal(got, []string{"assets/app.css", "zoo.txt"}) || !slices.Equal(shown.NewFolders, []string{"assets"}) {
		t.Errorf("Created = %v in new folders %v", got, shown.NewFolders)
	}
	if got := itemNames(shown.Unchanged); !slices.Equal(got, []string{"robots.txt"}) {
		t.Errorf("Unchanged = %v, want robots.txt", got)
	}
	answer := answered[TransferOutput](t, result)
	if answer.Status != StatusCompleted || answer.Files != 3 || answer.Bytes != 10 || answer.Unchanged != 1 ||
		!slices.Equal(answer.LeftOut, []LeftOutFile{{Name: ".env", Reason: "off limits to an agent"}}) {
		t.Errorf("upload_file = %+v", answer)
	}
	for name, want := range map[string]string{"index.html": "new\n", "assets/app.css": "css", "theirs.txt": "stays"} {
		if got, _ := desk.remote.Content("/srv/public/" + name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if copied := desk.copies.List(); len(copied) != 1 || copied[0].State != transfer.FolderCopied || copied[0].DoneFiles != 3 || copied[0].DoneBytes != 10 {
		t.Errorf("copies = %+v", copied)
	}
}

func TestAFolderIsOneBatchInTheHistoryAndOneEntryInTheAudit(t *testing.T) {
	desk := newFolderDesk(t)
	desk.decide(t, UploadFileName, desk.uploadFolder(), approval.Approved)
	batches := map[agentchange.Batch]int{}
	for _, attempt := range desk.history.attempts {
		batches[attempt.Batch]++
		if attempt.Batch.ID == "" || attempt.Batch.Folder != "/srv/public" || attempt.After.Content == nil {
			t.Errorf("attempt = %+v, want both versions in the batch of /srv/public", attempt)
		}
	}
	if len(batches) != 1 || len(desk.history.attempts) != 3 {
		t.Errorf("batches = %v, want one of 3 files", batches)
	}
	entries := recorded(t, desk.journal)
	if len(entries) != 1 || entries[0].Outcome != audit.OutcomeCompleted {
		t.Fatalf("entries = %+v, want one that completed", entries)
	}
	for _, want := range []string{"folder: 3 files, 10 bytes", "overwrites: 1", "left out: 1", "\nassets/app.css\n"} {
		if !strings.Contains(entries[0].Command, want) {
			t.Errorf("entry %q lacks %q", entries[0].Command, want)
		}
	}
}

func TestADeniedFolderCreatesNothingAndTellsNothing(t *testing.T) {
	desk := newFolderDesk(t)
	_, result := desk.decide(t, UploadFileName, desk.uploadFolder(), approval.Denied)
	answer := answered[TransferOutput](t, result)
	if answer.Status != StatusDenied || answer.Unchanged != 0 || answer.LeftOut != nil || desk.remote.Created("/srv/public/assets") {
		t.Errorf("upload_file = %+v, want it denied and nothing created", answer)
	}
	if len(desk.copies.List()) != 0 {
		t.Errorf("copies = %+v, want none", desk.copies.List())
	}
}

func TestADownloadedFolderSaysNothingAboutWhatIsTheSame(t *testing.T) {
	desk := newFolderDesk(t)
	desk.local.Put("/home/u/copy/robots.txt", "same")
	input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/public", LocalPath: "/home/u/copy"}
	pending, result := desk.decide(t, DownloadFileName, input, approval.Approved)
	if len(pending.Folder.Overwritten) != 1 || pending.Folder.Overwritten[0].Changes != nil || pending.Folder.Overwritten[0].IsKept {
		t.Errorf("Overwritten = %+v, want robots.txt without a comparison", pending.Folder.Overwritten)
	}
	if answer := answered[TransferOutput](t, result); answer.Files != 3 || answer.Unchanged != 0 || len(desk.history.attempts) != 0 {
		t.Errorf("download_file = %+v, history = %v", answer, desk.history.attempts)
	}
}

func TestAFolderThatCannotBeCopiedAsksNobody(t *testing.T) {
	cases := map[string]func(desk *transferDesk) UploadFileInput{
		"too large, with 0 MB in 2,002 files": func(desk *transferDesk) UploadFileInput {
			for number := range transfer.MaxFolderFiles {
				desk.local.Put(fmt.Sprintf("/home/u/many/%d", number), "")
			}
			desk.local.Put("/home/u/many/x/y", "")
			desk.local.Put("/home/u/many/x/z", "")
			return UploadFileInput{SessionID: desk.id, LocalPath: "/home/u/many", RemotePath: "/srv/public"}
		},
		`"index.html" is a file on one side`: func(desk *transferDesk) UploadFileInput {
			desk.remote = transfertest.NewFakeFiles(map[string]string{"/srv/public/index.html/x": ""})
			desk.remotes.Files = desk.remote
			return desk.uploadFolder()
		},
		`remote_path "/srv/b" is a file`: func(desk *transferDesk) UploadFileInput {
			input := desk.uploadFolder()
			input.RemotePath = "/srv/b"
			return input
		},
		`remote_path "/srv/public" is a directory`: func(desk *transferDesk) UploadFileInput {
			desk.remote.DestinationErr = transfer.ErrDirectory
			return desk.upload("/srv/public")
		},
		"expected a folder that exists, or a new one": func(desk *transferDesk) UploadFileInput {
			desk.remote.FolderErr = transfer.ErrUnusable
			return desk.uploadFolder()
		},
	}
	for want, prepare := range cases {
		desk := newFolderDesk(t)
		text := told(t, call(t, desk.agent, UploadFileName, prepare(desk)))
		if !strings.Contains(text, want) || !strings.HasPrefix(text, notTransferred) || len(desk.asked) != 0 {
			t.Errorf("upload_file = %s, want %q and nobody asked", text, want)
		}
	}
}

// startFolder approves the upload, with act running while the second file is copied.
func (d *transferDesk) startFolder(t *testing.T, act func()) string {
	t.Helper()
	files := 0
	d.local.OnRead = func(number int) {
		if number != 1 {
			return
		}
		if files++; files == 2 {
			act()
		}
	}
	_, result := d.decide(t, UploadFileName, d.uploadFolder(), approval.Approved)
	return told(t, result)
}

func TestTheUserStopsAFolderAndWhatIsInPlaceStays(t *testing.T) {
	desk := newFolderDesk(t)
	text := desk.startFolder(t, func() { desk.copies.Stop(desk.copies.List()[0].ID) })
	for _, want := range []string{"the user stopped it", "1 of 3 files are in place", `ended at "assets/app.css"`, "do not repeat it"} {
		if !strings.Contains(text, want) {
			t.Errorf("the agent reads %q, want %q", text, want)
		}
	}
	if _, exists := desk.remote.Content("/srv/public/assets/app.css"); exists {
		t.Error("the file was put in place after the user stopped the copy")
	}
	if got, _ := desk.remote.Content("/srv/public/index.html"); got != "new\n" {
		t.Errorf("index.html = %q, want the copy that was complete", got)
	}
	if copied := desk.copies.List()[0]; copied.State != transfer.FolderStopped || copied.DoneFiles != 1 || copied.IsUnsure {
		t.Errorf("copy = %+v", copied)
	}
	entry := recorded(t, desk.journal)[0]
	if entry.Outcome != audit.OutcomeUnknown || !strings.Contains(entry.Command, "copied: 1 of 3 files\nended at: assets/app.css") {
		t.Errorf("entry = %s %q", entry.Outcome, entry.Command)
	}
}

func TestAFolderEndsAtTheFileThatFails(t *testing.T) {
	broken := errors.New("connection lost")
	cases := map[string]struct {
		act      func(desk *transferDesk)
		want     string
		state    transfer.FolderCopyState
		isUnsure bool
	}{
		"nobody knows": {func(desk *transferDesk) { desk.remote.CommitErr, desk.remote.CloseErr = broken, broken },
			`Whether "assets/app.css" is in place is unknown`, transfer.FolderFailed, true},
		"it changed": {func(desk *transferDesk) { desk.local.VerifyErr = transfer.ErrChanged },
			"changed after the user was asked", transfer.FolderChanged, false},
		"the tab closed": {func(desk *transferDesk) { _ = desk.registry.Sessions().Close(desk.id) },
			"the session ended", transfer.FolderCutOff, false},
		"the connection ended before the session": {func(desk *transferDesk) {
			desk.remote.CommitErr = broken
			time.AfterFunc(20*time.Millisecond, func() { _ = desk.registry.Sessions().Close(desk.id) })
		}, "the session ended", transfer.FolderCutOff, false},
		"no room for the earlier version": {func(desk *transferDesk) { desk.history.Err = broken },
			"could not be recorded", transfer.FolderFailed, false},
	}
	for name, tc := range cases {
		desk := newFolderDesk(t)
		text := desk.startFolder(t, func() { tc.act(desk) })
		if !strings.Contains(text, tc.want) || !strings.Contains(text, "1 of 3 files are in place") {
			t.Errorf("%s: the agent reads %q, want %q", name, text, tc.want)
		}
		if copied := desk.copies.List()[0]; copied.State != tc.state || copied.IsUnsure != tc.isUnsure || copied.Current != "assets/app.css" {
			t.Errorf("%s: copy = %+v, want %s", name, copied, tc.state)
		}
	}
}

func TestAFileThatChangedWhileTheUserReadIsNotReplaced(t *testing.T) {
	desk := newFolderDesk(t)
	results := desk.startTransfer(t.Context(), UploadFileName, desk.uploadFolder())
	pending := receive(t, desk.asked)
	desk.remote.Put("/srv/public/index.html", "abc\n") // As long as the one that was shown.
	if err := desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	text := told(t, receive(t, results))
	if got, _ := desk.remote.Content("/srv/public/index.html"); got != "abc\n" || !strings.Contains(text, "0 of 3 files") {
		t.Errorf("index.html = %q, the agent reads %q; want the file left alone", got, text)
	}
}

func TestAHeavyFolderKeepsOnlyWhatAnUndoNeeds(t *testing.T) {
	desk := newFolderDesk(t)
	for number := range 33 {
		desk.local.Put(fmt.Sprintf("/home/u/dist/big/%d", number), strings.Repeat("x", 2<<20))
	}
	desk.decide(t, UploadFileName, desk.uploadFolder(), approval.Approved)
	for _, attempt := range desk.history.attempts {
		if (attempt.After.Content == nil) == attempt.Before.Exists || attempt.After.Mark == "" {
			t.Errorf("%s keeps its content = %t, want only those that replace a file", attempt.Path, attempt.After.Content != nil)
		}
	}
}

func TestGroupedNumbers(t *testing.T) {
	for number, want := range map[int]string{0: "0", 999: "999", 9340: "9,340", 1234567: "1,234,567"} {
		if got := grouped(number); got != want {
			t.Errorf("grouped(%d) = %q, want %q", number, got, want)
		}
	}
}
