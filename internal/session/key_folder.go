package session

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// KeyFolder is where new keys go. DiskKeyFolder implements it.
//
//	var folder session.KeyFolder = session.NewDiskKeyFolder("/home/ana/.ssh")
type KeyFolder interface {
	// WriteNew stores both halves of a key and never replaces a file: it fails with
	// fs.ErrExist and then leaves nothing behind.
	WriteNew(name string, private, public []byte) error
}

// DiskKeyFolder is the folder where OpenSSH keeps the keys of the user.
//
//	err := session.NewDiskKeyFolder("/home/ana/.ssh").WriteNew("id_web", private, public)
type DiskKeyFolder struct{ path string }

// NewDiskKeyFolder returns the folder at path, which is made with the first key.
//
//	folder := session.NewDiskKeyFolder("/home/ana/.ssh")
func NewDiskKeyFolder(path string) DiskKeyFolder { return DiskKeyFolder{path: path} }

// WriteNew implements KeyFolder, with the permissions that ssh-keygen gives.
func (d DiskKeyFolder) WriteNew(name string, private, public []byte) error {
	if err := os.MkdirAll(d.path, 0o700); err != nil {
		return err
	}
	file := filepath.Join(d.path, name)
	if err := writeNewFile(file, private, 0o600); err != nil {
		return err
	}
	if err := writeNewFile(file+publicKeySuffix, public, 0o644); err != nil {
		return errors.Join(err, os.Remove(file))
	}
	return nil
}

// writeNewFile removes what it began when the disk is full.
func writeNewFile(path string, content []byte, mode fs.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err = errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
