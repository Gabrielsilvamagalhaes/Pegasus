package speechmodel

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const (
	folderMode    = 0o700
	modelMode     = 0o600
	partialSuffix = ".part"
)

// Folder keeps the files of the models.
//
//	folder := speechmodel.NewFolder("/home/me/.local/share/pegasus/models")
type Folder struct{ path string }

// NewFolder returns the folder at path, an absolute path. It is created when it is
// first needed.
//
//	folder := speechmodel.NewFolder(filepath.Join(dataFolder, "models"))
func NewFolder(path string) *Folder { return &Folder{path: path} }

// Path returns where the file of model is once it was downloaded.
//
//	path := folder.Path(model)
func (f *Folder) Path(model Model) string { return filepath.Join(f.path, model.FileName) }

func (f *Folder) partialPath(model Model) string { return f.Path(model) + partialSuffix }

// IsReady tells whether the whole model is here. Its digest was checked when it
// arrived: to read half a gigabyte at every start would be slow.
//
//	if folder.IsReady(model) { offerDictation() }
func (f *Folder) IsReady(model Model) bool { return sizeOf(f.Path(model)) == model.Size }

// Received returns how much of an unfinished download is here.
//
//	received := folder.Received(model)
func (f *Folder) Received(model Model) int64 { return max(0, sizeOf(f.partialPath(model))) }

// sizeOf returns -1 when there is no regular file at path.
func sizeOf(path string) int64 {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return -1
	}
	return info.Size()
}

// CheckSpace returns a *NoSpaceError when the rest of model does not fit on the disk.
//
//	err := folder.CheckSpace(model)
func (f *Folder) CheckSpace(model Model) error {
	if err := f.create(); err != nil {
		return err
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs(f.path, &disk); err != nil {
		return fmt.Errorf("read the free space of the disk: %w", err)
	}
	needed := model.Size - f.Received(model)
	if free := int64(disk.Bavail) * disk.Bsize; free < needed {
		return &NoSpaceError{Needed: needed, Free: free}
	}
	return nil
}

func (f *Folder) create() error {
	if !filepath.IsAbs(f.path) {
		return fmt.Errorf("invalid model folder %q: expected an absolute path", f.path)
	}
	if err := os.MkdirAll(f.path, folderMode); err != nil {
		return fmt.Errorf("create the model folder: %w", err)
	}
	return nil
}

// Append adds body to the unfinished download of model, from the byte start on. What
// was there behind start is dropped. onReceived hears how much is here in total.
//
//	err := folder.Append(model, 0, body, func(received int64) { show(received) })
func (f *Folder) Append(model Model, start int64, body io.Reader, onReceived func(int64)) error {
	if err := f.create(); err != nil {
		return err
	}
	file, err := os.OpenFile(f.partialPath(model), os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, modelMode)
	if err != nil {
		return fmt.Errorf("open the unfinished model: %w", err)
	}
	return errors.Join(writeFrom(file, start, model.Size, body, onReceived), file.Close())
}

// writeFrom takes one byte more than size has, which is enough to notice a longer body.
func writeFrom(file *os.File, start, size int64, body io.Reader, onReceived func(int64)) error {
	if err := file.Truncate(start); err != nil {
		return fmt.Errorf("shorten the unfinished model: %w", err)
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return fmt.Errorf("go on with the unfinished model: %w", err)
	}
	counter := &receivedCounter{received: start, onReceived: onReceived}
	if _, err := io.Copy(io.MultiWriter(file, counter), io.LimitReader(body, size-start+1)); err != nil {
		return fmt.Errorf("receive the model: %w", err)
	}
	return file.Sync()
}

// Finish gives the download its final name when it is the published file. When it is
// another one it is removed, because more of it would not help.
//
//	err := folder.Finish(model)
func (f *Folder) Finish(model Model) error {
	if err := verify(f.partialPath(model), model); err != nil {
		if errors.Is(err, ErrMismatch) {
			return errors.Join(err, removeFile(f.partialPath(model)))
		}
		return err
	}
	if err := os.Rename(f.partialPath(model), f.Path(model)); err != nil {
		return fmt.Errorf("keep the model: %w", err)
	}
	return nil
}

func verify(path string, model Model) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open the downloaded model: %w", err)
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	size, err := io.Copy(digest, file)
	if err != nil {
		return fmt.Errorf("read the downloaded model: %w", err)
	}
	if size != model.Size {
		return fmt.Errorf("%w: got %d bytes, expected %d", ErrMismatch, size, model.Size)
	}
	if got := [sha256.Size]byte(digest.Sum(nil)); got != model.Digest {
		return fmt.Errorf("%w: got sha256 %x, expected %x", ErrMismatch, got, model.Digest)
	}
	return nil
}

// Remove deletes the model and what there is of an unfinished download.
//
//	err := folder.Remove(model)
func (f *Folder) Remove(model Model) error {
	return errors.Join(removeFile(f.Path(model)), removeFile(f.partialPath(model)))
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove a model file: %w", err)
	}
	return nil
}

// receivedCounter tells onReceived how many bytes passed by.
type receivedCounter struct {
	received   int64
	onReceived func(int64)
}

func (r *receivedCounter) Write(chunk []byte) (int, error) {
	r.received += int64(len(chunk))
	r.onReceived(r.received)
	return len(chunk), nil
}
