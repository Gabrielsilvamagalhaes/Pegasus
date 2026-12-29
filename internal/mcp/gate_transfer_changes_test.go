package mcp

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// FakeChangeHistory keeps the changes in memory, or fails with Err. OnBegin, when set,
// runs before a change is kept.
type FakeChangeHistory struct {
	Err     error
	OnBegin func()

	mutex     sync.Mutex
	attempts  []agentchange.Attempt
	discarded []agentchange.ID
}

func (f *FakeChangeHistory) Begin(_ context.Context, attempt agentchange.Attempt) (agentchange.ID, error) {
	if f.OnBegin != nil {
		f.OnBegin()
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.Err != nil {
		return 0, f.Err
	}
	f.attempts = append(f.attempts, attempt)
	return agentchange.ID(len(f.attempts)), nil
}

func (f *FakeChangeHistory) Discard(_ context.Context, id agentchange.ID) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.discarded = append(f.discarded, id)
	return nil
}

// only returns the one change that was kept and not discarded.
func (f *FakeChangeHistory) only(t *testing.T) agentchange.Attempt {
	t.Helper()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if len(f.attempts) != 1 || len(f.discarded) != 0 {
		t.Fatalf("kept %d changes and discarded %d, want 1 and 0", len(f.attempts), len(f.discarded))
	}
	return f.attempts[0]
}

func (d *transferDesk) edit(old, replacement string) EditFileInput {
	return EditFileInput{SessionID: d.id, RemotePath: "/srv/b", OldText: old, NewText: replacement}
}

func TestAnUploadShowsWhatItChangesAndKeepsBothVersions(t *testing.T) {
	desk := newTransferDesk(t)
	desk.history.OnBegin = func() {
		if now, _ := desk.remote.Content("/srv/b"); now != "remote" {
			t.Errorf("the file has %q before its version is kept", now)
		}
	}
	pending, _ := desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	if changes := pending.Changes; changes == nil || changes.Diff.Added != 1 || changes.Diff.Removed != 1 {
		t.Errorf("asked with the changes %+v, want one line for another", changes)
	}
	kept := desk.history.only(t)
	if string(kept.Before.Content) != "remote" || string(kept.After.Content) != "local content" {
		t.Errorf("kept %q and %q", kept.Before.Content, kept.After.Content)
	}
	if kept.Tool != agentchange.Uploaded || kept.Approval != agentchange.ByUser || kept.Path != "/srv/b" ||
		kept.HostName != "web-1" || kept.Login.HostID != desk.hostID || kept.Login.User == "" || kept.Login.Address == "" {
		t.Errorf("kept %+v", kept)
	}
}

func TestADownloadChangesNothingToKeep(t *testing.T) {
	desk := newTransferDesk(t)
	input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/b", LocalPath: "/home/u/b"}
	pending, _ := desk.decide(t, DownloadFileName, input, approval.Approved)
	if pending.Changes != nil || len(desk.history.attempts) != 0 {
		t.Errorf("asked with %+v and kept %d changes, want none", pending.Changes, len(desk.history.attempts))
	}
}

func TestADeniedUploadIsNotKept(t *testing.T) {
	desk := newTransferDesk(t)
	desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Denied)
	if len(desk.history.attempts) != 0 {
		t.Errorf("kept %+v, want nothing", desk.history.attempts)
	}
}

func TestAutoModeKeepsTheChangeAsSuch(t *testing.T) {
	desk := newTransferDesk(t)
	setAutomatic(t, desk.commandDesk)
	desk.gate.approver = NewAutoModeApprover(desk.approvals, desk.registry, desk.hosts)
	call(t, desk.agent, UploadFileName, desk.upload("/srv/c"))
	if kept := desk.history.only(t); kept.Approval != agentchange.ByAutoMode || kept.Before.Exists {
		t.Errorf("kept %+v, want a file created in auto mode", kept)
	}
}

func TestAnUploadIsRefusedWhenTheFileChangedSinceTheQuestion(t *testing.T) {
	desk := newTransferDesk(t)
	results := desk.startTransfer(t.Context(), UploadFileName, desk.upload("/srv/b"))
	pending := receive(t, desk.asked)
	desk.remote.Put("/srv/b", "somebody else's")
	if err := desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	text := received(t, receive(t, results))
	if now, _ := desk.remote.Content("/srv/b"); now != "somebody else's" || !strings.Contains(text, "changed after the user was asked") {
		t.Errorf("upload_file = %q with %q there, want it refused", text, now)
	}
	if len(desk.history.attempts) != 0 {
		t.Error("a change that was not made was kept")
	}
}

func TestNothingIsReplacedWhenTheEarlierVersionCannotBeKept(t *testing.T) {
	desk := newTransferDesk(t)
	desk.history.Err = errors.New("database is locked")
	_, result := desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	text := received(t, result)
	if now, _ := desk.remote.Content("/srv/b"); now != "remote" || !strings.Contains(text, errVersionNotKept.Error()) {
		t.Errorf("upload_file = %q with %q there, want it refused", text, now)
	}
}

// Only a copy whose end nobody knows stays in the history: it may be there.
func TestAFailedCopyIsDiscardedUnlessItMayBeThere(t *testing.T) {
	for name, partIsLeft := range map[string]bool{"failed": false, "unknown": true} {
		desk := newTransferDesk(t)
		desk.remote.CommitErr = errors.New("connection lost")
		if partIsLeft {
			desk.remote.CloseErr = errors.New("connection lost")
		}
		desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
		if kept, discarded := len(desk.history.attempts), len(desk.history.discarded); kept != 1 || (discarded == 0) != partIsLeft {
			t.Errorf("%s: kept %d and discarded %d changes", name, kept, discarded)
		}
	}
}

func TestAnUploadOfTheSameContentIsNoChange(t *testing.T) {
	desk := newTransferDesk(t)
	desk.remote.Put("/srv/b", "local content")
	desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	if len(desk.history.attempts) != 0 {
		t.Errorf("kept %+v, want nothing", desk.history.attempts)
	}
}

func TestWhatCannotBeReadIsKeptWithTheReason(t *testing.T) {
	desk := newTransferDesk(t)
	desk.remote.Unreadable = true
	pending, _ := desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	if kept := desk.history.only(t); kept.Missing != agentchange.Unreadable || pending.Changes.Outcome != linediff.NotKept {
		t.Errorf("asked with %+v and kept %+v", pending.Changes, kept)
	}
	desk = newTransferDesk(t)
	desk.remote.Put("/srv/b", strings.Repeat("x", agentchange.MaxContentBytes+1))
	desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	if kept := desk.history.only(t); kept.Missing != agentchange.TooLarge || kept.Before.Content != nil {
		t.Errorf("kept %+v", kept)
	}
}

func TestAnApprovedEditChangesTheLinesAndIsRecordedWithoutThem(t *testing.T) {
	desk := newTransferDesk(t)
	desk.remote.Put("/srv/b", "port = 80\npassword = hunter2\n")
	pending, result := desk.decide(t, EditFileName, desk.edit("port = 80", "port = 8080"), approval.Approved)
	if want := "/srv/b\n31\nexisting\n\nweb-1"; pending.Text != want || pending.Kind != approval.EditKind {
		t.Errorf("asked %s %q, want %q", pending.Kind, pending.Text, want)
	}
	if changes := pending.Changes; changes == nil || changes.Diff.Added != 1 || changes.Diff.Removed != 1 {
		t.Errorf("asked with the changes %+v", changes)
	}
	if answer := answered[TransferOutput](t, result); answer.Status != StatusCompleted {
		t.Errorf("edit_file = %+v, want it completed", answer)
	}
	if now, _ := desk.remote.Content("/srv/b"); now != "port = 8080\npassword = hunter2\n" {
		t.Errorf("the file has %q", now)
	}
	if kept := desk.history.only(t); kept.Tool != agentchange.Edited {
		t.Errorf("kept %+v, want an edit", kept)
	}
	entry := recorded(t, desk.journal)[0]
	if !strings.Contains(entry.Command, "file: /srv/b") || strings.Contains(entry.Command, "port") || entry.Outcome != audit.OutcomeCompleted {
		t.Errorf("entry = %+v, want the path and nothing of the file", entry)
	}
}

func TestARefusedEditAsksNobodyAndQuotesNothing(t *testing.T) {
	desk := newTransferDesk(t)
	desk.remote.Put("/srv/b", "port = 80\npassword = hunter2\n")
	for old, want := range map[string]string{"password = hunter": editNoMatchText, "": editExistsText} {
		if text := received(t, call(t, desk.agent, EditFileName, desk.edit(old, "x"))); !strings.Contains(text, want) || strings.Contains(text, "hunter2") {
			t.Errorf("edit_file of %q = %q, want %q", old, text, want)
		}
	}
	if len(desk.asked) != 0 || len(desk.history.attempts) != 0 {
		t.Error("a refused edit asked the user or was kept")
	}
	for _, entry := range recorded(t, desk.journal) {
		if entry.Outcome != audit.OutcomeNotRun {
			t.Errorf("entry = %+v, want it not run", entry)
		}
	}
}

func TestTheAuditLeavesOutTheTextOfAnEditWithInvalidArguments(t *testing.T) {
	desk := newTransferDesk(t)
	call(t, desk.agent, EditFileName, map[string]any{"session_id": desk.id, "new_text": "password = hunter2", "path": "/srv/b"})
	entry := recorded(t, desk.journal)[0]
	if strings.Contains(entry.Command, "hunter2") || !strings.HasPrefix(entry.Command, "edit_file") || !entry.InvalidInput {
		t.Errorf("entry = %+v, want no text of the file", entry)
	}
}

func TestRewrite(t *testing.T) {
	file := func(content string) transfer.Snapshot {
		return transfer.Snapshot{Exists: true, Size: int64(len(content)), Content: []byte(content)}
	}
	cases := map[string]struct {
		before           transfer.Snapshot
		old, replacement string
		want, refusal    string
	}{
		"a line":               {before: file("a\nb\nc\n"), old: "b", replacement: "x", want: "a\nx\nc\n"},
		"with its break":       {before: file("a\nb\nc\n"), old: "b\n", replacement: "x\ny\n", want: "a\nx\ny\nc\n"},
		"break left out":       {before: file("a\nb\nc\n"), old: "b\n", replacement: "x", want: "a\nx\nc\n"},
		"several lines":        {before: file("a\nb\nc\n"), old: "a\nb", replacement: "x", want: "x\nc\n"},
		"deleted":              {before: file("a\nb\nc\n"), old: "b", want: "a\nc\n"},
		"emptied line":         {before: file("a\nb\nc\n"), old: "b", replacement: "\n", want: "a\n\nc\n"},
		"blank line":           {before: file("a\n\nc\n"), old: "\n", replacement: "x", want: "a\nx\nc\n"},
		"last, no break":       {before: file("a\nb"), old: "b", replacement: "x\n", want: "a\nx"},
		"Windows line ends":    {before: file("a\r\nb\r\nc\r\n"), old: "a\nb", replacement: "x\ny", want: "x\r\ny\r\nc\r\n"},
		"deleted in Windows":   {before: file("a\r\nb\r\n"), old: "a", want: "b\r\n"},
		"new file":             {replacement: "a\n", want: "a\n"},
		"empty file":           {before: file(""), replacement: "a\n", want: "a\n"},
		"part of a line":       {before: file("abc\n"), old: "ab", replacement: "x", refusal: editNoMatchText},
		"end of a line":        {before: file("abc\n"), old: "bc", replacement: "x", refusal: editNoMatchText},
		"twice":                {before: file("a\nb\na\n"), old: "a", replacement: "x", refusal: "2 times"},
		"overlapping":          {before: file("a\na\na\n"), old: "a\na", replacement: "x", refusal: "2 times"},
		"no file":              {old: "a", replacement: "x", refusal: editMissingText},
		"no old text":          {before: file("a\n"), replacement: "x", refusal: editExistsText},
		"no change":            {before: file("a\n"), old: "a", replacement: "a", refusal: editSameText},
		"binary file":          {before: file("a\n\x00"), old: "a", replacement: "x", refusal: editBinaryText},
		"binary text":          {before: file("a\n"), old: "a", replacement: "\x00", refusal: editBinaryText},
		"unreadable":           {before: transfer.Snapshot{Exists: true, Size: 3, IsUnreadable: true}, old: "a", refusal: editUnreadText},
		"too large":            {before: transfer.Snapshot{Exists: true, Size: 3 << 20}, old: "a", refusal: "at most"},
		"too large afterwards": {replacement: strings.Repeat("x", agentchange.MaxContentBytes+1), refusal: "at most"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := EditFileInput{OldText: test.old, NewText: test.replacement}.rewrite(test.before)
			if test.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), test.refusal) {
					t.Errorf("rewrite() = %q, %v; want %q", got, err, test.refusal)
				}
				return
			}
			if err != nil || string(got) != test.want {
				t.Errorf("rewrite() = %q, %v; want %q", got, err, test.want)
			}
		})
	}
}
