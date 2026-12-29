package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// CreateFile creates an empty file in folder and returns its path. It fails with
// ErrExists when something has the name. A name with slashes creates the folders in it
// that are missing.
//
//	created, err := browser.CreateFile(ctx, id, "/srv/app", "conf.d/gzip.conf")
func (b *Browser) CreateFile(ctx context.Context, id session.ID, folder, name string) (string, error) {
	return b.create(ctx, id, folder, name, func(server *sftpchannel.Client, target string) error {
		return server.CreateEmpty(target)
	})
}

// CreateFolder creates a folder in folder and returns its path. It fails with ErrExists
// when something has the name. A name with slashes creates the folders in it that are
// missing.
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
	if err := errors.Join(checkPath(folder), checkNames(name)); err != nil {
		return "", err
	}
	target := path.Join(folder, name)
	return target, b.work(ctx, id, lookLimit, target, func(_ context.Context, server *sftpchannel.Client) error {
		if err := prepareFolders(server, folder, name); err != nil {
			return err
		}
		return make(server, target)
	})
}

// prepareFolders creates the folders of name that folder does not have. It creates none
// when something already has the whole name.
func prepareFolders(server *sftpchannel.Client, folder, name string) error {
	missing, err := missingFolders(server, folder, path.Dir(name))
	if err != nil {
		return err
	}
	if err := checkFree(server, path.Join(folder, name)); err != nil {
		return err
	}
	for _, above := range missing {
		if err := server.Mkdir(above); err != nil {
			return err
		}
	}
	return nil
}

// missingFolders returns the folders of below, a relative path, that are not in folder
// yet, from the top down.
func missingFolders(server *sftpchannel.Client, folder, below string) ([]string, error) {
	if below == "." {
		return nil, nil
	}
	var missing []string
	reached := folder
	for _, name := range strings.Split(below, "/") {
		reached = path.Join(reached, name)
		info, err := server.Stat(reached)
		if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, reached)
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, failed("not_a_folder", reached, fmt.Errorf("%q is %v: expected a folder", reached, info.Mode()))
		}
	}
	return missing, nil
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
