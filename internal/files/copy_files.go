package files

import (
	"errors"
	"path"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// Download copies a file of the server to localPath, which the user chose. It replaces a
// file there: the dialog asked about that.
//
//	id := copies.Download(sessionID, "/var/log/app.log", "/home/u/app.log")
func (c *Copies) Download(id session.ID, remotePath, localPath string) (CopyID, error) {
	if err := checkPath(remotePath); err != nil {
		return "", err
	}
	status := CopyStatus{
		SessionID: id, Direction: Download, Total: 1,
		Folder: path.Dir(remotePath), Name: path.Base(remotePath),
	}
	return c.start(status, func(copying *copying) error { return copying.download(remotePath, localPath) }), nil
}

func (c *copying) download(remotePath, localPath string) error {
	source, err := openRemoteSource(c.ctx, c.server, remotePath)
	if err != nil {
		return explain(c.ctx, c.server, remotePath, err)
	}
	destination, err := openLocalDestination(c.ctx, localPath)
	if err != nil {
		_ = source.Close()
		return err
	}
	return c.copyFile(remotePath, source, destination)
}

// Pick is a file of this computer that the user chose to upload.
//
//	files.Pick{Path: "/home/u/app.conf", Replaces: true}
type Pick struct {
	Path string
	// Replaces is set when the user agreed to replace the file of that name.
	Replaces bool
}

// Name is the name that the file gets on the server.
//
//	files.Pick{Path: "/home/u/app.conf"}.Name() // "app.conf"
func (p Pick) Name() string { return filepath.Base(p.Path) }

// Upload copies the picks to a folder of the server, one after the other, and stops at
// the first that fails.
//
//	id, err := copies.Upload(sessionID, "/srv/app", []files.Pick{{Path: "/home/u/app.conf"}})
func (c *Copies) Upload(id session.ID, folder string, picks []Pick) (CopyID, error) {
	if err := checkPath(folder); err != nil {
		return "", err
	}
	for _, pick := range picks {
		if err := checkName(pick.Name()); err != nil {
			return "", err
		}
	}
	status := CopyStatus{SessionID: id, Direction: Upload, Total: len(picks), Folder: folder}
	return c.start(status, func(copying *copying) error { return copying.upload(folder, picks) }), nil
}

func (c *copying) upload(folder string, picks []Pick) error {
	remote := transfer.NewSFTP(c.ctx, c.server)
	defer func() { _ = remote.Close() }()
	for _, pick := range picks {
		c.status.Name = pick.Name()
		if err := c.uploadOne(remote, path.Join(folder, pick.Name()), pick); err != nil {
			return err
		}
		c.status.Done++
	}
	return nil
}

func (c *copying) uploadOne(remote transfer.Files, target string, pick Pick) error {
	source, err := openLocalSource(pick.Path)
	if err != nil {
		return err
	}
	destination, err := remote.Destination(c.ctx, target)
	if err == nil && destination.Exists() && !pick.Replaces {
		err = failed("exists", target, ErrExists)
	}
	if err != nil {
		_ = source.Close()
		return explain(c.ctx, c.server, target, err)
	}
	return c.copyFile(target, source, destination)
}

// copyFile runs the copy and closes both ends. remotePath is what a failure is about.
func (c *copying) copyFile(remotePath string, source transfer.Source, destination transfer.Destination) error {
	c.begin(path.Base(remotePath), source.Size())
	plan := &transfer.Plan{Source: &countedSource{Source: source, copying: c}, Destination: destination}
	defer func() { _ = plan.Close() }()
	if _, err := plan.Run(c.ctx); err != nil {
		return c.explain(remotePath, err)
	}
	if c.status.Direction == Download {
		c.status.Done++
	}
	return nil
}

func (c *copying) explain(remotePath string, err error) error {
	var local *localFailure
	if errors.As(err, &local) && c.ctx.Err() == nil {
		return local.explain()
	}
	if leavesTraces(err) {
		return explainAnswer(remotePath, err)
	}
	return explain(c.ctx, c.server, remotePath, err)
}

// leavesTraces is for a copy that failed and is not as if it never was.
func leavesTraces(err error) bool {
	return errors.Is(err, transfer.ErrCommit) || errors.Is(err, transfer.ErrPartLeft)
}

// countedSource tells the copy about every byte that is read. What was read is written
// before more is read.
type countedSource struct {
	transfer.Source
	copying *copying
}

func (s *countedSource) Read(buffer []byte) (int, error) {
	count, err := s.Source.Read(buffer)
	s.copying.advance(count)
	return count, err
}
