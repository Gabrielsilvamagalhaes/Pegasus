package systemd

import (
	"context"
	"strconv"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Action changes a service.
//
//	err := systemd.Act(ctx, tunnel, systemd.Restart, "nginx.service", "")
type Action string

// The actions on a service.
const (
	Start   Action = "start"
	Stop    Action = "stop"
	Restart Action = "restart"
	// Reload makes a service read its settings again without ending.
	Reload Action = "reload"
)

// exitMark starts the line after the output of an action.
const exitMark = "pegasus-exit:"

// actScript gets how to use sudo as its name, and the action and the unit as its arguments.
// It uses sudo only for a user that is not root. sudo -n fails where it would ask, and with
// -S it reads the password from the input. There, -k makes it check the password even if it
// let the user in a moment ago, so that no wrong one gets saved.
const actScript = `sh -c '` + shellSetup + `
if [ "$(id -u)" = 0 ]; then set -- systemctl "$@"
elif [ "$0" = withPassword ]; then set -- sudo -k -S -p "" systemctl "$@"
else set -- sudo -n systemctl "$@"; fi
"$@" 2>&1; printf "\n` + exitMark + `%s\n" $?' `

// Act does action to a service and returns once systemd did it. Without a password it
// fails with NeedsPassword where sudo asks for one. sudo tries a password once.
//
//	err := systemd.Act(ctx, tunnel, systemd.Stop, service.Unit, typed)
func Act(ctx context.Context, server Server, action Action, unit UnitName, password vault.Secret) error {
	switch action {
	case Start, Stop, Restart, Reload:
	default:
		return &Failure{Kind: Refused, Message: "unknown action " + strconv.Quote(string(action)) + ": expected start, stop, restart or reload"}
	}
	if err := unit.Validate(); err != nil {
		return err
	}
	output, err := runAction(ctx, server, string(action)+" '"+string(unit)+"'", password)
	if err != nil {
		return err
	}
	said, exit, isComplete := strings.Cut(output, "\n"+exitMark)
	if !isComplete {
		return &Failure{Kind: Unreadable}
	}
	if strings.TrimSpace(exit) == "0" {
		return nil
	}
	return failureOf(said)
}

func runAction(ctx context.Context, server Server, arguments string, password vault.Secret) (string, error) {
	if password == "" {
		return server.Exec(ctx, actScript+"silent "+arguments)
	}
	return server.ExecInput(ctx, actScript+"withPassword "+arguments, string(password)+"\n")
}

// Aftermath is what became of a service right after it started.
//
//	if aftermath.HasFailed { show(aftermath.Seconds) }
type Aftermath struct {
	HasFailed bool `json:"hasFailed"`
	// Seconds is when it failed.
	Seconds int `json:"seconds"`
}

// watchScript gets the unit as its argument. It ends early for a service that failed or
// that did its work and ended.
const watchScript = `sh -c '` + shellSetup + `
for second in 1 2 3 4 5; do sleep 1
found=$(systemctl show --no-pager --property=ActiveState,SubState,NRestarts "$1")
case $found in *ActiveState=failed*|*SubState=auto-restart*|*NRestarts=[1-9]*) echo "failed $second"; exit ;;
*ActiveState=inactive*) break ;; esac; done; echo fine' pegasus `

// Watch looks for five seconds at a service that just started. systemctl says that a start
// worked as soon as there is a process, which can end at once.
//
//	aftermath, err := systemd.Watch(ctx, tunnel, service.Unit)
func Watch(ctx context.Context, server Server, unit UnitName) (Aftermath, error) {
	if err := unit.Validate(); err != nil {
		return Aftermath{}, err
	}
	output, err := server.Exec(ctx, watchScript+"'"+string(unit)+"'")
	if err != nil {
		return Aftermath{}, err
	}
	second, hasFailed := strings.CutPrefix(strings.TrimSpace(output), "failed ")
	return Aftermath{HasFailed: hasFailed, Seconds: numberOf(second)}, nil
}

// logsScript gets the unit as its argument. A user who cannot read the log of the system
// gets it through sudo, which asks in the terminal. The command is printed first, so that
// they see what the password is for.
const logsScript = `sh -c '` + shellSetup + `unset TZ
set -- journalctl "--unit=$1" --lines=200 --follow
if [ "$(id -u)" != 0 ] && command -v sudo >/dev/null &&
	[ -z "$(journalctl --system --quiet --no-pager --lines=1 --output=cat 2>/dev/null)" ]; then set -- sudo "$@"; fi
printf "$ %s\n" "$*"; exec "$@"' pegasus `

// LogsCommand returns the command that prints the last lines of the log of a service and
// follows what comes. It needs a PTY.
//
//	command, err := systemd.LogsCommand(service.Unit)
func LogsCommand(unit UnitName) (string, error) {
	if err := unit.Validate(); err != nil {
		return "", err
	}
	return logsScript + "'" + string(unit) + "'", nil
}
