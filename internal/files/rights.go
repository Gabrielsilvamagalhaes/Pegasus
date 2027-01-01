package files

import (
	"io/fs"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// closedCheck tells whether an entry is closed to the user of the session.
type closedCheck func(info fs.FileInfo) bool

// readingRights returns the check for what is listed. A folder is listed as root because
// it is closed to the user, and so is then what is in it.
func (b *Browser) readingRights(id session.ID, server *sftpchannel.Client) closedCheck {
	if b.manner.isRoot {
		return func(info fs.FileInfo) bool { return kindOf(info) != KindOther }
	}
	return b.laneOf(id).accounts.of(server).isClosed
}

// lockedBy names the owner of a file that the user cannot write, or that only root could
// open for them.
func (b *Browser) lockedBy(id session.ID, server *sftpchannel.Client, info fs.FileInfo) string {
	known := b.laneOf(id).accounts.of(server)
	if b.manner.isRoot || known.isLocked(info) {
		return known.ownerOf(info)
	}
	return ""
}
