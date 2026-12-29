//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// goneLimit is far above the two minutes a removal took on a busy machine: only
// a container that nobody removes reaches it.
const goneLimit = 5 * time.Minute

func TestAContainerIsRemovedAfterItsTest(t *testing.T) {
	cases := []struct {
		name  string
		leave func(ctx context.Context, t testing.TB, server *Server)
	}{
		{"with sshd running", func(context.Context, testing.TB, *Server) {}},
		{"with sshd paused", func(ctx context.Context, t testing.TB, server *Server) { server.Pause(ctx, t) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var container string
			t.Run("test", func(t *testing.T) {
				server := Start(t.Context(), t)
				container = server.container
				c.leave(t.Context(), t, server)
			})
			check(t, waitAtMost(t.Context(), goneLimit, "the removal of "+container, func(ctx context.Context) error {
				listed, err := docker(ctx, "ps", "--all", "--quiet", "--filter", "id="+container)
				if err == nil && listed != "" {
					err = errors.New("the container is still listed")
				}
				return err
			}))
		})
	}
}

// A removal took more than 30 seconds on a busy machine and failed tests that
// had passed.
func TestCleanupDoesNotWaitForTheRemoval(t *testing.T) {
	useStuckDocker(t, `"kill --signal TERM stuck"`)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	server := &Server{container: "stuck"}
	check(t, server.end(ctx))
	check(t, ctx.Err())
}

func TestCleanupPassesWhenDockerDoesNotAnswer(t *testing.T) {
	useStuckDocker(t, "nothing")
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	server := &Server{container: "stuck"}
	check(t, server.end(ctx))
}

// useStuckDocker puts a fake docker command first in the PATH. It returns only
// from the command line answered, a pattern of sh. The real one is as slow with
// what waits for a removal: rm, stop, and kill without a signal other than KILL.
func useStuckDocker(t *testing.T, answered string) {
	t.Helper()
	script := fmt.Sprintf("#!/bin/sh\ncase \"$*\" in\n%s) ;;\n*) exec sleep 60 ;;\nesac\n", answered)
	directory := t.TempDir()
	check(t, os.WriteFile(filepath.Join(directory, "docker"), []byte(script), 0o700))
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
}
