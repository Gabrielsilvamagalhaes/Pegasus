package sftpchannel_test

import (
	"os"
	"testing"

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
