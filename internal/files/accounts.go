package files

import (
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// maxAccountBytes is how much is read of a list of accounts.
const maxAccountBytes = 1 << 20

// The permission bits of a file, as its owner has them.
const (
	mayRead  fs.FileMode = 0o400
	mayWrite fs.FileMode = 0o200
	mayEnter fs.FileMode = 0o100
)

// accounts are the names of the users of a server, and which of them is logged in. SFTP
// tells neither, so they come from /etc/passwd and /etc/group. What those do not have,
// such as the accounts of a directory service, is unknown.
type accounts struct {
	names map[uint32]string
	// isKnown is set when it is sure who is logged in. Then user and groups are theirs.
	isKnown bool
	user    uint32
	groups  []uint32
}

// account is a line of /etc/passwd.
type account struct {
	name, home  string
	user, group uint32
}

// accountsFrom takes the account with the home folder of the session for the one that is
// logged in, unless several have it.
func accountsFrom(passwd, group, home string) accounts {
	known := accounts{names: map[uint32]string{}}
	atHome := []account{}
	for _, line := range strings.Split(passwd, "\n") {
		found, isAccount := accountOf(line)
		if !isAccount {
			continue
		}
		if _, isRepeated := known.names[found.user]; !isRepeated {
			known.names[found.user] = found.name
		}
		if found.home == home {
			atHome = append(atHome, found)
		}
	}
	if len(atHome) == 1 {
		known.isKnown, known.user = true, atHome[0].user
		known.groups = append(groupsOf(group, atHome[0].name), atHome[0].group)
	}
	return known
}

func accountOf(line string) (account, bool) {
	fields := strings.Split(line, ":")
	if len(fields) < 6 || fields[0] == "" {
		return account{}, false
	}
	user, userErr := strconv.ParseUint(fields[2], 10, 32)
	group, groupErr := strconv.ParseUint(fields[3], 10, 32)
	return account{name: fields[0], home: fields[5], user: uint32(user), group: uint32(group)},
		userErr == nil && groupErr == nil
}

func groupsOf(group, name string) []uint32 {
	groups := []uint32{}
	for _, line := range strings.Split(group, "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 4 || !slices.Contains(strings.Split(fields[3], ","), name) {
			continue
		}
		if number, err := strconv.ParseUint(fields[2], 10, 32); err == nil {
			groups = append(groups, uint32(number))
		}
	}
	return groups
}

// ownerOf returns the name of the owner, their number when nobody has it, or nothing when
// the server does not tell.
func (a accounts) ownerOf(info fs.FileInfo) string {
	owner, isTold := sftpchannel.OwnerOf(info)
	if !isTold {
		return ""
	}
	if name, hasName := a.names[owner.User]; hasName {
		return name
	}
	if owner.User == 0 {
		return "root"
	}
	return strconv.FormatUint(uint64(owner.User), 10)
}

// isClosed tells whether the user of the session may not read a file, or list a folder.
func (a accounts) isClosed(info fs.FileInfo) bool {
	owner, isTold := sftpchannel.OwnerOf(info)
	if !isTold || !a.isKnown || a.user == 0 || kindOf(info) == KindOther {
		return false
	}
	needed, given := mayRead, info.Mode().Perm()
	if info.IsDir() {
		needed |= mayEnter
	}
	switch {
	case owner.User == a.user:
	case slices.Contains(a.groups, owner.Group):
		given <<= 3
	default:
		given <<= 6
	}
	return given&needed != needed
}

// isLocked tells whether the user of the session surely may not write a file. One that
// its group may write is left open: the bits of the group are also where a server shows
// that an access list lets somebody in.
func (a accounts) isLocked(info fs.FileInfo) bool {
	owner, isTold := sftpchannel.OwnerOf(info)
	if !isTold || !a.isKnown || a.user == 0 || owner.User == a.user {
		return false
	}
	return info.Mode().Perm()&(mayWrite>>3|mayWrite>>6) == 0
}

// nearestOwner names the owner of target, or of the folder it would come to when it is not
// there. It returns nothing when the way to it is closed.
func nearestOwner(server *sftpchannel.Client, target string) string {
	info, err := server.Stat(target)
	for errors.Is(err, fs.ErrNotExist) && target != "/" {
		target = path.Dir(target)
		info, err = server.Stat(target)
	}
	if err != nil {
		return ""
	}
	return readAccounts(server).ownerOf(info)
}

func readAccounts(server *sftpchannel.Client) accounts {
	home, err := server.RealPath(".")
	if err != nil {
		home = ""
	}
	return accountsFrom(readAccountFile(server, "/etc/passwd"), readAccountFile(server, "/etc/group"), home)
}

// readAccountFile returns nothing when it cannot: names are a help and no need.
func readAccountFile(server *sftpchannel.Client, path string) string {
	file, err := server.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxAccountBytes))
	if err != nil {
		return ""
	}
	return string(content)
}

// knownAccounts are the accounts that one channel sees, read when they are first needed.
type knownAccounts struct {
	mutex  sync.Mutex
	server *sftpchannel.Client
	found  accounts
}

func (k *knownAccounts) of(server *sftpchannel.Client) accounts {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.server != server {
		k.server, k.found = server, readAccounts(server)
	}
	return k.found
}
