package attachment

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// Read returns the content of the file at path, which the user chose. A link counts for
// the file it leads to.
//
//	content, err := attachment.Read("/home/me/disk.png")
func Read(path string) (Content, error) {
	name := filepath.Base(path)
	if isSecretName(name) || leadsToSecret(path) {
		return Content{}, ErrSecret
	}
	data, size, err := readPlain(path)
	if err != nil {
		return Content{}, err
	}
	content, err := classify(name, data, size)
	content.Path = path
	return content, err
}

// FromBytes returns the content of a file that was pasted, which has no path here.
//
//	content, err := attachment.FromBytes("Pasted image", png)
func FromBytes(name string, data []byte) (Content, error) {
	if isSecretName(name) {
		return Content{}, ErrSecret
	}
	return classify(name, data, int64(len(data)))
}

func leadsToSecret(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	return err == nil && isSecretName(filepath.Base(real))
}

// readPlain reads one byte more than fits at most, and tells how large the file is. It
// does not wait for a pipe that nobody writes to.
func readPlain(path string) ([]byte, int64, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if !info.Mode().IsRegular() {
		return nil, 0, fmt.Errorf("%w: %q: expected a plain file", ErrUnusable, path)
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	return data, max(info.Size(), int64(len(data))), nil
}

// classify takes the beginning of a file that has size bytes.
func classify(name string, data []byte, size int64) (Content, error) {
	if len(data) == 0 {
		return Content{}, ErrEmpty
	}
	if found, isBinary := binaryFormOf(data); isBinary {
		if size > MaxBytes {
			return Content{}, &SizeError{Size: size, Limit: MaxBytes, cause: ErrTooLarge}
		}
		return newContent(name, found, data), nil
	}
	return classifyText(name, data, size)
}

func classifyText(name string, data []byte, size int64) (Content, error) {
	text, isText := readableText(data)
	switch {
	case !isText:
		return Content{}, ErrKind
	case holdsPrivateKey(text):
		return Content{}, ErrSecret
	case size > MaxTextBytes:
		return Content{}, &SizeError{Size: size, Limit: MaxTextBytes, cause: ErrTextTooLarge}
	}
	content := newContent(name, textForm, text)
	content.Size = size
	return content, nil
}

// SizeError is ErrTooLarge or ErrTextTooLarge with the size of the file, in bytes.
//
//	if tooLarge, isSize := errors.AsType[*attachment.SizeError](err); isSize { say(tooLarge.Size) }
type SizeError struct {
	Size  int64
	Limit int64
	cause error
}

// Error implements error.
//
//	message := err.Error() // "text file too large: 300000 bytes: expected at most 262144"
func (e *SizeError) Error() string {
	return fmt.Sprintf("%v: %d bytes: expected at most %d", e.cause, e.Size, e.Limit)
}

// Unwrap returns the sentinel error.
//
//	errors.Is(err, attachment.ErrTooLarge)
func (e *SizeError) Unwrap() error { return e.cause }
