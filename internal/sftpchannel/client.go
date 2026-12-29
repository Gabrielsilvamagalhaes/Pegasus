// Package sftpchannel speaks SFTP over a channel of its own beside the shell of a
// live session. It has what every user of files on a server needs: files that are
// private from their first instant, and an end that no server can hold up.
package sftpchannel

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/pkg/sftp"
)

// stuckGrace is how long work that was cancelled has to remove what it wrote
// before the channel is cut under it.
const stuckGrace = 5 * time.Second

// ErrTooLong means that a folder holds more than the caller wants to read.
var ErrTooLong = errors.New("the folder has too many entries to read")

// File is an open file of the server.
//
//	var part *sftpchannel.File
type File = sftp.File

// Client is one SFTP channel. Its calls are those of the SFTP library, are safe for
// concurrent use and take no context: see Guard.
//
//	client, err := sessions.Open(ctx, id)
//	defer client.Close()
type Client struct {
	*sftp.Client
	stream  *cuttableStream
	creator *privateCreator
}

// Start speaks SFTP over stream, which it owns. ctx is for the handshake alone.
//
//	client, err := sftpchannel.Start(ctx, stream)
func Start(ctx context.Context, stream io.ReadWriteCloser) (*Client, error) {
	cuttable := newCuttableStream(stream)
	creator := &privateCreator{WriteCloser: cuttable}
	// Nothing is written before the handshake, so closing at once costs nothing.
	hurry := context.AfterFunc(ctx, func() { _ = cuttable.Close() })
	defer hurry()
	// A write that failed may leave a hole behind its end. Part files are thrown away then.
	client, err := sftp.NewClientPipe(cuttable, creator, sftp.UseConcurrentWrites(true))
	if err != nil {
		_ = cuttable.Close()
		return nil, fmt.Errorf("start SFTP: %w", errors.Join(err, context.Cause(ctx)))
	}
	return &Client{Client: client, stream: cuttable, creator: creator}, nil
}

// Guard cuts the channel when ctx ends and the work under way is not done a grace
// later: a server that stopped answering would hold it up for good. Call done once
// the work is over.
//
//	done := client.Guard(ctx)
//	defer done()
func (c *Client) Guard(ctx context.Context) (done func()) {
	over := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		select {
		case <-over:
		case <-time.After(stuckGrace):
			c.Cut()
		}
	})
	return func() {
		stop()
		close(over)
	}
}

// Cut ends the channel without waiting for the server. Calls in progress fail.
//
//	client.Cut()
func (c *Client) Cut() { _ = c.stream.Close() }

// IsOver tells whether the channel ended, from either side.
//
//	if client.IsOver() { client = nil }
func (c *Client) IsOver() bool {
	select {
	case <-c.stream.closed:
		return true
	default:
		return false
	}
}

// Over is closed when the channel ends, as with its session.
//
//	<-client.Over()
func (c *Client) Over() <-chan struct{} { return c.stream.closed }

// CreateEmpty creates an empty file with the permissions that the server gives to new
// files, unlike OpenFile, whose files are private. It fails when something is there.
//
//	err := client.CreateEmpty("/srv/app/.env.example")
func (c *Client) CreateEmpty(path string) error {
	defer c.creator.leaveMode(path)()
	file, err := c.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return err
	}
	return file.Close()
}

// ReadDirUpTo lists a folder until the server sent about limit bytes. It then returns
// what came so far, with ErrTooLong.
//
//	entries, err := client.ReadDirUpTo(ctx, "/var/spool", 32<<20)
func (c *Client) ReadDirUpTo(ctx context.Context, path string, limit int64) ([]os.FileInfo, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	defer c.stream.callAfter(limit, func() { cancel(ErrTooLong) })()
	entries, err := c.ReadDirContext(ctx, path)
	if err != nil && ctx.Err() != nil {
		return entries, context.Cause(ctx)
	}
	return entries, err
}

// PartName returns a new name for a file that is written beside the one it becomes.
//
//	part := path.Join(folder, sftpchannel.PartName()) // ".pegasus-….part"
func PartName() string { return ".pegasus-" + rand.Text() + ".part" }
