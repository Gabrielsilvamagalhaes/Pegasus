package files

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// MaxEntries is how many entries of a folder are listed.
const MaxEntries = 20_000

// maxListBytes is what a server may send for one folder. A name comes with about 100
// bytes of attributes.
const maxListBytes = 32 << 20

// Kind is what an entry is, or what it leads to when it is a link.
//
//	if entry.Kind == files.KindFolder { open(entry) }
type Kind string

// The kinds. KindOther are devices, sockets, pipes and links that lead nowhere.
const (
	KindFolder Kind = "folder"
	KindFile   Kind = "file"
	KindOther  Kind = "other"
)

// Entry is one name in a folder. The name is as the server gave it and can hold
// characters that do not show.
//
//	files.Entry{Name: "nginx.conf", Kind: files.KindFile, Size: 812}
type Entry struct {
	Name   string `json:"name"`
	Kind   Kind   `json:"kind"`
	IsLink bool   `json:"isLink"`
	Size   int64  `json:"size"`
	// IsClosed is set for a file or a folder that the user of the session may not read.
	// It is a hint: the server has the last word.
	IsClosed bool `json:"isClosed"`
}

// Listing is the content of a folder, folders first.
//
//	listing, err := browser.List(ctx, id, "")
type Listing struct {
	Path    string  `json:"path"`
	Entries []Entry `json:"entries"`
	// IsCut is set when the folder has more than what is listed.
	IsCut bool `json:"isCut"`
	// Unlisted is how many names were left out because no file can have them, or
	// because they are not text.
	Unlisted int `json:"unlisted"`
}

// List reads the folder at target. The home folder of the user is at "".
//
//	home, err := browser.List(ctx, id, "")
func (b *Browser) List(ctx context.Context, id session.ID, target string) (Listing, error) {
	var listing Listing
	err := b.work(ctx, id, lookLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		folder, err := folderAt(server, target)
		if err != nil {
			return err
		}
		listing, err = list(ctx, server, folder, b.readingRights(id, server))
		return err
	})
	return listing, err
}

func folderAt(server *sftpchannel.Client, target string) (string, error) {
	if target == "" {
		home, err := server.RealPath(".")
		if err != nil {
			return "", err
		}
		return home, checkPath(home)
	}
	return target, checkPath(target)
}

func list(ctx context.Context, server *sftpchannel.Client, folder string, isClosed closedCheck) (Listing, error) {
	found, err := server.ReadDirUpTo(ctx, folder, maxListBytes)
	isCut := errors.Is(err, sftpchannel.ErrTooLong)
	if err != nil && !isCut {
		return Listing{}, notAFolder(server, folder, err)
	}
	entries := entriesOf(found, isClosed)
	listing := Listing{Path: folder, Unlisted: len(found) - len(entries), IsCut: isCut || len(entries) > MaxEntries}
	resolveLinks(ctx, server, folder, entries, isClosed)
	slices.SortFunc(entries, compareEntries)
	listing.Entries = entries[:min(len(entries), MaxEntries)]
	return listing, nil
}

// notAFolder explains the failure that servers answer with when a file is there.
func notAFolder(server *sftpchannel.Client, folder string, failure error) error {
	if info, err := server.Stat(folder); err == nil && !info.IsDir() {
		return failed("not_a_folder", folder, failure)
	}
	return failure
}

// entriesOf leaves out what cannot be a name, and names that come twice.
func entriesOf(found []fs.FileInfo, isClosed closedCheck) []Entry {
	entries, seen := make([]Entry, 0, len(found)), make(map[string]struct{}, len(found))
	for _, info := range found {
		name := info.Name()
		if _, isRepeated := seen[name]; isRepeated || !isName(name) {
			continue
		}
		seen[name] = struct{}{}
		entries = append(entries, Entry{
			Name: name, Kind: kindOf(info), Size: max(info.Size(), 0),
			IsLink: info.Mode()&fs.ModeSymlink != 0, IsClosed: isClosed(info),
		})
	}
	return entries
}

func kindOf(info fs.FileInfo) Kind {
	switch {
	case info.IsDir():
		return KindFolder
	case info.Mode().IsRegular():
		return KindFile
	default:
		return KindOther
	}
}

// resolveLinks finds out what the links lead to. One that leads nowhere, or is not
// looked at in time, stays KindOther.
func resolveLinks(
	ctx context.Context, server *sftpchannel.Client, folder string, entries []Entry, isClosed closedCheck,
) {
	links := []*Entry{}
	for index := range entries {
		if entries[index].IsLink {
			links = append(links, &entries[index])
		}
	}
	_ = forEach(ctx, links, func(link *Entry) error {
		if info, err := server.Stat(path.Join(folder, link.Name)); err == nil {
			link.Kind, link.Size, link.IsClosed = kindOf(info), max(info.Size(), 0), isClosed(info)
		}
		return nil
	})
}

// compareEntries decides what is left of a folder that is cut. The interface orders the
// names the way people read numbers.
func compareEntries(one, other Entry) int {
	if isFolder := one.Kind == KindFolder; isFolder != (other.Kind == KindFolder) {
		if isFolder {
			return -1
		}
		return 1
	}
	return cmp.Or(strings.Compare(strings.ToLower(one.Name), strings.ToLower(other.Name)), strings.Compare(one.Name, other.Name))
}
