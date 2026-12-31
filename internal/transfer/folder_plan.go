package transfer

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
)

// looksAtOnce is how many files are looked at together. One after the other takes some
// round trips each.
const looksAtOnce = 16

// FolderPlan is a folder to copy, with everything in it looked at. The folder at the
// destination gets what is in the source; what else is in it stays.
//
//	plan, err := transfer.OpenFolder(ctx, request, local, remote)
type FolderPlan struct {
	Request
	// From and To are where the folders really are.
	From, To string
	// IsNew is set when the destination does not exist yet.
	IsNew bool
	// Folders are the folders in the source, each after the one it is in.
	Folders []string
	// Files are those to copy: the ones that replace another first, each part by name.
	Files   []FolderFile
	LeftOut []LeftOut

	// missing are those of Folders to create.
	missing       []string
	from, to      FolderFiles
	local, remote FolderFiles
}

// OpenFolder looks at a folder and at where it goes. Nothing is written. It fails with a
// FolderTooLargeError or a FolderClashError, or a PathError like Open.
//
//	plan, err := transfer.OpenFolder(ctx, request, local, remote)
//	for _, file := range plan.Files { show(file.Name, file.Exists) }
func OpenFolder(ctx context.Context, request Request, local, remote FolderFiles) (*FolderPlan, error) {
	plan := &FolderPlan{Request: request, local: local, remote: remote, from: local, to: remote}
	isUpload := request.Direction == Upload
	if !isUpload {
		plan.from, plan.to = remote, local
	}
	steps := []struct {
		isOfSource bool
		take       func(ctx context.Context) error
	}{
		{true, plan.findSource}, {false, plan.findDestination}, {true, plan.walkSource},
		{false, plan.lookAtDestination}, {true, plan.stampSource},
	}
	for _, step := range steps {
		if err := step.take(ctx); err != nil {
			return nil, &PathError{Local: step.isOfSource == isUpload, Err: err}
		}
	}
	slices.SortFunc(plan.Files, compareFiles)
	return plan, nil
}

func (p *FolderPlan) walkSource(ctx context.Context) error { return (&folderWalk{plan: p}).walk(ctx) }

func (p *FolderPlan) findSource(ctx context.Context) error {
	asked := p.LocalPath
	if p.Direction == Download {
		asked = p.RemotePath
	}
	real, exists, err := p.from.Folder(ctx, asked)
	if err == nil && !exists {
		err = fmt.Errorf("%w: %q: expected a folder that exists", ErrUnusable, asked)
	}
	p.From = real
	return err
}

func (p *FolderPlan) askedDestination() string {
	if p.Direction == Download {
		return p.LocalPath
	}
	return p.RemotePath
}

func (p *FolderPlan) findDestination(ctx context.Context) error {
	real, exists, err := p.to.Folder(ctx, p.askedDestination())
	p.To, p.IsNew = real, !exists
	return err
}

// stampSource opens every file once, as the copy will. What cannot be read is left out,
// rather than found out after the user approved.
func (p *FolderPlan) stampSource(ctx context.Context) error {
	reasons := make([]LeftOutReason, len(p.Files))
	err := eachAtOnce(ctx, len(p.Files), looksAtOnce, func(ctx context.Context, index int) error {
		file := &p.Files[index]
		stamp, err := p.from.Stamp(ctx, path.Join(p.From, file.Name))
		if reason := unreadableReason(err); reason != "" {
			reasons[index] = reason
			return nil
		}
		file.Stamp = stamp
		return goneMeansChanged(err)
	})
	if err != nil {
		return err
	}
	p.leaveOutUnread(reasons)
	if size := p.Size(); size.isTooLarge() {
		return &FolderTooLargeError{Size: size}
	}
	return nil
}

// goneMeansChanged is for a file that was there when its folder was listed.
func goneMeansChanged(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %w", ErrChanged, err)
	}
	return err
}

func (p *FolderPlan) leaveOutUnread(reasons []LeftOutReason) {
	readable := []FolderFile{}
	for index, file := range p.Files {
		if reasons[index] == "" {
			readable = append(readable, file)
			continue
		}
		p.LeftOut = append(p.LeftOut, LeftOut{Name: file.Name, Reason: reasons[index]})
	}
	p.Files = readable
	slices.SortFunc(p.LeftOut, func(one, other LeftOut) int { return strings.Compare(one.Name, other.Name) })
}

func unreadableReason(err error) LeftOutReason {
	switch {
	case errors.Is(err, ErrHardLinks):
		return HasLinks
	case isUnreadable(err):
		return Unreadable
	default:
		return ""
	}
}

func isUnreadable(err error) bool { return errors.Is(err, fs.ErrPermission) }

func compareFiles(one, other FolderFile) int {
	if one.Exists != other.Exists {
		if one.Exists {
			return -1
		}
		return 1
	}
	return cmp.Compare(one.Name, other.Name)
}

// Size counts what is to copy.
//
//	size := plan.Size()
func (p *FolderPlan) Size() FolderSize {
	size := FolderSize{Files: len(p.Files), Folders: len(p.Folders)}
	for _, file := range p.Files {
		size.Bytes += file.Size
		if file.Size > MaxFileBytes && size.TooLarge == "" {
			size.TooLarge = file.Name
		}
	}
	return size
}

// CreateFolders makes the folders that are missing at the destination. It fails with
// ErrChanged when the path that was asked for leads somewhere else by now.
//
//	err := plan.CreateFolders(ctx)
func (p *FolderPlan) CreateFolders(ctx context.Context) error {
	if err := p.checkDestination(ctx); err != nil {
		return err
	}
	for _, folder := range p.toCreate() {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if err := p.to.CreateFolder(ctx, path.Join(p.To, folder)); err != nil {
			return fmt.Errorf("create the folder %q: %w", folder, err)
		}
	}
	return nil
}

func (p *FolderPlan) checkDestination(ctx context.Context) error {
	real, _, err := p.to.Folder(ctx, p.askedDestination())
	if err != nil {
		return err
	}
	if real != p.To {
		return fmt.Errorf("%w: %q leads to %q: expected %q", ErrChanged, p.askedDestination(), real, p.To)
	}
	return nil
}

// toCreate has the destination itself as an empty name.
func (p *FolderPlan) toCreate() []string {
	if p.IsNew {
		return append([]string{""}, p.missing...)
	}
	return p.missing
}

// NewFolders are those of Folders that the destination lacks.
//
//	show(plan.NewFolders())
func (p *FolderPlan) NewFolders() []string { return p.missing }

// OpenFile opens one of Files. It fails with ErrChanged when the source, or what would be
// replaced, is not what the plan says.
//
//	copy, err := plan.OpenFile(ctx, plan.Files[0])
//	defer copy.Close()
func (p *FolderPlan) OpenFile(ctx context.Context, file FolderFile) (*Plan, error) {
	request := Request{Direction: p.Direction, LocalPath: path.Join(p.From, file.Name), RemotePath: path.Join(p.To, file.Name)}
	if p.Direction == Download {
		request.LocalPath, request.RemotePath = request.RemotePath, request.LocalPath
	}
	opened, err := Open(ctx, request, p.local, p.remote)
	if err != nil {
		return nil, err
	}
	if err := p.checkPlanned(opened, file); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

type stampedSource interface{ Stamp() Stamp }
type stampedDestination interface{ Replaced() Stamp }

func (p *FolderPlan) checkPlanned(opened *Plan, file FolderFile) error {
	source, hasStamp := opened.Source.(stampedSource)
	destination, hasReplaced := opened.Destination.(stampedDestination)
	if !hasStamp || !hasReplaced {
		return fmt.Errorf("invalid files %T and %T: expected ones that tell their versions", opened.Source, opened.Destination)
	}
	isInPlace := opened.Source.Path() == path.Join(p.From, file.Name) && opened.Destination.Path() == path.Join(p.To, file.Name)
	isPlanned := source.Stamp().IsSame(file.Stamp) && opened.Destination.Exists() == file.Exists &&
		(!file.Exists || destination.Replaced().IsSame(file.Before))
	if !isInPlace || !isPlanned {
		return fmt.Errorf("%w: %q: expected both ends as they were when the folder was looked at", ErrChanged, file.Name)
	}
	return nil
}

// EachFile runs do for some of Files at a time, and returns the first error after all that
// run ended.
//
//	err := plan.EachFile(ctx, func(ctx context.Context, index int) error { return compare(ctx, plan.Files[index]) })
func (p *FolderPlan) EachFile(ctx context.Context, do func(ctx context.Context, index int) error) error {
	return eachAtOnce(ctx, len(p.Files), looksAtOnce/2, do)
}

func eachAtOnce(ctx context.Context, count, atOnce int, do func(ctx context.Context, index int) error) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	places := make(chan struct{}, atOnce)
	var running sync.WaitGroup
	for index := range count {
		places <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		running.Go(func() {
			defer func() { <-places }()
			if err := do(ctx, index); err != nil {
				stop(err)
			}
		})
	}
	running.Wait()
	return context.Cause(ctx)
}
