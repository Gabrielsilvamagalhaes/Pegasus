package docker

import (
	"context"
	"regexp"
	"slices"
	"strings"
)

// volumesAtOnce keeps the script under the 128 KB that Linux allows for one argument.
const volumesAtOnce = 200

// volumeName is the rule of Docker. It starts no option and ends no quote.
var volumeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$`)

// RemoveVolumes removes volumes and the files in them, for good. One that a container has
// stays, also of a stopped one: nothing is forced. Docker goes on after one that fails, and
// the failure has the first reason.
//
//	err := docker.RemoveVolumes(ctx, tunnel, []string{volume.Name})
func RemoveVolumes(ctx context.Context, server Server, names []string) error {
	if len(names) == 0 {
		return &Failure{Kind: InvalidVolume}
	}
	for _, name := range names {
		if !volumeName.MatchString(name) {
			return &Failure{Kind: InvalidVolume, Message: name}
		}
	}
	var first error
	for some := range slices.Chunk(names, volumesAtOnce) {
		answers, err := ask(ctx, server, "docker volume rm "+strings.Join(some, " "))
		if err != nil {
			return err
		}
		if err := failureOf(answers[0]); first == nil {
			first = err
		}
	}
	return first
}
