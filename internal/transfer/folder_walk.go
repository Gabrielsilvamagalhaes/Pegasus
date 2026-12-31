package transfer

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

// folderWalk collects what is in the source. It goes on past the limits up to
// maxFolderEntries, so that the refusal can tell the size.
type folderWalk struct {
	plan *FolderPlan
	seen int
	size FolderSize
}

// walk lists the source, the folders before what is in them.
func (w *folderWalk) walk(ctx context.Context) error {
	pending := []string{""}
	for len(pending) > 0 && !w.size.IsCut {
		folder := pending[0]
		inside, err := w.enter(ctx, folder)
		if err != nil {
			return err
		}
		pending = append(pending[1:], inside...)
	}
	if w.size.isTooLarge() {
		return &FolderTooLargeError{Size: w.size}
	}
	return nil
}

// enter returns the folders in one.
func (w *folderWalk) enter(ctx context.Context, folder string) (inside []string, err error) {
	entries, err := w.plan.from.List(ctx, path.Join(w.plan.From, folder), maxFolderEntries-w.seen)
	if errors.Is(err, ErrTooManyEntries) {
		w.size.IsCut = true
	} else if err != nil {
		return nil, w.unlisted(folder, err)
	}
	w.seen += len(entries)
	slices.SortFunc(entries, func(one, other FolderEntry) int { return strings.Compare(one.Name, other.Name) })
	for _, entry := range entries {
		if name := path.Join(folder, entry.Name); w.take(name, entry) {
			inside = append(inside, name)
		}
	}
	return inside, nil
}

// unlisted leaves out a folder that cannot be read, unless it is the whole one.
func (w *folderWalk) unlisted(folder string, failure error) error {
	if folder == "" || !isUnreadable(failure) {
		return failure
	}
	w.plan.Folders = slices.DeleteFunc(w.plan.Folders, func(name string) bool { return name == folder })
	w.leaveOut(folder, Unreadable)
	return nil
}

// take notes an entry and tells whether it is a folder to enter.
func (w *folderWalk) take(name string, entry FolderEntry) bool {
	if reason := w.refusal(name, entry); reason != "" {
		w.leaveOut(name, reason)
		return false
	}
	if entry.Kind == FolderInside {
		w.size.Folders++
		w.plan.Folders = append(w.plan.Folders, name)
		return true
	}
	w.size.Files++
	w.size.Bytes += entry.Size
	if entry.Size > MaxFileBytes && w.size.TooLarge == "" {
		w.size.TooLarge = name
	}
	w.plan.Files = append(w.plan.Files, FolderFile{Name: name, Stamp: entry.Stamp})
	return false
}

// refusal is empty for what is copied. The rules of both sides hold for the path on each:
// a hidden file of a server may not become one of this computer either.
func (w *folderWalk) refusal(name string, entry FolderEntry) LeftOutReason {
	if !isEntryName(entry.Name) || entry.Size < 0 {
		return OddName
	}
	allowed := errors.Join(w.plan.from.Allows(path.Join(w.plan.From, name)), w.plan.to.Allows(path.Join(w.plan.To, name)))
	switch {
	case errors.Is(allowed, ErrProtected):
		return OffLimits
	case errors.Is(allowed, ErrInvalidPath):
		return OddName
	case allowed != nil, entry.Kind == SpecialInside:
		return IsSpecial
	case entry.Kind == LinkInside:
		return IsLink
	default:
		return ""
	}
}

func (w *folderWalk) leaveOut(name string, reason LeftOutReason) {
	w.plan.LeftOut = append(w.plan.LeftOut, LeftOut{Name: name, Reason: reason})
}

// isEntryName keeps a server from naming something outside of the folder. A name that is
// no UTF-8 could not be shown to the user as it is.
func isEntryName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\x00\n\r") && utf8.ValidString(name)
}

// besideEntries are the entries of the folders at the destination, by folder and name. A
// folder that does not exist there has none.
type besideEntries map[string]map[string]FolderEntry

func (b besideEntries) find(name string) (FolderEntry, bool) {
	found, exists := b[parentIn(name)][path.Base(name)]
	return found, exists
}

// lookAtDestination finds out what is replaced and which folders are missing. It lists
// folders, as a request for every file would take as many round trips.
func (p *FolderPlan) lookAtDestination(ctx context.Context) error {
	if p.IsNew {
		p.missing = p.Folders
		return nil
	}
	beside := besideEntries{}
	if err := p.listDestination(ctx, "", beside); err != nil {
		return err
	}
	for _, folder := range p.Folders {
		if err := p.lookAtFolder(ctx, folder, beside); err != nil {
			return err
		}
	}
	return p.matchFiles(beside)
}

func (p *FolderPlan) lookAtFolder(ctx context.Context, folder string, beside besideEntries) error {
	found, exists := beside.find(folder)
	if !exists {
		p.missing = append(p.missing, folder)
		return nil
	}
	if found.Kind != FolderInside {
		return &FolderClashError{Name: folder}
	}
	return p.listDestination(ctx, folder, beside)
}

func (p *FolderPlan) listDestination(ctx context.Context, folder string, beside besideEntries) error {
	entries, err := p.to.List(ctx, path.Join(p.To, folder), maxBesideEntries)
	if err != nil {
		return fmt.Errorf("%w: list %q at the destination: %w", ErrUnusable, folder, err)
	}
	listed := make(map[string]FolderEntry, len(entries))
	for _, entry := range entries {
		listed[entry.Name] = entry
	}
	beside[folder] = listed
	return nil
}

func (p *FolderPlan) matchFiles(beside besideEntries) error {
	for index := range p.Files {
		file := &p.Files[index]
		found, exists := beside.find(file.Name)
		if exists && found.Kind != FileInside {
			return &FolderClashError{Name: file.Name}
		}
		file.Exists, file.Before = exists, found.Stamp
	}
	return nil
}

// parentIn is the folder that name is in, empty for the whole one.
func parentIn(name string) string {
	if parent := path.Dir(name); parent != "." {
		return parent
	}
	return ""
}
