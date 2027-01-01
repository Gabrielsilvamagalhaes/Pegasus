package docker

import (
	"fmt"
	"strings"
)

// FailureKind is why Docker did not do what was asked.
//
//	if failure.Kind == docker.NoPermission { explainGroup() }
type FailureKind string

// The kinds of failure.
const (
	// NotFound means that the server has no docker command.
	NotFound FailureKind = "not_found"
	// NoPermission means that the user may not use the engine.
	NoPermission FailureKind = "no_permission"
	// NotRunning means that the engine does not answer.
	NotRunning FailureKind = "not_running"
	// Refused means that Docker said no, for the reason in Message.
	Refused FailureKind = "refused"
	// Unreadable means that the output of Docker was too long or was not what Pegasus knows.
	Unreadable FailureKind = "unreadable"
	// InvalidID means that a container was not named by its ID. Nothing ran.
	InvalidID FailureKind = "invalid_id"
	// InvalidImage means that an image was not named as Docker names one. Nothing ran.
	InvalidImage FailureKind = "invalid_image"
	// ImageChanged means that a tag is on another image than the one the user saw. It stays.
	ImageChanged FailureKind = "image_changed"
	// InvalidVolume means that a volume was not named as Docker names one. Nothing ran.
	InvalidVolume FailureKind = "invalid_volume"
	// UserRefused means that sudo did not let the logged in user act as the one in Message.
	UserRefused FailureKind = "user_refused"
	// InvalidUser means that Message is no name of an account. Nothing ran.
	InvalidUser FailureKind = "invalid_user"
)

const daemonPrefix = "Error response from daemon: "

// Failure is what every function of this package fails with, unless the connection does.
//
//	var failure *docker.Failure
//	if errors.As(err, &failure) { show(failure.Kind, failure.Message) }
type Failure struct {
	Kind FailureKind
	// Message is what Docker said, or the value that was refused.
	Message string
}

// Error names the kind and what Docker said.
//
//	message := failure.Error()
func (f *Failure) Error() string { return fmt.Sprintf("docker %s: %q", f.Kind, f.Message) }

// FailureCode is the kind as a key of the interface, such as "docker.not_running".
//
//	failure.FailureCode()
func (f *Failure) FailureCode() string { return "docker." + string(f.Kind) }

// FailureParams returns what Docker said.
//
//	failure.FailureParams()["message"]
func (f *Failure) FailureParams() map[string]string { return map[string]string{"message": f.Message} }

// failureOf is nil for a command that worked.
func failureOf(given answer) error {
	if given.exit == 0 {
		return nil
	}
	said := strings.ToLower(given.output)
	switch {
	case given.exit == exitNotFound:
		return &Failure{Kind: NotFound}
	case strings.Contains(said, "permission denied") && strings.Contains(said, "docker") &&
		(strings.Contains(said, "socket") || strings.Contains(said, "docker api")):
		return &Failure{Kind: NoPermission}
	case strings.Contains(said, "cannot connect to the docker daemon"),
		strings.Contains(said, "failed to connect to the docker api"):
		return &Failure{Kind: NotRunning}
	}
	return &Failure{Kind: Refused, Message: messageOf(given.output)}
}

// messageOf finds the reason in what docker printed: the first line of the engine, or
// the first one of the command.
func messageOf(output string) string {
	first := ""
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(line)
		if _, reason, isDaemon := strings.Cut(line, daemonPrefix); isDaemon {
			return reason
		}
		if first == "" {
			first = line
		}
	}
	return first
}
