//go:build integration

package integration

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// marksAfter does something at the prompt and returns the marks that came with it, up
// to the next prompt.
func (d *commandDesk) marksAfter(t *testing.T, act func()) []session.Mark {
	t.Helper()
	// The result of a command comes before the prompt after it.
	before := len(d.marksUpToPrompt(t, 0))
	act()
	return d.marksUpToPrompt(t, before)
}

func (d *commandDesk) marksUpToPrompt(t *testing.T, before int) []session.Mark {
	t.Helper()
	return d.marksUpTo(t, session.MarkPrompt, before)
}

func (d *commandDesk) marksUpTo(t *testing.T, last session.MarkKind, before int) []session.Mark {
	t.Helper()
	marks := []session.Mark{}
	check(t, WaitFor(t.Context(), "the mark "+string(last), func(context.Context) error {
		marks = d.observer.Marks()[before:]
		if len(marks) == 0 || marks[len(marks)-1].Kind != last {
			return fmt.Errorf("got marks %+v", marks)
		}
		return nil
	}))
	return marks
}

// expectFirstRun returns once the prompt after the command is drawn too. The result of
// the command can come before its marks, and marksAfter would then take them for marks
// of what it does.
func (d *commandDesk) expectFirstRun(t *testing.T, command, want string) {
	t.Helper()
	d.expectRun(t, command, want, 0)
	d.marksUpToPrompt(t, len(d.marksUpToFirst(t, session.MarkCommandEnded)))
}

// marksUpToFirst returns the marks up to the first of a kind, whatever came after it.
func (d *commandDesk) marksUpToFirst(t *testing.T, kind session.MarkKind) []session.Mark {
	t.Helper()
	marks := []session.Mark{}
	check(t, WaitFor(t.Context(), "the first mark "+string(kind), func(context.Context) error {
		all := d.observer.Marks()
		end := slices.IndexFunc(all, func(mark session.Mark) bool { return mark.Kind == kind })
		if end < 0 {
			return fmt.Errorf("got marks %+v", all)
		}
		marks = all[:end+1]
		return nil
	}))
	return marks
}

func (d *commandDesk) expectMarks(t *testing.T, what string, marks []session.Mark, want ...string) {
	t.Helper()
	got := []string{}
	for _, mark := range marks {
		got = append(got, fmt.Sprintf("%s %d %s", mark.Kind, mark.ExitCode, mark.Directory))
	}
	if !slices.Equal(got, want) {
		t.Errorf("marks of %q = %q, want %q", what, got, want)
	}
}

func TestMarksTellHowEveryLineEnds(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectFirstRun(t, "cd /tmp", "")
		for line, exitCode := range map[string]int{"true": 0, "false": 1, "(exit 130)": 130, "no-such-program": 127, "ls /missing | cat": 0} {
			marks := desk.marksAfter(t, func() { desk.press(t, line+"\r") })
			desk.expectMarks(t, line, marks, "line_started 0 ", fmt.Sprintf("prompt %d /tmp", exitCode))
		}
		marks := desk.marksAfter(t, func() {
			desk.press(t, "sleep 60\r")
			desk.marksUpTo(t, session.MarkLineStarted, 0)
			// The mark comes before the program, and a Ctrl+C between the two stops nothing.
			check(t, WaitFor(t.Context(), "sleep to run", func(ctx context.Context) error {
				_, err := docker(ctx, "exec", server.container, "pgrep", "--exact", "--euid", user, "sleep")
				return err
			}))
			desk.press(t, "\x03")
		})
		desk.expectMarks(t, "Ctrl+C at a command", marks, "line_started 0 ", "prompt 130 /tmp")
		for _, keys := range []string{"\r", "\x03", "half a line\x03"} {
			// The mark comes before the shell reads, and a Ctrl+C in between shows no new prompt.
			desk.awaitLineEditor(t)
			if marks := desk.marksAfter(t, func() { desk.press(t, keys) }); len(marks) != 1 {
				t.Errorf("marks of %q = %+v, want the prompt alone", keys, marks)
			}
		}
		desk.handBack(t)
		marks = desk.marksAfter(t, func() { desk.expectRun(t, "cd /; sh -c 'exit 4'", "", 4) })
		desk.expectMarks(t, "a command of the agent", marks, "command_started 0 ", "command_ended 4 ", "prompt 4 /")
	})
}

// Whoever can make a directory on the server chooses the bytes of its name.
func TestMarksCarryAnyNameOfADirectory(t *testing.T) {
	names := map[string]string{
		"/tmp/marks/spaces and \"quotes\" 'q'":                "",
		"/tmp/marks/é漢🐎":                                      "",
		"/tmp/marks/a;exit=7;dir=%2Fevil;aid=x":               "",
		"/tmp/marks/$(touch /tmp/ran)`touch /tmp/ran`*?[]\\~": "",
		"/tmp/marks/a\x1b]133;A;1;exit=9;dir=/evil\x07\n\x7f": "/tmp/marks/a\uFFFD]133;A;1;exit=9;dir=/evil\uFFFD\uFFFD\uFFFD",
		"/tmp/marks/\xff\xc3":                                 "/tmp/marks/\uFFFD\uFFFD",
		"/tmp/marks/" + strings.Repeat("é", 120):              "",
	}
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		configure(t, server, user, "export LC_ALL=C.UTF-8", "cd /tmp")
		desk := login(t, server, user)
		desk.expectFirstRun(t, "echo ready", "ready")
		for name, shown := range names {
			server.Exec(t.Context(), t, "mkdir", "-p", name)
			server.Exec(t.Context(), t, "ln", "-sfn", name, "/tmp/next")
			if shown == "" {
				shown = name
			}
			marks := desk.marksAfter(t, func() { desk.press(t, "cd -P /tmp/next\r") })
			desk.expectMarks(t, "cd "+name, marks, "line_started 0 ", "prompt 0 "+shown)
		}
		desk.handBack(t)
		desk.expectRun(t, "x=é; echo ${#x}; ls /tmp/ran 2>/dev/null; echo none", "1\nnone", 0)
		if screen := desk.observer.Output(); strings.Contains(screen, "exit=0") {
			t.Errorf("screen = %q, want nothing of the marker", screen)
		}
	})
}

// The hooks of the user run after the one of Pegasus and see the exit code of the line.
func TestMarksLeaveTheExitCodeToTheHooksOfTheUser(t *testing.T) {
	hooks := map[string]string{PasswordUser: `PROMPT_COMMAND='PS1="after $?> "'`, ZshUser: `precmd() { PS1="after $?> " }`}
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		configure(t, server, user, hooks[user])
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		desk.press(t, "mkdir -p '/tmp/é é' && cd '/tmp/é é' && (exit 42)\r")
		desk.expect(t, "after 42> ")
	})
}

// Settings of the user that the encoding of a directory meets. None may cost the
// marker, which is also what says that the prompt is clean.
func TestMarksSurviveTheSettingsOfTheUser(t *testing.T) {
	settings := map[string][]string{
		PasswordUser: {"readonly LC_ALL=C.UTF-8", "set -u", "set -f", "set -a", "shopt -s nocasematch extglob", "IFS=0123%", "readonly dir=1 char=2 path=3"},
		ZshUser:      {"typeset -r LC_ALL=C.UTF-8", "setopt ksh_arrays sh_word_split", "setopt nounset no_multibyte", "IFS=0123%", "typeset -r dir=1 char=2"},
	}
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for _, setting := range settings[user] {
			t.Run(setting, func(t *testing.T) {
				configure(t, server, user, setting)
				desk := login(t, server, user)
				desk.expectFirstRun(t, "mkdir -p '/tmp/é 1' && cd '/tmp/é 1'", "")
				marks := desk.marksAfter(t, func() { desk.press(t, "false\r") })
				want := "prompt 1 /tmp/é 1"
				if strings.HasPrefix(setting, "readonly LC_ALL") {
					want = "prompt 1 "
				}
				desk.expectMarks(t, setting, marks, "line_started 0 ", want)
				desk.handBack(t)
				desk.expectRun(t, "echo still", "still", 0)
			})
		}
	})
}
