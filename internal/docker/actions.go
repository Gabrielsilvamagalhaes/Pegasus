package docker

import (
	"context"
	"regexp"
	"strings"
)

// Action changes containers.
//
//	err := docker.Act(ctx, tunnel, docker.Stop, []string{container.ID})
type Action string

// The actions on a container.
const (
	Start   Action = "start"
	Stop    Action = "stop"
	Restart Action = "restart"
	// Remove deletes a container that is stopped, and keeps its volumes.
	Remove Action = "remove"
)

// actionCommands are what the actions run. rm refuses a container that runs.
var actionCommands = map[Action]string{
	Start: "docker start ", Stop: "docker stop ", Restart: "docker restart ", Remove: "docker rm ",
}

// containerID is the only thing from outside that gets into a command.
var containerID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)

// Act does action to every container in ids. Docker goes on after one that fails, and
// the failure has the first reason.
//
//	err := docker.Act(ctx, tunnel, docker.Restart, ids)
func Act(ctx context.Context, server Server, action Action, ids []string) error {
	command, isKnown := actionCommands[action]
	if !isKnown {
		return &Failure{Kind: Refused, Message: "unknown action " + string(action)}
	}
	if len(ids) == 0 {
		return &Failure{Kind: InvalidID}
	}
	for _, id := range ids {
		if err := checkID(id); err != nil {
			return err
		}
	}
	answers, err := ask(ctx, server, command+strings.Join(ids, " "))
	if err != nil {
		return err
	}
	return failureOf(answers[0])
}

func checkID(id string) error {
	if !containerID.MatchString(id) {
		return &Failure{Kind: InvalidID, Message: id}
	}
	return nil
}

// ShellCommand returns the command that opens a shell in a container. It needs a PTY.
//
//	command, err := docker.ShellCommand(container.ID)
func ShellCommand(id string) (string, error) { return programCommand("docker exec -it "+id+" sh", id) }

// LogsCommand returns the command that prints the last lines a container wrote and
// follows what comes.
//
//	command, err := docker.LogsCommand(container.ID)
func LogsCommand(id string) (string, error) {
	return programCommand("docker logs --follow --tail 200 "+id, id)
}

func programCommand(command, id string) (string, error) {
	if err := checkID(id); err != nil {
		return "", err
	}
	return "sh -c " + quote(searchPath+"exec "+command), nil
}
