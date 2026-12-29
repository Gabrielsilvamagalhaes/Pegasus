package files

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strconv"
	"sync/atomic"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// Delete removes an entry for good. A link is removed and not what it leads to. A folder
// that is not empty is deleted only with withContent, and fails with ErrNotEmpty
// otherwise.
//
//	err := browser.Delete(ctx, id, "/srv/app/logs", false)
//	if errors.Is(err, files.ErrNotEmpty) { askAboutContent() }
func (b *Browser) Delete(ctx context.Context, id session.ID, target string, withContent bool) error {
	if err := checkPath(target); err != nil {
		return err
	}
	if target == "/" {
		return failed("no_permission", target, fs.ErrPermission)
	}
	return b.work(ctx, id, deleteLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		info, err := server.Lstat(target)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return server.Remove(target)
		}
		if withContent {
			return removeWithContent(ctx, server, target)
		}
		return removeEmpty(ctx, server, target)
	})
}

// peekBytes is enough to see that a folder has a content.
const peekBytes = 64 << 10

// removeEmpty tells a folder with a content from other reasons, for which servers have
// the same answer.
func removeEmpty(ctx context.Context, server *sftpchannel.Client, folder string) error {
	failure := server.RemoveDirectory(folder)
	if failure == nil {
		return nil
	}
	if content, _ := server.ReadDirUpTo(ctx, folder, peekBytes); len(content) > 0 {
		return failed("not_empty", folder, errors.Join(ErrNotEmpty, failure))
	}
	return failure
}

// removal deletes a folder and counts what is gone.
type removal struct {
	server *sftpchannel.Client
	count  atomic.Int64
}

func removeWithContent(ctx context.Context, server *sftpchannel.Client, folder string) error {
	removing := &removal{server: server}
	err := removing.folder(ctx, folder)
	if err == nil {
		return nil
	}
	if count := removing.count.Load(); count > 0 {
		cause := explain(ctx, server, folder, err)
		return failed("partly_deleted", folder, cause).with("count", strconv.FormatInt(count, 10))
	}
	return err
}

func (r *removal) folder(ctx context.Context, folder string) error {
	entries, err := r.server.ReadDirContext(ctx, folder)
	if err != nil {
		return err
	}
	folders, others := []string{}, []string{}
	for _, entry := range entries {
		target, err := childOf(folder, entry.Name())
		if err != nil {
			return err
		}
		if entry.IsDir() {
			folders = append(folders, target)
		} else {
			others = append(others, target)
		}
	}
	if err := forEach(ctx, others, r.file); err != nil {
		return err
	}
	return r.folders(ctx, folder, folders)
}

// childOf refuses names that lead out of the folder. It takes those that are not text,
// which are not listed but are part of the content.
func childOf(folder, name string) (string, error) {
	target := path.Join(folder, name)
	if name == "" || path.Dir(target) != folder || path.Base(target) != name {
		return "", checkName("..")
	}
	return target, nil
}

func (r *removal) folders(ctx context.Context, parent string, inner []string) error {
	for _, folder := range inner {
		if err := r.folder(ctx, folder); err != nil {
			return err
		}
	}
	if err := r.server.RemoveDirectory(parent); err != nil {
		return err
	}
	r.count.Add(1)
	return nil
}

func (r *removal) file(target string) error {
	if err := r.server.Remove(target); err != nil {
		return err
	}
	r.count.Add(1)
	return nil
}
