package session

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

//go:embed shell_integration.sh
var integrationSource string

//go:embed shell_integration_undo.sh
var undoSource string

// loginShell is the shell a server starts for the user.
type loginShell string

// The shells with integration.
const (
	bashShell loginShell = "bash"
	zshShell  loginShell = "zsh"
)

const (
	// loginShellQuestion prints a mark first, because the startup files of the
	// user may print something too.
	loginShellQuestion = `echo "pegasus-shell:$SHELL"`
	loginShellMark     = "pegasus-shell:"
	loginShellLimit    = 10 * time.Second

	// loaderLine is the only thing Pegasus types in sight of the line editor
	// when a session opens. The script that follows its marker is read by it
	// and not typed, so it is in no history. The space in front keeps the line
	// itself out of the history of shells set up for that; the script and
	// zshHistoryKeys take care of the others.
	// Its marker carries an ID, so that no other output gets the script.
	//
	// It is one compound command, so that a shell that gets only the end of it,
	// after a question of a startup file took the start, refuses it whole. It
	// has no quotes, because a cut between two would leave one open. loaderCall
	// has them, and stays in one piece because IFS is empty.
	//
	// IFS may be read-only (f47), and then every assignment to it ends the line,
	// so it is tried in a subshell. The usual value of IFS leaves loaderCall as
	// it is too: eval joins the pieces again. What read drops around the script
	// is only blanks.
	loaderLine = ` { builtin printf \\033]133\;R\;aid=@LOAD@\\007; builtin read -r __pegasus_part; ` +
		`builtin read -r -d , __pegasus_script; builtin read -r __pegasus_rest; ` +
		`__pegasus_ifs=${IFS-unset}; (IFS=) 2>/dev/null && IFS=; builtin eval $__pegasus_part; }` + "\r"
	loaderCall = `if test "$__pegasus_ifs" = unset; then (unset IFS) 2>/dev/null && unset IFS; ` +
		`else (IFS=) 2>/dev/null && IFS=$__pegasus_ifs; fi; builtin eval "$__pegasus_script"` + "\n"

	// scriptEnd is the line after the script, which holds no other comma.
	scriptEnd = ",__pegasus_script_ends"

	// zshHistoryKeys makes zsh ignore lines that start with a space before it
	// reads loaderLine: it decides that before it runs the line, when no script
	// could change it anymore. Tab expands the word, which sets the option, and
	// Ctrl+U clears the line. The script restores the option.
	zshHistoryKeys = `${__pegasus_space:=${options[histignorespace]}}${options[histignorespace]::=on}` + "\t\x15"

	// triggerKeys is what shell_integration.sh binds to its command line.
	triggerKeys = "\x18\x1f"
	// interruptKey is Ctrl+C.
	interruptKey = "\x03"
	// abortPayload makes a shell that waits for a command read an empty one.
	abortPayload = "\n0\n.\n"
	// maxPayloadLine stays well under what a terminal line can hold.
	maxPayloadLine = 1000
	// maxDirectoryLine leaves room for the rest of its line in the 4095 bytes that a
	// terminal line holds.
	maxDirectoryLine = 3500
)

// loader returns the keys that make a shell wait for the integration script,
// which it asks for with a marker that carries id.
func loader(shell loginShell, id string) string {
	line := strings.Replace(loaderLine, "@LOAD@", id, 1)
	if shell == zshShell {
		return zshHistoryKeys + line
	}
	return line
}

// integrationScript returns the script for one session, with its end mark. The shell
// goes to directory, which may be empty.
func integrationScript(key, sudoPrompt, directory string) string {
	script := typedScript(integrationSource + undoSource)
	return strings.NewReplacer(
		"@KEY@", key, "@SUDO@", sudoPrompt, "@DIRECTORY@", encodedDirectory(directory),
	).Replace(script)
}

// encodedDirectory returns a directory for printf %b, without the comma that would end
// the script. It is empty for one that is not absolute, which the variables of the user
// could turn into another, and for one too long for a line of the terminal.
func encodedDirectory(directory string) string {
	if !strings.HasPrefix(directory, "/") {
		return ""
	}
	encoded := strings.Builder{}
	for index := range len(directory) {
		if char := directory[index]; char == ',' {
			encoded.WriteString(`\0054`)
		} else {
			encoded.WriteString(encodedByte(char))
		}
	}
	if encoded.Len() > maxDirectoryLine {
		return ""
	}
	return encoded.String()
}

// undoScript answers a loader that is not wanted anymore: it loads nothing, and
// takes back what the loader and zshHistoryKeys changed.
func undoScript() string { return typedScript(undoSource) }

func typedScript(source string) string {
	script := strings.Builder{}
	script.WriteString(loaderCall)
	for line := range strings.Lines(source) {
		// zsh takes a comment typed in an interactive shell for a command.
		if text := strings.TrimSpace(line); text != "" && !strings.HasPrefix(text, "#") {
			script.WriteString(line)
		}
	}
	script.WriteString(scriptEnd + "\n")
	return script.String()
}

// commandPayload is what a waiting shell reads: the ID of the command, how long
// the encoded command is, the command encoded for printf %b in lines the terminal takes, and the end mark.
// Only letters, digits and a few signs go as they are, so nothing in it is a
// control character to the terminal of the server, or a blank that read drops.
func commandPayload(id, command string) string {
	encoded := strings.Builder{}
	size, column := 0, 0
	for index := range len(command) {
		char := encodedByte(command[index])
		if column+len(char) > maxPayloadLine {
			encoded.WriteByte('\n')
			column = 0
		}
		encoded.WriteString(char)
		size += len(char)
		column += len(char)
	}
	return fmt.Sprintf("%s\n%d\n%s\n.\n", id, size, encoded.String())
}

func encodedByte(char byte) string {
	isLetter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
	if isLetter || char >= '0' && char <= '9' || strings.IndexByte("/_-=,:", char) >= 0 {
		return string(rune(char))
	}
	return fmt.Sprintf(`\0%03o`, char)
}

// shellAsker is the part of ssh.Connection that tells the login shell.
type shellAsker interface {
	Exec(ctx context.Context, command string) (string, error)
}

// findLoginShell fails for a shell without integration, before anything is
// typed in it.
func findLoginShell(ctx context.Context, server shellAsker) (loginShell, error) {
	ctx, cancel := context.WithTimeout(ctx, loginShellLimit)
	defer cancel()
	answer, err := server.Exec(ctx, loginShellQuestion)
	if err != nil {
		return "", fmt.Errorf("ask the server for the login shell: %w", err)
	}
	_, path, _ := strings.Cut(answer, loginShellMark)
	path, _, _ = strings.Cut(path, "\n")
	name := path[strings.LastIndexByte(path, '/')+1:]
	switch shell := loginShell(strings.TrimSpace(name)); shell {
	case bashShell, zshShell:
		return shell, nil
	default:
		return "", fmt.Errorf("unsupported login shell %q: expected bash or zsh", shell)
	}
}

// ShellIntegrationSwitch reads whether the sessions of a host get shell
// integration. *host.Repository implements it.
//
//	var switches session.ShellIntegrationSwitch = host.NewRepository(database)
type ShellIntegrationSwitch interface {
	ShellIntegration(ctx context.Context, id host.ID) (bool, error)
}

// WithShellIntegration puts shell integration in the sessions of the hosts
// whose switch is on, whoever opens them. Call it before the first Open.
//
//	hostSessions := session.NewHostSessions(hosts, registry, sources).WithShellIntegration(hosts)
func (h *HostSessions) WithShellIntegration(switches ShellIntegrationSwitch) *HostSessions {
	h.integration = switches
	return h
}

// wantsIntegration is false when the switch cannot be read: a session without
// integration is still a session, and only agents miss something in it.
func (h *HostSessions) wantsIntegration(ctx context.Context, id host.ID) bool {
	if h.integration == nil {
		return false
	}
	isOn, err := h.integration.ShellIntegration(ctx, id)
	if err != nil {
		slog.Warn("shell_integration_unreadable", "host_id", id, "error", err.Error())
		return false
	}
	return isOn
}
