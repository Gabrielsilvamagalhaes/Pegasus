package transfertest

import (
	"context"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// isFolder tells whether a file is below path, or CreateFolder made it.
func (f *FakeFiles) isFolder(folder string) bool {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.created[folder] {
		return true
	}
	for name := range f.content {
		if strings.HasPrefix(name, strings.TrimSuffix(folder, "/")+"/") {
			return true
		}
	}
	return false
}

// Allows implements transfer.FolderFiles with Refuses.
func (f *FakeFiles) Allows(name string) error { return f.Refuses[name] }

// Folder implements transfer.FolderFiles.
func (f *FakeFiles) Folder(_ context.Context, name string) (real string, exists bool, err error) {
	if f.FolderErr != nil {
		return "", false, f.FolderErr
	}
	if _, isFile := f.Content(name); isFile {
		return "", false, transfer.ErrNotDirectory
	}
	return f.real(name), f.isFolder(name), nil
}

// List implements transfer.FolderFiles.
func (f *FakeFiles) List(_ context.Context, folder string, limit int) ([]transfer.FolderEntry, error) {
	entries := slices.Collect(maps.Values(f.entriesOf(folder)))
	if len(entries) > limit {
		return entries[:limit], transfer.ErrTooManyEntries
	}
	return entries, nil
}

func (f *FakeFiles) entriesOf(folder string) map[string]transfer.FolderEntry {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	found := map[string]transfer.FolderEntry{}
	for _, name := range f.Names {
		found[name] = transfer.FolderEntry{Name: name, Kind: transfer.FileInside}
	}
	for name := range f.created {
		if path.Dir(name) == folder {
			found[path.Base(name)] = transfer.FolderEntry{Name: path.Base(name), Kind: transfer.FolderInside}
		}
	}
	for name, content := range f.content {
		if below, isBelow := strings.CutPrefix(name, folder+"/"); isBelow {
			entry := firstEntry(below, content)
			found[entry.Name] = entry
		}
	}
	return found
}

// firstEntry is what a folder lists for a file somewhere below it.
func firstEntry(below, content string) transfer.FolderEntry {
	first, _, isDeeper := strings.Cut(below, "/")
	if isDeeper {
		return transfer.FolderEntry{Name: first, Kind: transfer.FolderInside}
	}
	return transfer.FolderEntry{Name: first, Kind: transfer.FileInside, Stamp: transfer.Stamp{Size: int64(len(content))}}
}

// Stamp implements transfer.FolderFiles.
func (f *FakeFiles) Stamp(_ context.Context, name string) (transfer.Stamp, error) {
	content, exists := f.Content(name)
	if !exists {
		return transfer.Stamp{}, transfer.ErrUnusable
	}
	return stampOf(content), nil
}

func stampOf(content string) transfer.Stamp {
	return transfer.Stamp{Size: int64(len(content)), Digest: "digest of " + content}
}

// CreateFolder implements transfer.FolderFiles. The folder above has to exist.
func (f *FakeFiles) CreateFolder(_ context.Context, name string) error {
	if f.CreateFolderErr != nil {
		return f.CreateFolderErr
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.created == nil {
		f.created = map[string]bool{}
	}
	f.created[name] = true
	return nil
}

// Created tells whether CreateFolder made a folder.
//
//	if !files.Created("/srv/public/assets") { t.Error("no folder") }
func (f *FakeFiles) Created(name string) bool {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.created[name]
}

func (f *FakeFiles) refuseFolder(name string) error {
	if f.isFolder(name) {
		return fmt.Errorf("%w: %q", transfer.ErrDirectory, name)
	}
	return transfer.ErrUnusable
}

func (s *fakeSource) Stamp() transfer.Stamp { return stampOf(s.content) }

func (d *fakeDestination) Replaced() transfer.Stamp {
	content, _ := d.files.Content(d.path)
	return transfer.Stamp{Size: int64(len(content))}
}
