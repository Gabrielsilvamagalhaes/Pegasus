//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// Issue #19, f47: what the integration does to IFS, which the user or a command
// may have set to anything.

const showIFS = `printf '[%s]' "${IFS-none}"`

func TestRunCommandGivesIFSBack(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		for set, want := range map[string]string{
			"IFS=:": "[:]", "IFS=abcdefghijklmnopqrstuvwxyz": "[abcdefghijklmnopqrstuvwxyz]",
			"IFS=": "[]", "unset IFS": "[none]",
		} {
			desk.expectRun(t, set, "", 0)
			desk.expectRun(t, showIFS, want, 0)
			desk.expectRun(t, "  true  ", "", 0)
			desk.expectRun(t, showIFS, want, 0)
		}
		desk.press(t, showIFS+"\r")
		desk.expect(t, "\n[none]")
	})
}

// The loader reads and runs the script before anything else can help it.
func TestRunCommandLoadsWithAnyIFSOfAStartupFile(t *testing.T) {
	server := Start(t.Context(), t)
	for _, user := range []string{PasswordUser, ZshUser} {
		for name, tc := range map[string]struct{ line, want string }{
			"letters":             {"IFS=abcdefghijklmnopqrstuvwxyz", "[abcdefghijklmnopqrstuvwxyz]"},
			"unset":               {"unset IFS", "[none]"},
			"read-only":           {"readonly IFS", "[ \t\n"},
			"read-only colon":     {"IFS=:; readonly IFS", "[:]"},
			"read-only, is unset": {"unset IFS; readonly IFS 2>/dev/null", "[none]"},
		} {
			t.Run(user+", "+name, func(t *testing.T) {
				if user == ZshUser {
					tc.line = "setopt sh_word_split; " + tc.line
				}
				configure(t, server, user, tc.line)
				desk := login(t, server, user)
				if output := desk.run(t, showIFS); output.Status != mcp.StatusCompleted || !strings.HasPrefix(output.Output, tc.want) {
					t.Errorf("run_command = %+v, want IFS to be %q", output, tc.want)
				}
				desk.expectRun(t, "echo one two; (exit 3)", "one two", 3)
				desk.expectNoTrace(t)
			})
		}
	}
}

func TestRunCommandSurvivesAReadOnlyIFS(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "readonly IFS", "", 0)
		desk.expectRun(t, "(exit 7)", "", 7)
		desk.expectRun(t, `echo "$?  two  blanks "`, "7  two  blanks ", 0)
		long := "echo '" + strings.Repeat(" x", 2000) + " '"
		desk.expectRun(t, long, strings.Repeat(" x", 2000)+" ", 0)
		desk.enter(t, "echo mine $((6*7))")
		desk.expect(t, "mine 42")
	})
}

// Such an IFS cuts the line that runs a command, and nothing can change it back.
func TestRunCommandRunsNothingWhenItCannotRunItWhole(t *testing.T) {
	server := Start(t.Context(), t)
	desk := login(t, server, PasswordUser)
	desk.expectRun(t, "IFS=eo; readonly IFS", "", 0)
	for range 2 {
		failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "touch /tmp/cut"}, &mcp.RunCommandOutput{})
		if !strings.Contains(failure, "outcome is unknown") {
			t.Errorf("run_command = %q, want it to admit that it does not know", failure)
		}
	}
	if found := server.Exec(t.Context(), t, "sh", "-c", "ls /tmp | grep cut || true"); found != "" {
		t.Errorf("the command ran and made %q", found)
	}
	desk.enter(t, "echo mine $((6*7))")
	desk.expect(t, "mine 42")
	desk.expectNoTrace(t)
}

func TestRunCommandKeepsTheLastExitCodeForTheNext(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "(exit 5)", "", 5)
		desk.expectRun(t, "echo $?", "5", 0)
		desk.expectRun(t, "echo $?", "0", 0)
	})
}

// Ctrl+C can end __pegasus_restore after any of its lines. As long as
// __pegasus_held is set, __pegasus_end gives IFS back, so it has to go last.
func TestRunCommandForgetsIFSOnlyOnceItIsBack(t *testing.T) {
	source, err := os.ReadFile("../../internal/session/shell_integration.sh")
	check(t, err)
	server := Start(t.Context(), t)
	script := strings.NewReplacer("@KEY@", "key", "@SUDO@", "sudo").Replace(string(source))
	test := script + `
IFS=xyz
__pegasus_receive <<'E' >/dev/null
id
4
true
.
E
echo "held [$IFS]"
unset() { [ "$1" != __pegasus_held ] || echo "forgotten [$IFS]"; builtin unset "$@"; }
__pegasus_restore
echo "given back [$IFS]"`
	for shell, flag := range map[string]string{"bash": "--norc", "zsh": "-f"} {
		want := "held []\nforgotten [xyz]\ngiven back [xyz]"
		if got := server.Exec(t.Context(), t, shell, flag, "-c", test); !strings.HasSuffix(got, want) {
			t.Errorf("%s: %q, want %q", shell, got, want)
		}
	}
}

// zshHistoryKeys turns the option on for the line of the loader.
func TestRunCommandGivesTheHistoryOptionOfZshBack(t *testing.T) {
	server := Start(t.Context(), t)
	for line, want := range map[string]string{"unsetopt histignorespace": "off", "setopt histignorespace": "on"} {
		configure(t, server, ZshUser, line)
		desk := login(t, server, ZshUser)
		desk.expectRun(t, "echo ${options[histignorespace]}", want, 0)
	}
}
