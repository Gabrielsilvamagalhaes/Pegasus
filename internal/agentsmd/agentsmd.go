// Package agentsmd keeps one AGENTS.md for each host: the rules of the user that every
// agent reads before it works there. The files are on the computer of the user and never
// on the host, where whoever gets in could write orders for the agent.
package agentsmd

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FileName is the name of the file in the folder of each host.
//
//	filepath.Join(folder, agentsmd.FileName)
const FileName = "AGENTS.md"

// MaxBytes is the longest file an agent gets. Every chat on the host pays for it.
//
//	if len(text) > agentsmd.MaxBytes { refuse() }
const MaxBytes = 16 * 1024

// What can be wrong with a file.
var (
	// ErrTooLong means that the text has more than MaxBytes.
	ErrTooLong = errors.New("AGENTS.md is too long")
	// ErrNotText means that the file is not UTF-8 text.
	ErrNotText = errors.New("AGENTS.md is not text")
	// ErrChanged means that the file is not the one that was read before.
	ErrChanged = errors.New("AGENTS.md changed since it was read")
)

// Version tells one content of a file from another. It is empty without a file.
//
//	if file.Version != seen { tellTheAgent(file) }
type Version string

// File is the AGENTS.md of a host. Text is empty when the host has none.
//
//	file, err := store.Read(ctx, saved.ID)
type File struct {
	HostID   host.ID `json:"hostId"`
	HostName string  `json:"hostName"`
	// Path is where the file is, or would be.
	Path    string  `json:"path"`
	Text    string  `json:"text"`
	Version Version `json:"version"`
}

// HasRules tells whether the file says anything.
//
//	if !file.HasRules() { return }
func (f File) HasRules() bool { return strings.TrimSpace(f.Text) != "" }

func versionOf(text string) Version {
	sum := sha256.Sum256([]byte(text))
	return Version(hex.EncodeToString(sum[:]))
}

func checkText(text string) error {
	if len(text) > MaxBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrTooLong, len(text), MaxBytes)
	}
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return fmt.Errorf("%w: expected UTF-8 without NUL characters", ErrNotText)
	}
	return nil
}
