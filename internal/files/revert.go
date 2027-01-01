package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// VersionOf returns the version of a file with this content, for one that was written
// outside of this package.
//
//	version := files.VersionOf(content)
func VersionOf(content []byte) Version { return versionOf(content) }

// VersionOfLarge returns the version of a file of more than MaxTextBytes, which is told
// by its size and time because nobody reads it whole.
//
//	version := files.VersionOfLarge(info.Size(), info.ModTime())
func VersionOfLarge(size int64, modifiedAt time.Time) Version {
	return Version(fmt.Sprintf("%d@%d", size, modifiedAt.Unix()))
}

// Sight is a file as it is at one moment, whatever is in it.
//
//	if !seen.Exists { offerToCreateItAgain() }
type Sight struct {
	Exists     bool
	Version    Version
	Size       int64
	ModifiedAt time.Time
	// Content is nil for a file of more than MaxTextBytes.
	Content []byte
}

// Look reads the file at target, text or not. That nothing is there is no error.
//
//	seen, err := browser.Look(ctx, id, "/etc/nginx/nginx.conf")
func (b *Browser) Look(ctx context.Context, id session.ID, target string) (Sight, error) {
	if err := checkPath(target); err != nil {
		return Sight{}, err
	}
	var seen Sight
	err := b.work(ctx, id, lookLimit, target, func(ctx context.Context, server *sftpchannel.Client) (err error) {
		seen, err = look(ctx, server, target)
		return err
	})
	return seen, err
}

func look(ctx context.Context, server *sftpchannel.Client, target string) (Sight, error) {
	info, err := server.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return Sight{Version: NoFile}, nil
	}
	if err != nil {
		return Sight{}, err
	}
	seen := Sight{Exists: true, Size: info.Size(), ModifiedAt: info.ModTime()}
	content, err := readUpToLimit(ctx, server, target, info)
	if errors.Is(err, ErrTooLarge) {
		seen.Version = versionOfLarge(info)
		return seen, nil
	}
	if err != nil {
		return Sight{}, err
	}
	seen.Content, seen.Size, seen.Version = content, int64(len(content)), versionOf(content)
	return seen, nil
}

// Recreate writes a file that is not there, with the mode it once had. It fails with
// ErrExists when something has the name.
//
//	err := browser.Recreate(ctx, id, "/etc/app/key.conf", content, 0o600)
func (b *Browser) Recreate(ctx context.Context, id session.ID, target string, content []byte, mode fs.FileMode) error {
	if err := checkText(target, string(content)); err != nil {
		return err
	}
	return b.work(ctx, id, saveLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		return recreate(ctx, server, target, content, mode)
	})
}

// recreate gives the file its mode while it is empty: nobody may read in between what
// the mode closes to them.
func recreate(ctx context.Context, server *sftpchannel.Client, target string, content []byte, mode fs.FileMode) error {
	if err := checkFree(server, target); err != nil {
		return err
	}
	if err := server.CreateEmpty(target); err != nil {
		return err
	}
	err := server.Chmod(target, mode.Perm())
	if err == nil {
		err = save(ctx, server, target, content, versionOf(nil), manner{})
	}
	if err != nil && isUntouched(err) {
		_ = server.Remove(target)
	}
	return err
}

// Remove deletes the file at target if it still is what expected stands for, and fails
// with ErrChanged otherwise.
//
//	err := browser.Remove(ctx, id, "/srv/app/new.conf", seen.Version)
func (b *Browser) Remove(ctx context.Context, id session.ID, target string, expected Version) error {
	if err := checkPath(target); err != nil {
		return err
	}
	return b.work(ctx, id, saveLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		seen, err := look(ctx, server, target)
		if err != nil {
			return err
		}
		if seen.Version != expected {
			return changed(target, seen.Version)
		}
		return server.Remove(target)
	})
}
