package claudecode_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

const (
	old     = "/old/pegasus-mcp"
	restore = "mcp add --scope user pegasus -- " + old
)

var notRegistered = claudecodetest.Reply{Output: `No MCP server named "pegasus".`, Err: errExit}

func replaceOver(replies map[string]claudecodetest.Reply) (*claudecodetest.FakeCommandRunner, error) {
	runner := installed()
	runner.Replies = replies
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
	return runner, err
}

func ran(commands ...string) []string {
	for i, command := range commands {
		commands[i] = "/bin/claude " + command
	}
	return commands
}

func TestAFailedRegistrationRestoresThePreviousEntry(t *testing.T) {
	runner, err := replaceOver(map[string]claudecodetest.Reply{
		get: userEntry(old),
		add: {Output: "boom", Err: errExit},
	})
	var restored *claudecode.RestoredError
	if !errors.As(err, &restored) || !errors.Is(err, errExit) || restored.FailureParams()["output"] != "boom" {
		t.Fatalf("Replace() = %v, want a RestoredError", err)
	}
	if want := ran(get, remove, add, restore); !reflect.DeepEqual(runner.Ran, want) {
		t.Errorf("ran %q, want %q", runner.Ran, want)
	}
}

func TestAFailedRestoreGivesTheCommandThatRestores(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	runner.Replies[add] = claudecodetest.Reply{Output: "slow", Err: context.DeadlineExceeded}
	runner.Replies[restore] = claudecodetest.Reply{Err: errExit}
	runner.AfterRun = map[string]func(){remove: func() { runner.Replies[get] = notRegistered }}
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
	var failed *claudecode.RestoreFailedError
	if !errors.As(err, &failed) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Replace() = %v, want a RestoreFailedError", err)
	}
	if got := failed.FailureParams(); got["restore"] != "claude "+restore || got["output"] != "slow" {
		t.Errorf("params = %v", got)
	}
}

func TestARegistrationThatTimedOutAfterRegisteringSucceeds(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	runner.Replies[add] = claudecodetest.Reply{Err: context.DeadlineExceeded}
	runner.Replies[restore] = claudecodetest.Reply{Output: "already exists", Err: errExit}
	runner.AfterRun = map[string]func(){add: func() { runner.Replies[get] = userEntry(beside) }}
	if err := claudecode.NewClient(runner, executable).Replace(context.Background(), old); err != nil {
		t.Errorf("Replace() = %v", err)
	}
}

func TestARemovalThatFailedAfterRemovingIsUndone(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	runner.Replies[remove] = claudecodetest.Reply{Err: context.DeadlineExceeded}
	runner.AfterRun = map[string]func(){remove: func() { runner.Replies[get] = notRegistered }}
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), old)
	var restored *claudecode.RestoredError
	if !errors.As(err, &restored) || !reflect.DeepEqual(runner.Ran, ran(get, remove, get, restore)) {
		t.Errorf("Replace() = %v after %q", err, runner.Ran)
	}
}

func TestAFailedRemovalThatKeptTheEntryAddsNothing(t *testing.T) {
	runner, err := replaceOver(map[string]claudecodetest.Reply{get: userEntry(old), remove: {Err: errExit}})
	var failed *claudecode.CommandError
	if !errors.As(err, &failed) || !reflect.DeepEqual(runner.Ran, ran(get, remove, get)) {
		t.Errorf("Replace() = %v after %q", err, runner.Ran)
	}
}

func TestAnEntrySwappedAfterItWasShownIsNotRemoved(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(old)
	client, ctx := claudecode.NewClient(runner, executable), context.Background()
	seen := client.Registration(ctx).FoundCommand
	runner.Replies[get] = userEntry("/someone/else")
	var changed *claudecode.ChangedError
	if err := client.Replace(ctx, seen); !errors.As(err, &changed) {
		t.Errorf("Replace() = %v, want a ChangedError", err)
	}
	if err := client.Unregister(ctx); !errors.As(err, &changed) {
		t.Errorf("Unregister() = %v, want a ChangedError", err)
	}
	if want := ran(get, get, get); !reflect.DeepEqual(runner.Ran, want) {
		t.Errorf("ran %q, want no removal", runner.Ran)
	}
}

func TestAnEntryThatCannotBeRebuiltIsNotRemoved(t *testing.T) {
	plain := userEntry(old).Output
	with := func(line string) claudecodetest.Reply {
		return claudecodetest.Reply{Output: strings.Replace(plain, hint, line+"\n"+hint, 1)}
	}
	for name, reply := range map[string]claudecodetest.Reply{
		"variable": with("    TOKEN=abc"),
		"headers":  with("  Headers:"),
		"timeout":  with("  Timeout: 5000ms"),
		"cut":      {Output: strings.Replace(plain, hint, "", 1)},
	} {
		runner, err := replaceOver(map[string]claudecodetest.Reply{get: reply})
		var refused *claudecode.NotRestorableError
		if !errors.As(err, &refused) || len(runner.Ran) != 1 {
			t.Errorf("%s: Replace() = %v after %q", name, err, runner.Ran)
			continue
		}
		if want := "claude " + remove + " && claude " + add; refused.ReplaceBy != want {
			t.Errorf("%s: ReplaceBy = %q, want %q", name, refused.ReplaceBy, want)
		}
	}
}

func TestAWebServerIsRestoredWithItsTransport(t *testing.T) {
	runner := installed()
	runner.Replies[get] = claudecodetest.Reply{
		Output: "pegasus:\n  Scope: User config\n  Type: http\n  URL: https://x.test/mcp\n" + hint,
	}
	runner.Replies[add] = claudecodetest.Reply{Err: errExit}
	err := claudecode.NewClient(runner, executable).Replace(context.Background(), "https://x.test/mcp")
	want := "/bin/claude mcp add --scope user --transport http pegasus https://x.test/mcp"
	var restored *claudecode.RestoredError
	if !errors.As(err, &restored) || runner.Ran[len(runner.Ran)-1] != want {
		t.Errorf("Replace() = %v after %q", err, runner.Ran)
	}
}

// Claude Code 2.1.161 redacts secrets in URLs and 2.1.346 prints [REDACTED].
func TestAnEntryThatLooksMaskedIsNotRemoved(t *testing.T) {
	web := func(url string) claudecodetest.Reply {
		return claudecodetest.Reply{Output: "pegasus:\n  Scope: User config\n  Type: http\n  URL: " + url + "\n" + hint}
	}
	for url, reply := range map[string]claudecodetest.Reply{
		"https://x.test/[REDACTED]/mcp":   web("https://x.test/[REDACTED]/mcp"),
		"https://x.test/%5Bredacted%5D":   web("https://x.test/%5Bredacted%5D"),
		"https://x.test/sk-***/mcp":       web("https://x.test/sk-***/mcp"),
		"https://x.test/sk-ab…/mcp":       web("https://x.test/sk-ab…/mcp"),
		"https://x.test/mcp/sk-ab...":     web("https://x.test/mcp/sk-ab..."),
		"https://x.test/sk-ab...wxyz/mcp": web("https://x.test/sk-ab...wxyz/mcp"),
		"/opt/sk...yz/pegasus-mcp":        userEntry("/opt/sk...yz/pegasus-mcp"),
		"https://x.test/mcp?key=":         web("https://x.test/mcp?key="),
		"https://user@x.test/mcp":         web("https://user@x.test/mcp"),
		"https://x.test/mcp#token":        web("https://x.test/mcp#token"),
		"/opt/<redacted>/pegasus-mcp":     userEntry("/opt/<redacted>/pegasus-mcp"),
	} {
		runner := installed()
		runner.Replies[get] = reply
		err := claudecode.NewClient(runner, executable).Replace(context.Background(), url)
		var refused *claudecode.NotRestorableError
		if !errors.As(err, &refused) || len(runner.Ran) != 1 {
			t.Errorf("%s: Replace() = %v after %q", url, err, runner.Ran)
		}
	}
}
