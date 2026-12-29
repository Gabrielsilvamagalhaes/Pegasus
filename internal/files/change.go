package files

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// CreateFile creates an empty file in folder and returns its path. It fails with
// ErrExists when something has the name.
//
//	created, err := browser.CreateFile(ctx, id, "/srv/app", ".env")
func (b *Browser) CreateFile(ctx context.Context, id session.ID, folder, name string) (string, error) {
	return b.create(ctx, id, folder, name, func(server *sftpchannel.Client, target string) error {
		return server.CreateEmpty(target)
	})
}

// CreateFolder creates a folder in folder and returns its path. It fails with ErrExists
// when something has the name.
//
//	created, err := browser.CreateFolder(ctx, id, "/srv/app", "logs")
func (b *Browser) CreateFolder(ctx context.Context, id session.ID, folder, name string) (string, error) {
	return b.create(ctx, id, folder, name, func(server *sftpchannel.Client, target string) error {
		return server.Mkdir(target)
	})
}

func (b *Browser) create(
	ctx context.Context, id session.ID, folder, name string,
	make func(server *sftpchannel.Client, target string) error,
) (string, error) {
	if err := errors.Join(checkPath(folder), checkName(name)); err != nil {
		return "", err
	}
	target := path.Join(folder, name)
	return target, b.work(ctx, id, lookLimit, target, func(_ context.Context, server *sftpchannel.Client) error {
		if err := checkFree(server, target); err != nil {
			return err
		}
		return make(server, target)
	})
}

// Rename gives an entry another name in the same folder and returns its new path. It
// replaces nothing: it fails with ErrExists when something has the name.
//
//	renamed, err := browser.Rename(ctx, id, "/srv/app/a.conf", "b.conf")
func (b *Browser) Rename(ctx context.Context, id session.ID, target, name string) (string, error) {
	if err := errors.Join(checkPath(target), checkName(name)); err != nil {
		return "", err
	}
	renamed := path.Join(path.Dir(target), name)
	return renamed, b.work(ctx, id, lookLimit, target, func(_ context.Context, server *sftpchannel.Client) error {
		if err := checkFree(server, renamed); err != nil {
			return err
		}
		return server.Rename(target, renamed)
	})
}

// Taken returns which of the names something in folder already has.
//
//	taken, err := browser.Taken(ctx, id, "/srv/app", []string{"app.conf"})
func (b *Browser) Taken(ctx context.Context, id session.ID, folder string, names []string) ([]string, error) {
	if err := checkPath(folder); err != nil {
		return nil, err
	}
	var mutex sync.Mutex
	free := map[string]bool{}
	err := b.work(ctx, id, lookLimit, folder, func(ctx context.Context, server *sftpchannel.Client) error {
		return forEach(ctx, names, func(name string) error {
			_, err := server.Lstat(path.Join(folder, name))
			if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			mutex.Lock()
			defer mutex.Unlock()
			free[name] = true
			return nil
		})
	})
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return free[name] }), err
}
