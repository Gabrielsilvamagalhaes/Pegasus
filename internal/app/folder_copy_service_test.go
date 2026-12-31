package app

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func TestTheUserSeesStopsAndClosesTheCopyOfAFolder(t *testing.T) {
	news, stops := []string{}, 0
	copies := newAnnouncedFolderCopies(func(name string, _ ...any) bool { news = append(news, name); return true })
	service := NewFolderCopyService(copies)
	progress := copies.Begin(transfer.FolderCopy{SessionID: "s1", Direction: transfer.Upload, Files: 2, Bytes: 9}, func() { stops++ })
	shown := service.ListFolderCopies()
	if len(shown) != 1 || shown[0].State != transfer.FolderCopying || shown[0].Files != 2 || shown[0].SessionID != "s1" {
		t.Fatalf("ListFolderCopies() = %+v", shown)
	}
	service.StopFolderCopy(shown[0].ID)
	progress.End(transfer.FolderStopped, false)
	service.CloseFolderCopy(shown[0].ID)
	if left := service.ListFolderCopies(); left == nil || len(left) != 0 || stops != 1 {
		t.Errorf("ListFolderCopies() = %+v after %d stops, want an empty list", left, stops)
	}
	if want := []string{folderCopiesChanged, folderCopiesChanged, folderCopiesChanged}; !slices.Equal(news, want) {
		t.Errorf("news = %v, want %v", news, want)
	}
}

// Issue #36: a folder is listed without its changed lines, which are asked for one by one.
func TestApprovalFolderIsOfARequestThatWaits(t *testing.T) {
	events := newFakeApprovalScreen()
	queue := newAnnouncedApprovals(events.emit)
	service := NewApprovalService(queue, nil, nil)
	compared := linediff.Comparison{Outcome: linediff.Lines, Diff: linediff.Compare("", "a\n")}
	folder := &approval.FolderContents{
		Overwritten: []approval.FolderOverwrite{
			{FolderItem: approval.FolderItem{Name: "a", Size: 2}, BeforeSize: 1, Changes: &compared, IsKept: true},
			{FolderItem: approval.FolderItem{Name: "b"}},
		},
		LeftOut: []approval.FolderLeftOut{{Name: ".env", Reason: "off_limits"}},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = queue.Ask(t.Context(), approval.Request{Kind: approval.FolderKind, SessionID: "s", Text: "x", Folder: folder})
	}()
	asked := <-events.Asked
	shown, err := service.ApprovalFolder(asked.ID)
	want := OverwrittenFile{Name: "a", Size: 2, BeforeSize: 1, HasLines: true, Added: 1, IsCompared: true, CanUndo: true}
	if err != nil || shown.Overwritten[0] != want || shown.Overwritten[1].IsCompared || shown.LeftOut[0].Name != ".env" || shown.Created == nil {
		t.Errorf("ApprovalFolder() = %+v, %v", shown, err)
	}
	if lines, err := service.ApprovalFolderFile(asked.ID, 0); err != nil || lines.Diff.Added != 1 {
		t.Errorf("ApprovalFolderFile() = %+v, %v", lines, err)
	}
	for _, place := range []int{-1, 1, 2} {
		if _, err := service.ApprovalFolderFile(asked.ID, place); err == nil {
			t.Errorf("ApprovalFolderFile(%d) succeeded, want no comparison", place)
		}
	}
	_ = service.ApproveOnce(asked.ID)
	<-done
	if _, err := service.ApprovalFolder(asked.ID); err == nil {
		t.Error("ApprovalFolder() succeeded for a request that was answered")
	}
}

func TestAFolderIsUndoneThroughTheSessionOfTheSameLogin(t *testing.T) {
	history := &FakeAgentHistory{Batch: agentchange.BatchOutcome{Turned: 3, Changed: []string{"/srv/a"}}}
	service := NewAgentChangesService(history, FakeOpenSessions{deploySession("root"), deploySession("deploy")}, nil)
	outcome, err := service.UndoAgentBatch(t.Context(), "b1")
	if err != nil || outcome.Turned != 3 || !slices.Equal(outcome.Changed, []string{"/srv/a"}) || outcome.Failed == nil {
		t.Errorf("UndoAgentBatch() = %+v, %v", outcome, err)
	}
	if _, err := service.RedoAgentBatch(t.Context(), "b1"); err != nil {
		t.Errorf("RedoAgentBatch() error = %v", err)
	}
	if want := []string{"undo b1 through s-deploy", "redo b1 through s-deploy"}; !slices.Equal(history.Turned, want) {
		t.Errorf("turned %q, want %q", history.Turned, want)
	}
	var failure *CodedError
	service = NewAgentChangesService(history, FakeOpenSessions{deploySession("root")}, nil)
	if _, err := service.UndoAgentBatch(t.Context(), "b1"); !errors.As(err, &failure) || failure.Code != codeAgentChangeNotConnected {
		t.Errorf("UndoAgentBatch() error = %v, want %s", err, codeAgentChangeNotConnected)
	}
}

func TestManyNewsArePacedAndTheLastOneGetsThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var told atomic.Int32
		news := newPacedNews(time.Second, func() { told.Add(1) })
		for range 100 {
			news.note()
		}
		if told.Load() != 1 {
			t.Errorf("told %d times at once, want 1", told.Load())
		}
		time.Sleep(10 * time.Second)
		if told.Load() != 2 {
			t.Errorf("told %d times in the end, want 2", told.Load())
		}
		news.note()
		news.note()
		news.close()
		time.Sleep(10 * time.Second)
		if told.Load() != 3 {
			t.Errorf("told %d times after close, want 3", told.Load())
		}
	})
}
