package agentsocket

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

// ErrAlreadyServing means another running application owns the socket.
var ErrAlreadyServing = errors.New("another Pegasus is already serving the agent socket")

// ownedListener keeps the lock for as long as the socket is open.
type ownedListener struct {
	net.Listener
	close func() error
}

// Close removes the socket and lets another application own it. Calling it
// again waits for the first call and returns the same error.
//
//	defer listener.Close()
func (o *ownedListener) Close() error { return o.close() }

// Listen opens the socket at path, readable and writable by its owner only. A
// socket left by an application that crashed is replaced; one that is in use
// fails with ErrAlreadyServing.
//
//	listener, err := agentsocket.Listen(ctx, agentsocket.DefaultPath())
func Listen(ctx context.Context, path string) (net.Listener, error) {
	if err := createPrivateDirectory(filepath.Dir(path)); err != nil {
		return nil, fmt.Errorf("prepare the agent socket directory: %w", err)
	}
	lock, err := acquireLock(path + ".lock")
	if err != nil {
		return nil, fmt.Errorf("own the agent socket %q: %w", path, err)
	}
	listener, err := bind(ctx, path)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open the agent socket %q: %w", path, err), lock.Close())
	}
	closeOnce := sync.OnceValue(func() error { return errors.Join(listener.Close(), lock.Close()) })
	return &ownedListener{Listener: listener, close: closeOnce}, nil
}

// acquireLock tells a socket in use from one left behind. The kernel drops the
// lock when the process dies, however it dies. The file itself stays: removing
// it would let two applications lock two different files.
func acquireLock(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		err = ErrAlreadyServing
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

// bind runs with the lock held, so a socket already at path is a leftover. The
// directory is private, so nobody can connect before the mode is set.
func bind(ctx context.Context, path string) (net.Listener, error) {
	if err := removeLeftover(path); err != nil {
		return nil, err
	}
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, errors.Join(err, listener.Close())
	}
	return listener, nil
}

func removeLeftover(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf("unexpected file (%v): expected a socket or nothing", info.Mode())
	}
	return os.Remove(path)
}
