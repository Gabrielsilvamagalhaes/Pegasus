package files

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// The extensions of OpenSSH that a save uses when the server has them.
const (
	syncExtension   = "fsync@openssh.com"
	renameExtension = "posix-rename@openssh.com"
)

// keptMode is what a new file takes over from the one it replaces.
const keptMode = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// Save replaces the text of a file, if the file still is what expected stands for, and
// returns its new version. Where target is a link, the file it leads to is replaced.
//
// The text is written to a private file beside the target, which then takes the owner,
// the mode and the name of the target. So nobody ever reads half of it. Where that
// cannot be done, because the folder is closed to the user or the owner cannot be kept,
// it is written into the file itself. ErrUncertain and ErrHalfWritten say that the file
// may have changed. After any other error it is as it was.
//
//	version, err := browser.Save(ctx, id, "/etc/nginx/nginx.conf", text, opened.Version)
//	if errors.Is(err, files.ErrChanged) { askWhichToKeep() }
func (b *Browser) Save(
	ctx context.Context, id session.ID, target, text string, expected Version,
) (Version, error) {
	if err := checkText(target, text); err != nil {
		return "", err
	}
	err := b.work(ctx, id, saveLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		return save(ctx, server, target, []byte(text), expected, b.manner)
	})
	return versionOf([]byte(text)), err
}

// SaveNew writes text to a file that does not exist yet, and fails with ErrExists when
// something has the name.
//
//	version, err := browser.SaveNew(ctx, id, "/home/deploy/nginx.conf", text)
func (b *Browser) SaveNew(ctx context.Context, id session.ID, target, text string) (Version, error) {
	if err := checkText(target, text); err != nil {
		return "", err
	}
	err := b.work(ctx, id, saveLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		if b.manner.isRoot {
			if err := prepareFolders(server, "/", strings.TrimPrefix(target, "/")); err != nil {
				return err
			}
		}
		return saveNew(ctx, server, target, []byte(text), b.manner)
	})
	return versionOf([]byte(text)), err
}

func checkText(target, text string) error {
	if len(text) > MaxTextBytes {
		return tooLarge(target, int64(len(text)))
	}
	return checkPath(target)
}

func save(
	ctx context.Context, server *sftpchannel.Client, target string, text []byte, expected Version, how manner,
) error {
	real, info, err := follow(server, target)
	if err != nil {
		return err
	}
	replacing := &replacement{
		server: server, asked: target, path: real, info: info, text: text, expected: expected, how: how,
	}
	if err := replacing.checkVersion(ctx); err != nil {
		return replacing.unlessItIsThere(ctx, err)
	}
	if info == nil {
		return saveNew(ctx, server, target, text, how)
	}
	return replacing.run(ctx)
}

// saveNew creates the file empty, for the mode that the server gives to new files, and
// then replaces it.
func saveNew(ctx context.Context, server *sftpchannel.Client, target string, text []byte, how manner) error {
	if err := checkFree(server, target); err != nil {
		return err
	}
	if err := server.CreateEmpty(target); err != nil {
		return err
	}
	err := save(ctx, server, target, text, versionOf(nil), how)
	if err != nil && isUntouched(err) {
		_ = server.Remove(target)
	}
	return err
}

func isUntouched(err error) bool {
	return !errors.Is(err, ErrUncertain) && !errors.Is(err, ErrHalfWritten) && !errors.Is(err, ErrChanged)
}

// replacement is one save over a file that is there.
type replacement struct {
	server *sftpchannel.Client
	// asked is the path the user knows, and path the file that it leads to.
	asked, path string
	info        fs.FileInfo
	text        []byte
	expected    Version
	how         manner
}

func (r *replacement) run(ctx context.Context) error {
	if err := r.checkWritable(); err != nil {
		return err
	}
	if err := r.how.checkText(ctx, r); err != nil {
		return err
	}
	if r.how.writesInside(r.path) {
		return r.writeInPlace(ctx)
	}
	part, err := r.writePart(ctx)
	if errors.Is(err, errInPlace) {
		return r.writeInPlace(ctx)
	}
	if err != nil {
		return err
	}
	// Last, to leave as little time as possible for a change that nobody notices.
	if err := r.checkVersion(ctx); err != nil {
		return r.removePart(part, err)
	}
	return r.putInPlace(ctx, part)
}

// checkVersion compares the content of the file with what was opened.
func (r *replacement) checkVersion(ctx context.Context) error {
	now, err := r.currentVersion(ctx)
	if err != nil {
		return err
	}
	if now != r.expected {
		return changed(r.asked, now)
	}
	return nil
}

// unlessItIsThere takes a change on the server for success when the file has just the text
// to save, as after a save whose answer was lost with the connection.
func (r *replacement) unlessItIsThere(ctx context.Context, failure error) error {
	if now, err := r.currentVersion(ctx); err != nil || now != versionOf(r.text) {
		return failure
	}
	return nil
}

func (r *replacement) currentVersion(ctx context.Context) (Version, error) {
	info, err := r.server.Stat(r.path)
	if errors.Is(err, fs.ErrNotExist) {
		return NoFile, nil
	}
	if err != nil {
		return "", err
	}
	content, err := readUpToLimit(ctx, r.server, r.asked, info)
	if errors.Is(err, ErrTooLarge) {
		return versionOfLarge(info), nil
	}
	if err != nil {
		return "", err
	}
	return versionOf(content), nil
}

// checkWritable asks for the file itself, because the folder alone would let the user
// replace a file that is closed to them.
func (r *replacement) checkWritable() error {
	file, err := r.server.OpenFile(r.path, os.O_WRONLY)
	if errors.Is(err, fs.ErrPermission) && !r.how.isRoot {
		return failed("not_writable", r.asked, errors.Join(ErrNotWritable, err)).with("owner", r.owner())
	}
	if err != nil {
		return err
	}
	return file.Close()
}

func (r *replacement) owner() string { return readAccounts(r.server).ownerOf(r.info) }

func (r *replacement) canReplace() bool {
	_, isOffered := r.server.HasExtension(renameExtension)
	return isOffered
}

// writeInPlace writes over the old text and cuts what is left of it after that, so a
// full disk does not cost the old text.
func (r *replacement) writeInPlace(ctx context.Context) error {
	if err := r.checkVersion(ctx); err != nil {
		return err
	}
	file, err := r.server.OpenFile(r.path, os.O_WRONLY)
	if err != nil {
		return err
	}
	_, err = file.Write(r.text)
	if err == nil {
		err = errors.Join(file.Truncate(int64(len(r.text))), r.sync(file))
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return failed("half_written", r.asked, errors.Join(ErrHalfWritten, err))
	}
	return nil
}

func (r *replacement) sync(file *sftpchannel.File) error {
	if _, isOffered := r.server.HasExtension(syncExtension); !isOffered {
		return nil
	}
	return file.Sync()
}

func (r *replacement) partPath() string {
	return path.Dir(r.path) + "/" + sftpchannel.PartName()
}
