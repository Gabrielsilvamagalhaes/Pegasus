// Package attachment reads the files that the user gives the agent of the chat to look
// at: images, PDFs and text. It keeps their content in memory alone, refuses what looks
// like a key or a password file, and never puts a content in an error.
package attachment

import (
	"crypto/rand"
	"errors"
)

// ID identifies an attached file while the application runs.
//
//	content, err := shelf.Get([]attachment.ID{file.ID})
type ID string

// Kind is how the agent reads a file.
//
//	if file.Kind == attachment.KindImage { showPicture(file) }
type Kind string

// The kinds of files the agent can read.
const (
	KindImage Kind = "image"
	KindPDF   Kind = "pdf"
	KindText  Kind = "text"
)

// Limits of what can be attached. Those of images and PDFs keep a request below what the
// API takes (128 MB, in base64) and a text from filling the context.
const (
	MaxFiles      = 10
	MaxBytes      = 20 << 20
	MaxTextBytes  = 256 << 10
	MaxTotalBytes = 60 << 20
)

// Why a file is not attached.
var (
	// ErrSecret means that the name or the content is that of a key or a password file.
	ErrSecret = errors.New("looks like a key or a password file")
	// ErrKind means neither an image, nor a PDF, nor text.
	ErrKind = errors.New("unreadable kind of file: expected PNG, JPEG, WebP, GIF, PDF or text")
	// ErrTextTooLarge means more than MaxTextBytes of text.
	ErrTextTooLarge = errors.New("text file too large")
	// ErrTooLarge means an image or a PDF of more than MaxBytes.
	ErrTooLarge = errors.New("file too large")
	// ErrEmpty means a file without content.
	ErrEmpty = errors.New("empty file: expected content")
	// ErrUnusable means that there is no plain file to read.
	ErrUnusable = errors.New("file cannot be read")
	// ErrTooMany means more than MaxFiles for one message.
	ErrTooMany = errors.New("too many files for one message")
	// ErrTotalTooLarge means more than MaxTotalBytes for one message.
	ErrTotalTooLarge = errors.New("files of one message too large together")
	// ErrGone means that the content is not kept anymore.
	ErrGone = errors.New("attached file not found: expected one that was not sent or removed")
)

// File is what is told and kept of an attached file. The content is not part of it.
//
//	attachment.File{ID: id, Name: "disk.png", Kind: attachment.KindImage, Size: 48211}
type File struct {
	ID   ID     `json:"id"`
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	// Size is in bytes.
	Size int64 `json:"size"`
}

// Content is an attached file as it was when the user attached it.
//
//	content, err := attachment.Read("/home/me/disk.png")
type Content struct {
	File
	// MediaType is one the API of the model takes, such as "image/png".
	MediaType string
	// Path is where the file is on this computer, and empty for what was pasted.
	Path string
	Data []byte
}

func newContent(name string, form form, data []byte) Content {
	return Content{
		File:      File{ID: ID(rand.Text()), Name: name, Kind: form.kind, Size: int64(len(data))},
		MediaType: form.mediaType, Data: data,
	}
}
