// Package docker reads and controls the Docker engine of a server with the docker
// command there, as the user that is logged in. It uses sudo only for a server that As
// returned, which the user has to ask for.
//
//	overview, err := docker.ReadOverview(ctx, tunnel)
package docker

import (
	"context"
	"strconv"
	"strings"
)

// Server runs a command on the server and returns its standard output, whatever its exit
// code is. session.Tunnel implements it.
//
//	var server docker.Server = tunnel
type Server interface {
	Exec(ctx context.Context, command string) (string, error)
}

const (
	// searchPath has the places of docker that a login shell adds and a command misses.
	searchPath = "PATH=$PATH:/usr/local/bin:/snap/bin:/opt/homebrew/bin; "
	// endMark starts the line after the output of each command.
	endMark = "pegasus-exit:"
	// exitNotFound is how a shell says that there is no such command.
	exitNotFound = 127
)

// answer is what one command printed, errors included, and how it ended.
type answer struct {
	output string
	exit   int
}

// ask runs commands in one go, each whatever became of the ones before. They are written
// for sh, and what comes from outside in them must be quoted or checked.
func ask(ctx context.Context, server Server, commands ...string) ([]answer, error) {
	output, err := server.Exec(ctx, script(commands))
	if err != nil {
		return nil, err
	}
	answers := readAnswers(output)
	if len(answers) != len(commands) {
		return nil, &Failure{Kind: Unreadable}
	}
	return answers, nil
}

func script(commands []string) string {
	var lines strings.Builder
	lines.WriteString(searchPath)
	for _, command := range commands {
		lines.WriteString("{ " + command + "; } 2>&1; printf '\\n" + endMark + "%s\\n' $?; ")
	}
	return "sh -c " + quote(lines.String())
}

// readAnswers leaves out an answer whose end is missing, because the output was cut.
func readAnswers(output string) []answer {
	var answers []answer
	var printed strings.Builder
	for line := range strings.Lines(output) {
		code, isEnd := strings.CutPrefix(strings.TrimSpace(line), endMark)
		if !isEnd {
			printed.WriteString(line)
			continue
		}
		exit, err := strconv.Atoi(code)
		if err != nil {
			return nil
		}
		answers = append(answers, answer{output: strings.TrimSpace(printed.String()), exit: exit})
		printed.Reset()
	}
	return answers
}

// quote makes one word of text for sh, and for the login shells that read it first.
func quote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
