package claudecode_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

// shellScript stands in for `claude`: the real one is never run by a test.
func shellScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestExecRunnerKeepsBothOutputsOfAFailure(t *testing.T) {
	runner := claudecode.ExecRunner{}
	output, err := runner.Run(context.Background(), shellScript(t, `echo "$1"; echo bad >&2; exit 3`), "out")
	if err == nil || output != "out\nbad" {
		t.Errorf("Run() = %q, %v", output, err)
	}
}

func TestExecRunnerRunsInAnEmptyFolderItRemoves(t *testing.T) {
	output, err := claudecode.ExecRunner{}.Run(context.Background(), shellScript(t, "ls -A; pwd"))
	if err != nil || !strings.Contains(output, "pegasus-claude-") || strings.Contains(output, "\n") {
		t.Fatalf("Run() = %q, %v", output, err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Stat(%s) = %v, want it removed", output, err)
	}
}

func TestExecRunnerCutsALongOutput(t *testing.T) {
	output, err := claudecode.ExecRunner{}.Run(context.Background(), shellScript(t, "head -c 100000 /dev/zero | tr '\\0' a"))
	if err != nil || len(output) != 4096 {
		t.Errorf("Run() kept %d bytes, %v; want 4096", len(output), err)
	}
}

func TestExecRunnerStopsAProgramThatHangs(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := (claudecode.ExecRunner{}).Run(ctx, shellScript(t, "exec sleep 30")); err == nil {
		t.Error("Run() of a hung program succeeded")
	}
}
