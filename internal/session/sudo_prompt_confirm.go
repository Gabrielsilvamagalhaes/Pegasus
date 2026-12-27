package session

import (
	"context"
	"log/slog"
	"path"
	"slices"
	"strings"
	"time"
)

const (
	// sudoConfirmLimit is far more than the answer takes, and sudo waits for
	// minutes.
	sudoConfirmLimit = 5 * time.Second

	settingsMark  = "pegasus-settings:"
	processesMark = "pegasus-processes:"
	// readerQuestion asks, beside the shell, how the terminal of the session is
	// set and which programs are on it. The login shell and this question have the
	// same parent, the process of the server that serves the connection, which has
	// one shell. "command -p" leaves the PATH of the user out.
	readerQuestion = `exec 2>/dev/null; ` +
		`tty=$(command -p ps -A -o ppid= -o tty= | while read -r parent tty; do ` +
		`case "$parent $tty" in "$PPID ?"*) case "$tty" in "?"*) ;; *) echo "$tty"; break ;; esac ;; esac; done); ` +
		`echo "` + settingsMark + `"; command -p stty -a < "/dev/$tty"; ` +
		`echo "` + processesMark + `"; command -p ps -t "$tty" -o stat= -o uid= -o comm=`
)

// sudoPrograms are the names of sudo as a process.
var sudoPrograms = []string{"sudo", "sudoedit", "sudo-rs", "sudo.ws"}

// isSudoReading reports whether sudo itself, with the rights of root, is in front
// on the terminal of the session, and the echo is off. A program of the user that
// prints the prompt does not have those rights. It fails closed: a server that
// cannot tell, as one without ps, leaves the password to the user.
//
// The answer comes from the account the agent works in. An agent that changed the
// startup files of the shell can forge it, and another program of the same line
// can read the terminal at the same time as sudo (docs/adr/0001).
func (t *commandTerminal) isSudoReading(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, sudoConfirmLimit)
	defer cancel()
	answer, err := t.server.Exec(ctx, readerQuestion)
	if err != nil {
		slog.Warn("sudo_prompt_unconfirmed", "session_id", t.session, "error", err.Error())
		return false
	}
	return saysSudoReads(answer)
}

func saysSudoReads(answer string) bool {
	_, about, hasSettings := strings.Cut(answer, settingsMark)
	settings, processes, hasProcesses := strings.Cut(about, processesMark)
	if !hasSettings || !hasProcesses {
		return false
	}
	words := strings.FieldsFunc(settings, func(char rune) bool { return strings.ContainsRune(" \t\r\n;", char) })
	return slices.Contains(words, "-echo") && slices.ContainsFunc(strings.Split(processes, "\n"), isSudoInFront)
}

// isSudoInFront reads the state, the effective user and the name of a process.
// The plus sign is for the foreground of the terminal.
func isSudoInFront(process string) bool {
	fields := strings.Fields(process)
	return len(fields) == 3 && strings.Contains(fields[0], "+") && fields[1] == "0" &&
		slices.Contains(sudoPrograms, path.Base(fields[2]))
}
