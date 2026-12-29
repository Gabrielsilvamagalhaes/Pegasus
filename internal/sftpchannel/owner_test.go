package sftpchannel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkg/sftp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

func TestTheOwnerIsKnownForFilesOfAServerOnly(t *testing.T) {
	folder := t.TempDir()
	info, err := (&sftpchanneltest.FakeSFTPServer{}).Connect(t).Stat(folder)
	if err != nil {
		t.Fatal(err)
	}
	owner, isKnown := sftpchannel.OwnerOf(info)
	if want := (sftpchannel.Owner{User: uint32(os.Getuid()), Group: uint32(os.Getgid())}); !isKnown || owner != want {
		t.Errorf("OwnerOf() = %+v, %t; want %+v", owner, isKnown, want)
	}
	local, err := os.Stat(folder)
	if err != nil {
		t.Fatal(err)
	}
	if _, isKnown := sftpchannel.OwnerOf(local); isKnown {
		t.Error("OwnerOf() knows a file of this computer, want it unknown")
	}
}

// FakeOwned is a file of the server that belongs to someone.
type FakeOwned struct {
	fs.FileInfo
	owner sftpchannel.Owner
}

func (f FakeOwned) Sys() any { return &sftp.FileStat{UID: f.owner.User, GID: f.owner.Group} }

func TestANewFileKeepsTheOwnerOrSaysThatItCannot(t *testing.T) {
	client, path := (&sftpchanneltest.FakeSFTPServer{}).Connect(t), filepath.Join(t.TempDir(), "part")
	file, err := client.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	mine := sftpchannel.Owner{User: uint32(os.Getuid()), Group: uint32(os.Getgid())}
	if err := sftpchannel.KeepOwner(file, FakeOwned{owner: mine}); err != nil {
		t.Errorf("KeepOwner() error = %v for the same owner", err)
	}
	if os.Getuid() == 0 {
		t.Skip("root can give a file to anybody")
	}
	other := sftpchannel.Owner{User: mine.User + 1, Group: mine.Group}
	if err := sftpchannel.KeepOwner(file, FakeOwned{owner: other}); err == nil {
		t.Error("KeepOwner() gave a file to another user, want an error")
	}
}
