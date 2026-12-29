package files

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// errInPlace means that no file beside the target can take its place.
var errInPlace = errors.New("the file cannot be replaced")

// writePart writes the text to a private file beside the target, with the owner and the
// mode of the target. It returns the path of that file, or an error and leaves nothing.
func (r *replacement) writePart(ctx context.Context) (string, error) {
	if !r.canReplace() {
		return "", errInPlace
	}
	name := r.partPath()
	part, err := r.server.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if errors.Is(err, fs.ErrPermission) {
		return "", errInPlace
	}
	if err != nil {
		return "", err
	}
	err = errors.Join(r.fill(part), part.Close(), context.Cause(ctx))
	if err != nil {
		return "", r.removePart(name, err)
	}
	return name, nil
}

func (r *replacement) fill(part *sftpchannel.File) error {
	if _, err := part.Write(r.text); err != nil {
		return err
	}
	if err := r.keepOwner(part); err != nil {
		return err
	}
	// After the owner: changing that clears some bits of the mode.
	if err := part.Chmod(r.info.Mode() & keptMode); err != nil {
		return errors.Join(errInPlace, err)
	}
	return r.sync(part)
}

func (r *replacement) keepOwner(part *sftpchannel.File) error {
	info, err := part.Stat()
	if err != nil {
		return err
	}
	wanted, isKnown := sftpchannel.OwnerOf(r.info)
	given, isGiven := sftpchannel.OwnerOf(info)
	if !isKnown || !isGiven || wanted == given {
		return nil
	}
	if err := part.Chown(int(wanted.User), int(wanted.Group)); err != nil {
		return errors.Join(errInPlace, err)
	}
	return nil
}

// removePart returns reason, or says that the part file is still there.
func (r *replacement) removePart(name string, reason error) error {
	if err := r.server.Remove(name); err != nil {
		return failed("part_left", r.asked, errors.Join(reason, err)).with("part", name)
	}
	return reason
}

// putInPlace gives the part file the name of the target. Without an answer nobody knows
// which of the two is there.
func (r *replacement) putInPlace(ctx context.Context, part string) error {
	err := r.server.PosixRename(part, r.path)
	if err == nil {
		return nil
	}
	if isAnswer(r.server, err) && ctx.Err() == nil {
		return r.removePart(part, err)
	}
	return failed("uncertain", r.asked, errors.Join(ErrUncertain, err)).with("part", part)
}
