package docker

import (
	"context"
	"regexp"
	"strings"
)

// User is an account of the server that Docker runs as in place of the one that is logged
// in. It is empty for none.
//
//	var user docker.User = "ops"
type User string

// userName leaves out every sign that a shell or sudo reads as more than a name.
var userName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,31}$`)

const (
	// refusedMark is printed when sudo did not run the script, which itself never fails.
	refusedMark = "pegasus-user-refused"
	// findOtherUser asks sudo about the members of the docker group, then about root. With
	// -l and a command sudo only says whether it would run it, and runs nothing.
	findOtherUser = `set -f; for name in $( (getent group docker || grep "^docker:" /etc/group) 2>/dev/null ` +
		`| cut -d: -f4 | tr , " ") root; do ` +
		`if [ "$name" != "$(id -un)" ] && sudo -n -l -u "$name" sh >/dev/null 2>&1; then echo "$name"; break; fi; done`
)

// Validate reports a name that cannot get into a command, as a *Failure.
//
//	err := docker.User("ops; reboot").Validate() // docker.invalid_user
func (u User) Validate() error {
	if userName.MatchString(string(u)) {
		return nil
	}
	return &Failure{Kind: InvalidUser, Message: string(u)}
}

// OtherUser finds an account that can use Docker and that sudo lets the logged in user act
// as. It is empty for none. It changes nothing on the server and runs nothing as that user.
//
//	user, err := docker.OtherUser(ctx, tunnel)
func OtherUser(ctx context.Context, server Server) (User, error) {
	answers, err := ask(ctx, server, findOtherUser)
	if err != nil {
		return "", err
	}
	found := User(lastLine(answers[0].output))
	if found.Validate() != nil {
		return "", nil
	}
	return found, nil
}

// As returns server with every command run as user, through sudo and without a password.
// Without a user it returns server itself.
//
//	overview, err := docker.ReadOverview(ctx, docker.As(tunnel, "ops"))
func As(server Server, user User) Server {
	if user == "" {
		return server
	}
	return otherUserServer{server: server, user: user}
}

type otherUserServer struct {
	server Server
	user   User
}

// Exec fails with UserRefused when sudo does not run the command.
func (o otherUserServer) Exec(ctx context.Context, command string) (string, error) {
	command, err := CommandAs(o.user, command)
	if err != nil {
		return "", err
	}
	output, err := o.server.Exec(ctx, "sh -c "+quote(command+" || echo "+refusedMark))
	if err != nil {
		return "", err
	}
	if lastLine(strings.TrimSpace(output)) == refusedMark {
		return "", &Failure{Kind: UserRefused, Message: string(o.user)}
	}
	return output, nil
}

// CommandAs returns command, one of ShellCommand or LogsCommand, as user runs it. Without a
// user it returns command itself.
//
//	command, err := docker.CommandAs("ops", logs)
func CommandAs(user User, command string) (string, error) {
	if user == "" {
		return command, nil
	}
	if err := user.Validate(); err != nil {
		return "", err
	}
	// The folder of the logged in user may be closed to the other one.
	return "cd / && sudo -n -H -u " + string(user) + " " + command, nil
}
