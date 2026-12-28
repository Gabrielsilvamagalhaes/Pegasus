package update

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// FakeProgramRunner starts nothing: every program ends with Exit and Err.
type FakeProgramRunner struct {
	Missing bool
	Exit    ProgramExit
	Err     error
	Started []Program
}

func (f *FakeProgramRunner) Exists(path string) bool { return !f.Missing && path == "/usr/bin/pkexec" }

func (f *FakeProgramRunner) Run(_ context.Context, program Program) (ProgramExit, error) {
	f.Started = append(f.Started, program)
	return f.Exit, f.Err
}

func TestAptRunsThroughPkexecWithoutAShell(t *testing.T) {
	runner := &FakeProgramRunner{}
	const path = "/home/me/a b;reboot/pegasus_0.2.0_amd64.deb"
	if err := NewInstaller(runner).Install(t.Context(), path); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	want := []string{
		"--disable-internal-agent", "/usr/bin/apt-get", "install", "--yes", "--no-remove",
		"-o", "DPkg::Lock::Timeout=60", "-o", "Dpkg::Options::=--force-confold", path,
	}
	started := runner.Started[0]
	if started.Path != "/usr/bin/pkexec" || !slices.Equal(started.Args, want) {
		t.Errorf("started %s %q, want %q", started.Path, started.Args, want)
	}
	for _, variable := range started.Env {
		if name, _, _ := strings.Cut(variable, "="); name != "PATH" && name != "LC_ALL" {
			t.Errorf("pkexec gets %s of the user", name)
		}
	}
}

func TestEveryWayNotToInstallIsToldApart(t *testing.T) {
	for name, test := range map[string]struct {
		exit ProgramExit
		want error
	}{
		"dismissed":      {ProgramExit{Code: 126, Output: "Request dismissed"}, ErrPasswordDismissed},
		"not authorized": {ProgramExit{Code: 127, Output: "Not authorized"}, ErrNotAuthorized},
	} {
		err := NewInstaller(&FakeProgramRunner{Exit: test.exit}).Install(t.Context(), "/p.deb")
		if !errors.Is(err, test.want) {
			t.Errorf("%s: Install() error = %v, want %v", name, err, test.want)
		}
	}
	err := NewInstaller(&FakeProgramRunner{Exit: ProgramExit{Code: 100, Output: "E: broken"}}).Install(t.Context(), "/p.deb")
	if failed, isApt := errors.AsType[*AptError](err); !isApt || failed.Output != "E: broken" || failed.ExitCode != 100 {
		t.Errorf("Install() error = %v, want an AptError with the output", err)
	}
	if failed := new(AptError); !errors.As(err, &failed) || failed.FailureCode() != "update.apt_failed" || failed.FailureParams()["output"] != "E: broken" {
		t.Errorf("the failure does not carry its code: %v", err)
	}
	started := errors.New("not started")
	if err := NewInstaller(&FakeProgramRunner{Err: started}).Install(t.Context(), "/p.deb"); !errors.Is(err, started) {
		t.Errorf("Install() error = %v, want %v", err, started)
	}
}

func TestWithoutPkexecNothingIsStarted(t *testing.T) {
	runner := &FakeProgramRunner{Missing: true}
	installer := NewInstaller(runner)
	if !errors.Is(installer.Ready(), ErrNoPkexec) || !errors.Is(installer.Install(t.Context(), "/p.deb"), ErrNoPkexec) {
		t.Error("an installer without pkexec claims to work")
	}
	if len(runner.Started) != 0 {
		t.Errorf("started %v", runner.Started)
	}
}

func shell(script string) Program {
	return Program{Path: "/bin/sh", Args: []string{"-c", script}, Env: []string{"ONLY=this"}}
}

func TestExecRunnerReturnsTheExitCodeAndTheOutput(t *testing.T) {
	exit, err := ExecRunner{}.Run(t.Context(), shell(`pwd; echo "$ONLY$HOME"; echo failed >&2; exit 100`))
	if err != nil || exit != (ProgramExit{Code: 100, Output: "/\nthis\nfailed"}) {
		t.Errorf("Run() = %+v, %v", exit, err)
	}
	if _, err := (ExecRunner{}).Run(t.Context(), Program{Path: "/nowhere/pegasus"}); err == nil {
		t.Error("Run() of a missing program succeeded")
	}
	if !(ExecRunner{}).Exists("/bin/sh") || (ExecRunner{}).Exists("/nowhere/pegasus") || (ExecRunner{}).Exists("/") {
		t.Error("Exists() does not tell a program from the rest")
	}
}

func TestExecRunnerStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := (ExecRunner{}).Run(ctx, Program{Path: "/bin/sleep", Args: []string{"30"}}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Run() error = %v, want DeadlineExceeded", err)
	}
}

func TestOnlyTheEndOfTheOutputIsKept(t *testing.T) {
	exit, err := ExecRunner{}.Run(t.Context(), shell(`i=0; while [ $i -lt 3000 ]; do echo "line $i"; i=$((i+1)); done`))
	if lines := strings.Split(exit.Output, "\n"); err != nil || len(lines) != lineLimit || lines[lineLimit-1] != "line 2999" {
		t.Errorf("Run() = %q, %v", exit.Output, err)
	}
	drawn := "(Reading ... 5%\r(Reading ... 100%\r\n\x1b[1mE:\x1b[0m bad\xff\n\n"
	if got := lastLines(drawn); got != "(Reading ... 100%\n[1mE:[0m bad" {
		t.Errorf("lastLines() = %q", got)
	}
}
