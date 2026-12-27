package claudecode_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

var broken = claudecodetest.Reply{Output: "bad config", Err: errExit}

// Nothing answers after the removal: whether it happened cannot be told.
func TestAFailedRemovalFollowedByAFailedQueryLeavesTheStateUnknown(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	runner.Replies[remove] = claudecodetest.Reply{Output: "slow", Err: context.DeadlineExceeded}
	runner.Replies[restore] = claudecodetest.Reply{Output: "already exists", Err: errExit}
	runner.AfterRun = map[string]func(){remove: func() { runner.Replies[get] = broken }}
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
	var unknown *claudecode.StateUnknownError
	if !errors.As(err, &unknown) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Replace() = %v, want a StateUnknownError", err)
	}
	got := unknown.FailureParams()
	if unknown.FailureCode() != "claudecode.state_unknown" || got["check"] != "claude "+get ||
		got["restore"] != "claude "+restore || got["output"] != "slow" {
		t.Errorf("failure = %s %v", unknown.FailureCode(), got)
	}
}

// A removal that succeeded is certain: the entry is gone, whatever `claude`
// does not answer afterwards.
func TestAConfirmedRemovalIsNeverReportedAsUnknown(t *testing.T) {
	timedOut := claudecodetest.Reply{Output: "slow", Err: context.DeadlineExceeded}
	failed := claudecodetest.Reply{Output: "boom", Err: errExit}
	for name, test := range map[string]struct {
		added, restored claudecodetest.Reply
		code, check     string
	}{
		"both adds fail":    {failed, failed, "claudecode.restore_failed", ""},
		"new add times out": {timedOut, failed, "claudecode.restore_unverified", "claude " + get},
		"restore times out": {failed, timedOut, "claudecode.restore_unverified", "claude " + get},
	} {
		runner := installed()
		runner.Replies[get] = userEntry(old)
		runner.Replies[add], runner.Replies[restore] = test.added, test.restored
		runner.AfterRun = map[string]func(){remove: func() { runner.Replies[get] = broken }}
		err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
		var lost *claudecode.RestoreFailedError
		if !errors.As(err, &lost) {
			t.Errorf("%s: Replace() = %v, want a RestoreFailedError", name, err)
			continue
		}
		got := lost.FailureParams()
		if lost.FailureCode() != test.code || got["check"] != test.check || got["restore"] != "claude "+restore {
			t.Errorf("%s: failure = %s %v", name, lost.FailureCode(), got)
		}
	}
}

// The removal failed, but the query after it answered that the entry is gone.
func TestARemovalConfirmedByTheQueryIsNotUnknown(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	runner.Replies[remove] = claudecodetest.Reply{Err: context.DeadlineExceeded}
	runner.Replies[restore] = claudecodetest.Reply{Err: errExit}
	runner.AfterRun = map[string]func(){
		remove:  func() { runner.Replies[get] = notRegistered },
		restore: func() { runner.Replies[get] = broken },
	}
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
	var lost *claudecode.RestoreFailedError
	if !errors.As(err, &lost) || lost.FailureCode() != "claudecode.restore_failed" {
		t.Errorf("Replace() = %v, want a RestoreFailedError", err)
	}
}
