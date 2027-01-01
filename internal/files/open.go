package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// MaxTextBytes is the largest file that is opened as text.
const MaxTextBytes = 2 << 20

// firstRead is how much is read at least of a file that says it is empty, as those of
// /proc do.
const firstRead = 4 << 10

// Version stands for the content of a file at one time. It is opaque: take it from Open,
// Save or a "files.changed" failure, and give it back to Save.
//
//	saved, err := browser.Save(ctx, id, path, text, opened.Version)
type Version string

// NoFile is the version of a file that is not there.
//
//	saved, err := browser.Save(ctx, id, path, text, files.NoFile)
const NoFile Version = "none"

func versionOf(content []byte) Version {
	digest := sha256.Sum256(content)
	return Version(fmt.Sprintf("%d-%s", len(content), hex.EncodeToString(digest[:])))
}

// versionOfLarge is for what is not read whole.
func versionOfLarge(info fs.FileInfo) Version {
	return VersionOfLarge(info.Size(), info.ModTime())
}

// OpenedFile is the text of a file exactly as it is on the server, with its byte order
// mark, line ends and missing last line end.
//
//	opened, err := browser.Open(ctx, id, "/etc/nginx/nginx.conf")
type OpenedFile struct {
	Path    string  `json:"path"`
	Text    string  `json:"text"`
	Version Version `json:"version"`
	// LockedBy names the owner of a file that the user of the session surely cannot
	// write. It is empty for any other, and when nobody can tell.
	LockedBy string `json:"lockedBy"`
}

// Open reads a text file. It fails with ErrNotAFile, ErrTooLarge or ErrNotText.
//
//	opened, err := browser.Open(ctx, id, "/etc/nginx/nginx.conf")
func (b *Browser) Open(ctx context.Context, id session.ID, target string) (OpenedFile, error) {
	if err := checkPath(target); err != nil {
		return OpenedFile{}, err
	}
	opened := OpenedFile{Path: target}
	err := b.work(ctx, id, lookLimit, target, func(ctx context.Context, server *sftpchannel.Client) error {
		info, err := server.Stat(target)
		if err != nil {
			return err
		}
		content, err := readText(ctx, server, target, info)
		opened.Text, opened.Version = string(content), versionOf(content)
		opened.LockedBy = b.lockedBy(id, server, info)
		return err
	})
	if err != nil {
		return OpenedFile{}, err
	}
	return opened, nil
}

func readText(ctx context.Context, server *sftpchannel.Client, target string, info fs.FileInfo) ([]byte, error) {
	content, err := readUpToLimit(ctx, server, target, info)
	if err != nil {
		return nil, err
	}
	if !linediff.IsText(content) {
		return nil, failed("not_text", target, ErrNotText).with("size", fmt.Sprint(len(content)))
	}
	return content, nil
}

// readUpToLimit looks at info before opening, because opening a pipe holds the server up.
func readUpToLimit(ctx context.Context, server *sftpchannel.Client, target string, info fs.FileInfo) ([]byte, error) {
	if !info.Mode().IsRegular() {
		return nil, failed("not_a_file", target, ErrNotAFile)
	}
	if info.Size() > MaxTextBytes {
		return nil, tooLarge(target, info.Size())
	}
	file, err := server.Open(target)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	content, err := readAll(ctx, file, max(info.Size(), firstRead))
	if err != nil {
		return nil, err
	}
	if len(content) > MaxTextBytes {
		return nil, tooLarge(target, int64(len(content)))
	}
	return content, nil
}

// readAll asks for the whole of the expected size at once, and goes on when there is
// more, up to one byte over the limit.
func readAll(ctx context.Context, file io.Reader, expected int64) ([]byte, error) {
	content := make([]byte, 0, expected+1)
	for len(content) <= MaxTextBytes {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		if len(content) == cap(content) {
			content = append(content, 0)[:len(content)]
		}
		count, err := file.Read(content[len(content):cap(content)])
		content = content[:len(content)+count]
		if errors.Is(err, io.EOF) {
			return content, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return content, nil
}
