// Package agentsocket is the Unix socket between the application, which hosts
// the MCP server, and the relay that an agent starts. Both sides agree here on
// where it lives and on who may use it: only the user who owns it.
package agentsocket

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

const socketName = "mcp.sock"

// DefaultPath returns where the socket lives: pegasus/mcp.sock in the user's
// runtime directory, which is /run/user/<uid> when XDG_RUNTIME_DIR is unset or
// relative. A system without one gets /tmp/pegasus-<uid>/mcp.sock.
//
//	listener, err := agentsocket.Listen(ctx, agentsocket.DefaultPath())
func DefaultPath() string {
	return socketPath(os.Getenv("XDG_RUNTIME_DIR"), os.Getuid(), isDirectory)
}

// socketPath ignores TMPDIR on purpose: the relay starts from the agent, whose
// environment may differ from the application's, and both must get the same
// answer.
func socketPath(runtimeDir string, uid int, exists func(directory string) bool) string {
	user := strconv.Itoa(uid)
	if !filepath.IsAbs(runtimeDir) {
		runtimeDir = filepath.Join("/run/user", user)
		if !exists(runtimeDir) {
			return filepath.Join("/tmp", "pegasus-"+user, socketName)
		}
	}
	return filepath.Join(runtimeDir, "pegasus", socketName)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func createPrivateDirectory(directory string) error {
	if err := os.Mkdir(directory, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return requirePrivate(directory)
}

// requirePrivate refuses a directory another user can enter. In /tmp someone
// else could create it first, and then read the agent's traffic or answer in
// place of the application.
func requirePrivate(directory string) error {
	info, err := os.Lstat(directory)
	if err != nil {
		return err
	}
	owner, known := info.Sys().(*syscall.Stat_t)
	if !known || !info.IsDir() || int(owner.Uid) != os.Getuid() || info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("unsafe socket directory %q (%v): expected a directory of user %d with mode 0700",
			directory, info.Mode(), os.Getuid())
	}
	return nil
}
