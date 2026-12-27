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
