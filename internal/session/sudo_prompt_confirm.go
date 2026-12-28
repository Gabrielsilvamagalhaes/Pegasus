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
	parentsMark   = "pegasus-parents:"
	// findTerminalQuestion finds the terminal of the session, beside the shell. The
	// login shell and this question have the same parent, the process of the
	// server that serves the connection, which has one shell. "command -p" leaves
	// the PATH of the user out.
	findTerminalQuestion = `exec 2>/dev/null; ` +
		`tty=$(command -p ps -A -o ppid= -o tty= | while read -r parent tty; do ` +
		`if [ "$parent" = "$PPID" ]; then case "$tty" in ("?"*) ;; (*) echo "$tty"; break ;; esac; fi; done); `
	// readerQuestion asks how that terminal is set, which programs are on it and
	// which processes of the server have a child. It looks twice: a sudo that asks
	// for nothing has no child either, for the moment before it starts one.
	//
	// It is a constant: nothing of the host or of the agent gets into it.
	readerQuestion = findTerminalQuestion +
		`look() { echo "` + settingsMark + `"; command -p stty -a < "/dev/$tty"; ` +
		`echo "` + processesMark + `"; command -p ps -ww -t "$tty" -o pid= -o pgid= -o tpgid= -o uid= -o comm= -o args=; ` +
		`echo "` + parentsMark + `"; command -p ps -A -o ppid=; }; ` +
		`look; command -p sleep 0.2 || command -p sleep 1; look`
	looksOfQuestion = 2
)

// sudoPrograms are the names of sudo as a process. sudoedit is not one: it reads
// files before it has a child, for as long as they take.
var sudoPrograms = []string{"sudo", "sudo-rs", "sudo.ws"}

// processID identifies a process of the server, as ps writes it.
type processID string

// findSudoReading returns the sudo that asks for the password on the terminal of
// the session, if it is certain that one does: it leads the foreground, has the
// rights of root, was not told to ask elsewhere, and the echo is off. It has no
// child, because one that has did authenticate already: that child could print the
// prompt and read the password. It fails closed: a server that cannot tell, as one
// without ps, leaves the password to the user.
//
// The answer comes from the account the agent works in. An agent that changed the
// startup files of the shell can forge it, and another program of the account can
// read the terminal at the same time as sudo (docs/adr/0001).
func (t *commandTerminal) findSudoReading(ctx context.Context) (reader processID, isFound bool) {
	ctx, cancel := context.WithTimeout(ctx, sudoConfirmLimit)
	defer cancel()
	answer, err := t.server.Exec(ctx, readerQuestion)
	if err != nil {
		slog.Warn("sudo_prompt_unconfirmed", "session_id", t.session, "error", err.Error())
		return "", false
	}
	return sudoInAnswer(answer)
}

// sudoInAnswer wants the same process in every look. Startup files may print
// something before the first.
func sudoInAnswer(answer string) (reader processID, isFound bool) {
	looks := strings.Split(answer, settingsMark)[1:]
	if len(looks) != looksOfQuestion {
		return "", false
	}
	for _, look := range looks {
		seen, isAsking := sudoInLook(look)
		if !isAsking || reader != "" && seen != reader {
			return "", false
		}
		reader = seen
	}
	return reader, true
}

func sudoInLook(look string) (reader processID, isAsking bool) {
	settings, rest, hasProcesses := strings.Cut(look, processesMark)
	processes, parents, hasParents := strings.Cut(rest, parentsMark)
	if !hasProcesses || !hasParents || !slices.Contains(settingWords(settings), "-echo") {
		return "", false
	}
	for process := range strings.Lines(processes) {
		if id, isAsking := leadingSudo(strings.Fields(process)); isAsking {
			return id, !slices.Contains(strings.Fields(parents), string(id))
		}
	}
	return "", false
}

// settingWords splits what stty says about a terminal.
func settingWords(settings string) []string {
	return strings.FieldsFunc(settings, func(char rune) bool { return strings.ContainsRune(" \t\r\n;", char) })
}

// leadingSudo reads the process, its group, the group in front of the terminal,
// the effective user, the name and the command line.
func leadingSudo(process []string) (id processID, isAsking bool) {
	if !isLeadingSudo(process) {
		return "", false
	}
	return processID(process[0]), !asksElsewhere(process[atCommandLine+1:])
}

// Where ps has the name and the command line of a process, see leadingSudo.
const atName, atCommandLine = 4, 5

func isLeadingSudo(process []string) bool {
	if len(process) <= atCommandLine {
		return false
	}
	isLeader := process[0] == process[1] && process[1] == process[2]
	return isLeader && process[3] == "0" && isSudoProgram(process[atName]) && isSudoProgram(process[atCommandLine])
}

func isSudoProgram(name string) bool { return slices.Contains(sudoPrograms, path.Base(name)) }

const (
	// Options of sudo that make it read the password from its input or from
	// another program, never ask, or start an editor.
	elsewhereOptions = "SAne"
	// valuedOptions take the rest of their word, or the next one.
	valuedOptions = "CDghpRrTtUu"
)

// asksElsewhere judges the command line of sudo after its name. ps does not tell
// where an argument ends, so a value with a space in it can pass for the command:
// once there was a value, or a variable for the command, every word counts.
func asksElsewhere(arguments []string) bool {
	for index, argument := range arguments {
		letters, isOption := strings.CutPrefix(argument, "-")
		switch {
		case isElsewhereOption(argument):
			return true
		case !isOption && !strings.Contains(argument, "="):
			return false
		case !isOption || strings.ContainsAny(letters, valuedOptions+"-"):
			return slices.ContainsFunc(arguments[index+1:], isElsewhereOption)
		}
	}
	return false
}

// isElsewhereOption also holds for the short forms of the long options that sudo
// takes: --stdin, --askpass, --non-interactive and --edit.
func isElsewhereOption(argument string) bool {
	if long, isLong := strings.CutPrefix(argument, "--"); isLong {
		return slices.ContainsFunc([]string{"st", "a", "n", "e"}, func(start string) bool { return strings.HasPrefix(long, start) })
	}
	letters, isOption := strings.CutPrefix(argument, "-")
	if at := strings.IndexAny(letters, valuedOptions); at >= 0 {
		letters = letters[:at]
	}
	return isOption && strings.ContainsAny(letters, elsewhereOptions)
}
