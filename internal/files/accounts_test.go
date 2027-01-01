package files

import (
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/pkg/sftp"
)

const passwdOfServer = `root:x:0:0:root:/root:/bin/bash
deploy:x:1000:1000:Deploy,,,:/home/deploy:/bin/bash
postgres:x:112:120::/var/lib/postgresql:/bin/bash
alias:x:0:0::/root2:/bin/sh
ci:x:1001:1001::/srv:/bin/sh
cd:x:1002:1002::/srv:/bin/sh
broken line
strange:x:many:1::/home/strange:/bin/sh
`

const groupOfServer = "adm:x:4:syslog,deploy\nsudo:x:27:deploy\ndeployers:x:28:deploy2\n"

func TestTheLoginIsTheOnlyAccountWithItsHomeFolder(t *testing.T) {
	known := accountsFrom(passwdOfServer, groupOfServer, "/home/deploy")
	if !known.isKnown || known.user != 1000 || !slices.Equal(known.groups, []uint32{4, 27, 1000}) {
		t.Errorf("accountsFrom() = %+v, want deploy with their groups", known)
	}
	for _, home := range []string{"/srv", "/home/gone", ""} {
		if known := accountsFrom(passwdOfServer, groupOfServer, home); known.isKnown {
			t.Errorf("accountsFrom(%q) = %+v, want nobody", home, known)
		}
	}
}

// FakeServerFile is what a server says about a file.
type FakeServerFile struct {
	user, group uint32
	mode        fs.FileMode
}

func (f FakeServerFile) Name() string       { return "a" }
func (f FakeServerFile) Size() int64        { return 0 }
func (f FakeServerFile) Mode() fs.FileMode  { return f.mode }
func (f FakeServerFile) ModTime() time.Time { return time.Time{} }
func (f FakeServerFile) IsDir() bool        { return f.mode.IsDir() }
func (f FakeServerFile) Sys() any           { return &sftp.FileStat{UID: f.user, GID: f.group} }

func TestARightIsThatOfTheFirstClassThatFits(t *testing.T) {
	deploy := accountsFrom(passwdOfServer, groupOfServer, "/home/deploy")
	cases := map[string]struct {
		file               FakeServerFile
		isClosed, isLocked bool
		owner              string
	}{
		"a file of root":                {FakeServerFile{0, 0, 0o644}, false, true, "root"},
		"a closed file of root":         {FakeServerFile{0, 0, 0o440}, true, true, "root"},
		"a file for a group of deploy":  {FakeServerFile{0, 4, 0o640}, false, true, "root"},
		"a file closed to that group":   {FakeServerFile{0, 4, 0o604}, true, true, "root"},
		"a file another group writes":   {FakeServerFile{112, 120, 0o660}, true, false, "postgres"},
		"a file everybody writes":       {FakeServerFile{0, 0, 0o666}, false, false, "root"},
		"a file of deploy":              {FakeServerFile{1000, 1000, 0o644}, false, false, "deploy"},
		"a file deploy closed":          {FakeServerFile{1000, 1000, 0o044}, true, false, "deploy"},
		"a folder that is only entered": {FakeServerFile{0, 0, fs.ModeDir | 0o711}, true, true, "root"},
		"a folder that is only listed":  {FakeServerFile{0, 0, fs.ModeDir | 0o744}, true, true, "root"},
		"an open folder":                {FakeServerFile{0, 0, fs.ModeDir | 0o755}, false, true, "root"},
		"a socket":                      {FakeServerFile{0, 0, fs.ModeSocket | 0o600}, false, true, "root"},
		"a file of no account":          {FakeServerFile{4000, 0, 0o644}, false, true, "4000"},
	}
	for name, tc := range cases {
		if got := deploy.isClosed(tc.file); got != tc.isClosed {
			t.Errorf("%s: isClosed() = %t", name, got)
		}
		if got := deploy.isLocked(tc.file); got != tc.isLocked {
			t.Errorf("%s: isLocked() = %t", name, got)
		}
		if got := deploy.ownerOf(tc.file); got != tc.owner {
			t.Errorf("%s: ownerOf() = %q, want %q", name, got, tc.owner)
		}
	}
}

func TestNothingIsClosedToRootOrToSomebodyUnknown(t *testing.T) {
	file := FakeServerFile{112, 120, 0o600}
	for _, home := range []string{"/root", "/home/gone"} {
		if known := accountsFrom(passwdOfServer, groupOfServer, home); known.isClosed(file) || known.isLocked(file) {
			t.Errorf("with the home %q the file is closed or locked, want neither", home)
		}
	}
}
