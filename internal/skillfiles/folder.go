package skillfiles

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

const (
	// MaxPageBytes is how much text one look returns. Claude Code refuses the answer of a
	// tool above 25,000 tokens.
	MaxPageBytes = 40_000
	// MaxListed is how many files one look names.
	MaxListed = 300
)

// Folder is where the files of one skill are.
//
//	page, err := folder.Look("references/mysql.md", 0)
type Folder struct {
	// path and boundary have no links in them. Nothing outside boundary is read.
	path, boundary string
}

func openFolder(path string) (Folder, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Folder{}, fmt.Errorf("%w: %q", ErrNoFolder, filepath.Base(path))
	}
	return Folder{path: real, boundary: real}, nil
}

// Page is what a look at a path shows: the files of a folder or a piece of a text.
//
//	skillfiles.Page{Text: "# MySQL\n", Next: 0}
type Page struct {
	// Files are the ones in a folder and below it, as paths from the folder of the skill.
	Files []string
	// IsCut is set when there are more than MaxListed.
	IsCut bool
	Text  string
	// Next is where the text goes on, and 0 at its end.
	Next int
}

// Look reads the text at path from the byte offset on, or lists a folder. path begins at
// the folder of the skill, which an empty one stands for, or is absolute. It fails with
// ErrNoFile, or as attachment.Read does for a key, a password file and what is no text.
//
//	page, err := folder.Look("", 0) // page.Files: "SKILL.md", "scripts/check.sh"
func (f Folder) Look(path string, offset int) (Page, error) {
	real, err := f.resolve(path)
	if err != nil {
		return Page{}, err
	}
	info, err := os.Stat(real)
	if err != nil {
		return Page{}, fmt.Errorf("%w: %q", ErrNoFile, path)
	}
	if info.IsDir() {
		return f.list(real), nil
	}
	return readPage(real, offset)
}

// resolve follows every link before it compares, so none leads out.
func (f Folder) resolve(path string) (string, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(f.path, path)
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil || !isWithin(real, f.boundary) || f.isSkipped(real) {
		return "", fmt.Errorf("%w: %q", ErrNoFile, path)
	}
	return real, nil
}

func (f Folder) isSkipped(real string) bool {
	below := strings.Split(strings.TrimPrefix(real, f.boundary), string(filepath.Separator))
	return slices.ContainsFunc(below, func(name string) bool { return slices.Contains(skippedFolders, name) })
}

func (f Folder) list(folder string) Page {
	page := Page{Files: []string{}}
	_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil // What cannot be read is not listed.
		case entry.IsDir() && slices.Contains(skippedFolders, entry.Name()):
			return fs.SkipDir
		case entry.IsDir():
			return nil
		case len(page.Files) == MaxListed:
			page.IsCut = true
			return fs.SkipAll
		}
		if name, err := filepath.Rel(f.path, path); err == nil {
			page.Files = append(page.Files, name)
		}
		return nil
	})
	return page
}

func readPage(path string, offset int) (Page, error) {
	content, err := attachment.Read(path)
	if err != nil {
		return Page{}, err
	}
	if content.Kind != attachment.KindText {
		return Page{}, attachment.ErrKind
	}
	return pageOf(string(content.Data), offset), nil
}

// pageOf cuts between letters, and after a line when there is one.
func pageOf(text string, offset int) Page {
	start := min(max(offset, 0), len(text))
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}
	rest := text[start:]
	if len(rest) <= MaxPageBytes {
		return Page{Text: rest}
	}
	end := MaxPageBytes
	for !utf8.RuneStart(rest[end]) {
		end--
	}
	if line := strings.LastIndexByte(rest[:end], '\n'); line >= 0 {
		end = line + 1
	}
	return Page{Text: rest[:end], Next: start + end}
}
