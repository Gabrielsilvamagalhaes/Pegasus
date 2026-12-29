package sftpchannel

import (
	"io/fs"

	"github.com/pkg/sftp"
)

// Owner is who a file belongs to. SFTP tells numbers and no names.
//
//	sftpchannel.Owner{User: 0, Group: 0} // root
type Owner struct {
	User, Group uint32
}

// OwnerOf reads the owner out of what a Client says about a file. isKnown is false for
// anything else.
//
//	owner, isKnown := sftpchannel.OwnerOf(info)
func OwnerOf(info fs.FileInfo) (owner Owner, isKnown bool) {
	status, isKnown := info.Sys().(*sftp.FileStat)
	if !isKnown {
		return Owner{}, false
	}
	return Owner{User: status.UID, Group: status.GID}, true
}

// KeepOwner gives file the owner and the group of replaced, whose place it takes. It does
// nothing when it has them, or when the server does not tell. Set the mode after it.
//
//	err := sftpchannel.KeepOwner(part, replaced)
func KeepOwner(file *File, replaced fs.FileInfo) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	wanted, isKnown := OwnerOf(replaced)
	given, isGiven := OwnerOf(info)
	if !isKnown || !isGiven || wanted == given {
		return nil
	}
	return file.Chown(int(wanted.User), int(wanted.Group))
}
