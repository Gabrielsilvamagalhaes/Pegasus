package claudecode_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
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

func TestExecRunnerAsksOnStdinAndKeepsTheWholeAnswer(t *testing.T) {
	program := shellScript(t, `read line; echo bad >&2; echo "$line $1"; head -c 100000 /dev/zero | tr '\0' a; exit 3`)
	output, err := claudecode.ExecRunner{}.Ask(context.Background(), program, "models?\n", "now")
	if err == nil || !strings.HasPrefix(output, "models? now\na") || len(output) != len("models? now\n")+100000 {
		t.Errorf("Ask() kept %d bytes, %v", len(output), err)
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

func TestExecRunnerKillsTheChildrenOfAProgramThatHangs(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	script := shellScript(t, `sleep 30 & echo $! > "$1"; wait`)
	if _, err := (claudecode.ExecRunner{}).Run(ctx, script, pidFile); err == nil {
		t.Fatal("Run() of a hung program succeeded")
	}
	written, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	for deadline := time.Now().Add(2 * time.Second); isRunning(strings.TrimSpace(string(written))); {
		if time.Now().After(deadline) {
			pid, _ := strconv.Atoi(strings.TrimSpace(string(written)))
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("child %d survived", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// isRunning counts a zombie, dead and not yet reaped, as gone.
func isRunning(pid string) bool {
	stat, err := os.ReadFile("/proc/" + pid + "/stat")
	return err == nil && !strings.Contains(string(stat), ") Z ")
}
