package linediff

import (
	"bytes"
	"unicode/utf8"
)

// Outcome says whether two versions of a file could be compared by lines, or why not.
//
//	if comparison.Outcome != linediff.Lines { showSizes(comparison) }
type Outcome string

// The outcomes of a comparison.
const (
	Lines Outcome = "lines"
	// NotText means that one of the two is not UTF-8, or has NUL bytes.
	NotText Outcome = "not_text"
	// NotKept means that the content of one of the two is not known.
	NotKept Outcome = "not_kept"
)

// File is one version of a file.
//
//	linediff.File{Exists: true, Size: 3, Content: []byte("ab\n")}
type File struct {
	Exists bool
	Size   int64
	// Content is nil when it is not known, except in an empty file and in none.
	Content []byte
}

func (f File) isKnown() bool { return f.Content != nil || f.Size == 0 || !f.Exists }

// Comparison is how a file changed. A file that is not there has the size -1.
//
//	comparison := linediff.CompareFiles(before, after)
type Comparison struct {
	Outcome    Outcome `json:"outcome"`
	BeforeSize int64   `json:"beforeSize"`
	AfterSize  int64   `json:"afterSize"`
	// Diff is empty unless Outcome is Lines.
	Diff Diff `json:"diff"`
}

// CompareFiles compares two versions of a file. One that is not there has no lines.
//
//	comparison := linediff.CompareFiles(linediff.File{}, linediff.File{Exists: true, Size: 3, Content: []byte("ab\n")})
func CompareFiles(before, after File) Comparison {
	compared := Comparison{
		Outcome: Lines, BeforeSize: before.shownSize(), AfterSize: after.shownSize(), Diff: Diff{Hunks: []Hunk{}},
	}
	switch {
	case !before.isKnown() || !after.isKnown():
		compared.Outcome = NotKept
	case !IsText(before.Content) || !IsText(after.Content):
		compared.Outcome = NotText
	default:
		compared.Diff = Compare(string(before.Content), string(after.Content))
	}
	return compared
}

func (f File) shownSize() int64 {
	if !f.Exists {
		return -1
	}
	return f.Size
}

// IsText tells whether content can be shown as text: it is UTF-8 without NUL bytes.
//
//	linediff.IsText([]byte("caf\u00e9")) // true
func IsText(content []byte) bool {
	return utf8.Valid(content) && bytes.IndexByte(content, 0) < 0
}
