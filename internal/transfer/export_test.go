package transfer

import "io"

// AfterOpening has hook run between opening a path and asking where it is.
func (d LocalDisk) AfterOpening(hook func()) LocalDisk {
	d.opened = hook
	return d
}

// LinkNew puts the file in place as on a file system without RENAME_NOREPLACE.
func LinkNew(destination Destination) error { return destination.(*localDestination).linkNew() }

// PrivateCreator is what the SFTP client writes its requests to.
func PrivateCreator(stream io.WriteCloser) io.Writer { return &privateCreator{WriteCloser: stream} }
