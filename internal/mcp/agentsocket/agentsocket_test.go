package agentsocket

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestSocketPath(t *testing.T) {
	cases := []struct {
		name, runtimeDir string
		exists           bool
		want             string
	}{
		{"runtime directory", "/run/user/7", true, "/run/user/7/pegasus/mcp.sock"},
		{"unset, but the system has one", "", true, "/run/user/7/pegasus/mcp.sock"},
		{"relative is ignored, as the XDG specification asks", "run", true, "/run/user/7/pegasus/mcp.sock"},
		{"no runtime directory at all", "", false, "/tmp/pegasus-7/mcp.sock"},
	}
	for _, tc := range cases {
		if got := socketPath(tc.runtimeDir, 7, func(string) bool { return tc.exists }); got != tc.want {
			t.Errorf("%s: socketPath(%q) = %q, want %q", tc.name, tc.runtimeDir, got, tc.want)
		}
	}
}

func TestDefaultPathFollowsTheEnvironment(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", directory)
	if got, want := DefaultPath(), filepath.Join(directory, "pegasus", "mcp.sock"); got != want {
		t.Errorf("DefaultPath() = %q, want %q", got, want)
	}
}

func listen(t *testing.T, path string) net.Listener {
	t.Helper()
	listener, err := Listen(context.Background(), path)
	if err != nil {
		t.Fatalf("Listen(%q) error = %v", path, err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil || info.Mode() != want {
		t.Errorf("mode of %q = %v, %v; want %v", path, info, err, want)
	}
}

func TestOnlyTheOwnerReachesTheSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p", "mcp.sock")
	listener := listen(t, path)
	assertMode(t, path, fs.ModeSocket|0o600)
	assertMode(t, filepath.Dir(path), fs.ModeDir|0o700)
	if err := listener.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("socket after Close(): %v, want it removed", err)
	}
	if err := listener.Close(); err != nil {
		t.Errorf("second Close() error = %v", err)
	}
	listen(t, path)
}

func TestASecondApplicationLeavesTheSocketAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p", "mcp.sock")
	listen(t, path)
	if _, err := Listen(context.Background(), path); !errors.Is(err, ErrAlreadyServing) {
		t.Errorf("Listen() error = %v, want ErrAlreadyServing", err)
	}
	connection, err := Dial(context.Background(), path)
	if err != nil {
		t.Fatalf("Dial() error = %v, want the first application still reachable", err)
	}
	_ = connection.Close()
}

func leaveSocketBehind(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	crashed, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	crashed.SetUnlinkOnClose(false)
	_ = crashed.Close()
}

func TestASocketLeftByACrashIsReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p", "mcp.sock")
	leaveSocketBehind(t, path)
	if _, err := Dial(context.Background(), path); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Dial() to a dead socket = %v, want ErrNotRunning", err)
	}
	listen(t, path)
}

func TestAFileThatIsNotASocketIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.sock")
	if err := os.Chmod(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(context.Background(), path); err == nil {
		t.Error("Listen() over a regular file succeeded")
	}
	if kept, err := os.ReadFile(path); string(kept) != "mine" {
		t.Errorf("file = %q, %v; want it untouched", kept, err)
	}
}

func TestADirectoryOthersCanEnterIsRefused(t *testing.T) {
	open := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(open, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{open, link} {
		path := filepath.Join(directory, "mcp.sock")
		if _, err := Listen(context.Background(), path); err == nil {
			t.Errorf("Listen(%q) succeeded, want a refusal", path)
		}
		if _, err := Dial(context.Background(), path); err == nil || errors.Is(err, ErrNotRunning) {
			t.Errorf("Dial(%q) error = %v, want a refusal", path, err)
		}
	}
}

func TestDialWithoutAnApplication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "never-created", "mcp.sock")
	if _, err := Dial(context.Background(), path); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Dial() error = %v, want ErrNotRunning", err)
	}
}
