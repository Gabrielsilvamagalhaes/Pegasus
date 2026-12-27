//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// configure replaces the startup file of the interactive shell of user.
func configure(t *testing.T, server *Server, user string, lines ...string) {
	t.Helper()
	file := map[string]string{PasswordUser: ".bashrc", ZshUser: ".zshrc"}[user]
	content := strings.Join(append([]string{"PS1='ready$ '"}, lines...), "\n")
	server.Exec(t.Context(), t, "sh", "-c", `printf '%s\n' "$1" > "$2"`, "sh", content, "/home/"+user+"/"+file)
}

// expectNoTrace checks that nothing Pegasus types for itself is on screen.
func (d *commandDesk) expectNoTrace(t *testing.T) {
	t.Helper()
	screen := d.observer.Output()
	for _, trace := range []string{"pegasus", "]133;", "builtin", "histignorespace", "SUDO"} {
		if strings.Contains(screen, trace) {
			t.Errorf("the user sees %q in %q", trace, screen)
		}
	}
}

func (d *commandDesk) expectNoIntegration(t *testing.T) {
	t.Helper()
	d.handBack(t)
	failure := d.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: d.id, Command: "ls"}, &mcp.RunCommandOutput{})
	if !strings.Contains(failure, "cannot follow commands in this session") {
		t.Errorf("run_command = %q, want it to say that the session cannot run commands", failure)
	}
}

func TestRunCommandNeverAnswersAQuestionOfAStartupFile(t *testing.T) {
	server := Start(t.Context(), t)
	for name, tc := range map[string]struct{ user, line, question string }{
		"bash, looks like a prompt": {PasswordUser, `read -p "Delete old logs> " a; echo "got [$a]"`, "Delete old logs> "},
		"bash, hidden":              {PasswordUser, `read -s -p "Vault token # " a; echo "got [$a]"`, "Vault token # "},
		"bash, menu":                {PasswordUser, `PS3='pick $ '; select a in no yes; do echo "got [$REPLY]"; break; done`, "pick $ "},
		"zsh":                       {ZshUser, `read "a?Vault token % "; echo "got [$a]"`, "Vault token % "},
	} {
		t.Run(name, func(t *testing.T) {
			configure(t, server, tc.user, tc.line)
			desk := login(t, server, tc.user)
			desk.expect(t, tc.question)
			time.Sleep(2 * time.Second)
			desk.enter(t, "7")
			desk.expect(t, "got [7]")
			desk.enter(t, "echo $((6*7))")
			desk.expect(t, "42")
			desk.expectNoTrace(t)
			desk.expectNoIntegration(t)
		})
	}
}

func TestRunCommandLeavesAShellThatDoesNotSayWhenItReads(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "sh", "-c", "echo 'set enable-bracketed-paste off' > /home/"+PasswordUser+"/.inputrc")
	configure(t, server, PasswordUser)
	desk := login(t, server, PasswordUser)
	desk.expect(t, "ready$ ")
	time.Sleep(2 * time.Second)
	desk.expectNoIntegration(t)
	desk.enter(t, "echo $((6*7))")
	desk.expect(t, "42")
	desk.expectNoTrace(t)
}

// The keys go in while Pegasus loads the integration, which these shells do not
// take, or right after it gave up.
func TestRunCommandHoldsTheKeysOfTheUserOnlyBriefly(t *testing.T) {
	server := Start(t.Context(), t)
	for name, tc := range map[string]struct{ user, line string }{
		"bash, readonly":    {PasswordUser, "readonly PROMPT_COMMAND"},
		"bash, other shell": {PasswordUser, "PS1='ready$ ' exec dash"},
		"zsh, readonly":     {ZshUser, "typeset -ga precmd_functions; readonly precmd_functions"},
		"zsh, other shell":  {ZshUser, "PS1='ready$ ' exec dash"},
	} {
		t.Run(name, func(t *testing.T) {
			configure(t, server, tc.user, tc.line)
			desk := login(t, server, tc.user)
			desk.expect(t, "ready$ ")
			time.Sleep(150 * time.Millisecond)
			typed := time.Now()
			desk.enter(t, "echo $((6*7))")
			desk.expect(t, "42")
			if took := time.Since(typed); took > 3*time.Second {
				t.Errorf("the keys of the user were held for %s, want about 2s at most", took)
			}
			desk.enter(t, "echo $((7*7))")
			desk.expect(t, "49")
			desk.expectNoTrace(t)
			desk.expectNoIntegration(t)
		})
	}
}

// A shell or a question of the startup files with a line editor of its own
// cannot be told from the login shell. This is what then happens.
func TestRunCommandMeetsAnotherLineEditorInAStartupFile(t *testing.T) {
	server := Start(t.Context(), t)
	configure(t, server, PasswordUser, `[ -n "$NESTED" ] || { NESTED=1 bash; echo outer; }`)
	nested := login(t, server, PasswordUser)
	nested.expectRun(t, `echo "nested $NESTED"`, "nested 1", 0)
	nested.expectNoTrace(t)

	configure(t, server, PasswordUser, `read -e -p "Name: " a; echo "asked once"`)
	asked := login(t, server, PasswordUser)
	asked.expect(t, "asked once")
	asked.enter(t, "echo $((6*7))")
	asked.expect(t, "42")
	asked.expectNoTrace(t)
	asked.expectNoIntegration(t)
}

func TestRunCommandLeavesNestedShellsQuiet(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		configure(t, server, user, "export PROMPT_COMMAND=true")
		desk := login(t, server, user)
		desk.expectRun(t, "export PROMPT_COMMAND; echo $((6*7))", "42", 0)
		for _, shell := range []string{"bash --norc", "zsh -f"} {
			desk.enter(t, shell)
			desk.enter(t, "(exit 3)")
			desk.enter(t, `echo "nested $((40+2)) $SUDO_PROMPT"`)
			desk.expect(t, "nested 42 [pegasus sudo ")
			desk.enter(t, "exit")
		}
		for _, noise := range []string{"not found", "__pegasus"} {
			if screen := desk.observer.Output(); strings.Contains(screen, noise) {
				t.Errorf("the user sees %q in %q", noise, screen)
			}
		}
	})
}

// A nested shell whose prompt shows the last exit code must keep showing it.
func TestRunCommandKeepsTheExitCodeForTheHooksOfNestedShells(t *testing.T) {
	server := Start(t.Context(), t)
	configure(t, server, PasswordUser, `export PROMPT_COMMAND='echo "code=$?"'`)
	desk := login(t, server, PasswordUser)
	desk.expectRun(t, "echo $((6*7))", "42", 0)
	desk.enter(t, "bash --norc")
	desk.enter(t, "(exit 5)")
	desk.expect(t, "code=5")
}

func TestRunCommandSurvivesHostileSettings(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "IFS=0123456789; (exit 7)", "", 7)
		desk.expectRun(t, "echo one; (exit 120)", "one", 120)
		if user == ZshUser {
			desk.expectRun(t, "setopt sh_word_split ksh_arrays glob_subst no_unset; (exit 11)", "", 11)
			desk.expectRun(t, "echo two; (exit 12)", "two", 12)
		}
		desk.expectRun(t, "unset IFS; set -a; made=1", "", 0)
		desk.expectRun(t, "env | grep -c '^made'; env | grep pegasus | grep -v SUDO_PROMPT", "1", 1)
	})
}

// A payload that lost or gained bytes on its way must not run: it is not what
// the user approved. This runs the function of the script by itself.
func TestRunCommandRefusesAPayloadThatIsNotWhole(t *testing.T) {
	source, err := os.ReadFile("../../internal/session/shell_integration.sh")
	check(t, err)
	server := Start(t.Context(), t)
	script := strings.NewReplacer("@KEY@", "key", "@SUDO@", "sudo").Replace(string(source))
	for shell, flag := range map[string]string{"bash": "--norc", "zsh": "-f"} {
		for size, want := range map[string]string{"9": "run [id] [echo x hi]", "8": "run [] []", "10": "run [] []", "": "run [] []"} {
			test := script + "\n__pegasus_receive <<'E' >/dev/null\nid\n" + size + "\necho x hi\n.\nE\n" +
				`echo "run [$__pegasus_id] [$__pegasus_command]"`
			if got := server.Exec(t.Context(), t, shell, flag, "-c", test); !strings.HasSuffix(got, want) {
				t.Errorf("%s with the size %q: %q, want %q", shell, size, got, want)
			}
		}
	}
}

// A question that takes only some characters leaves the rest of what Pegasus
// typed to the shell, which must refuse it as a whole.
func TestRunCommandLoaderCutShortRunsNothing(t *testing.T) {
	server := Start(t.Context(), t)
	for _, taken := range []string{"2", "3", "30", "60", "90", "150"} {
		t.Run(taken, func(t *testing.T) {
			configure(t, server, PasswordUser, `read -e -n `+taken+` -p "Name: " a; echo; echo "asked once"`)
			desk := login(t, server, PasswordUser)
			desk.expect(t, "asked once")
			desk.enter(t, "echo $((6*7))")
			desk.enter(t, "echo $((7*7))")
			desk.expect(t, "42\r\n")
			desk.expect(t, "49\r\n")
			if screen := desk.observer.Output(); strings.Contains(screen, "not found") || strings.Contains(screen, "syntax error") {
				t.Errorf("the user sees what became of the loader: %q", screen)
			}
			desk.expectNoTrace(t)
			desk.expectNoIntegration(t)
		})
	}
}

// Every way to cut the two lines Pegasus has a shell run, tried in the shell. A
// line that is not whole must be an error, and not wait for the rest either.
func TestRunCommandLinesAreRefusedWhereverTheyAreCut(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "install", "-m", "666", "/dev/null", "/srv/lines")
	configure(t, server, PasswordUser, `read -r -e -p "Name: " a; printf '%s\n' "$a" > /srv/lines; echo "asked once"`)
	login(t, server, PasswordUser).expect(t, "asked once")
	desk := login(t, server, SudoUser)
	desk.expectRun(t, `printf '%s\n' "$__pegasus_line" >> /srv/lines`, "", 0)
	const cutEverywhere = `
while IFS= read -r line; do
  [ "${#line}" -gt 40 ] || { echo "short line: $line"; exit; }
  cut=2 # after the space and the brace, or later
  while [ "$cut" -lt "${#line}" ]; do
    rest=$(printf %s "$line" | tail -c +$((cut + 1)))
    said=$("$@" -c " $rest" 2>&1 </dev/null)
    case $said in *"unexpected token"*|*"parse error near"*) ;; *) echo "cut $cut: $rest: $said" ;; esac
    case $said in *"$(printf '\033')"*|*"not found"*) echo "cut $cut ran: $said" ;; esac
    cut=$((cut + 1))
  done
done < /srv/lines; wc -l < /srv/lines`
	for _, shell := range [][]string{{"bash", "--norc"}, {"zsh", "-f"}} {
		got := server.Exec(t.Context(), t, append([]string{"bash", "-c", cutEverywhere, "bash"}, shell...)...)
		if got != "2" {
			t.Errorf("%s: %.1500s", shell[0], got)
		}
	}
}
