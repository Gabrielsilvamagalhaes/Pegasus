// Package linediff compares two texts line by line, for people to read. It is pure
// logic: values in, values out.
package linediff

import "strings"

// ContextLines is how many unchanged lines are kept around a change.
const ContextLines = 3

// Limits of what a Diff holds, so that it can always be shown. What they leave out is
// counted in Diff.Omitted and Line.Cut.
const (
	MaxLines     = 5000
	MaxLineBytes = 2000
)

// Kind says on which side of the comparison a line is.
//
//	if line.Kind == linediff.Added { paintGreen(line.Text) }
type Kind string

// The kinds of a line.
const (
	Same    Kind = "same"
	Added   Kind = "added"
	Removed Kind = "removed"
)

// Line is one line without its line break. Old and New are its numbers in the two texts,
// from 1, and 0 where it is not in that text.
//
//	linediff.Line{Kind: linediff.Added, New: 3, Text: "listen 443;"}
type Line struct {
	Kind Kind   `json:"kind"`
	Old  int    `json:"old"`
	New  int    `json:"new"`
	Text string `json:"text"`
	// Cut is how many bytes at the end of a long line are left out.
	Cut int `json:"cut"`
	// NoBreak is set for a last line that does not end with a line break.
	NoBreak bool `json:"noBreak"`
}

// Hunk is a stretch of lines that has changes, after Skipped lines that have none.
//
//	for _, hunk := range diff.Hunks { showSkipped(hunk.Skipped); show(hunk.Lines) }
type Hunk struct {
	Skipped int    `json:"skipped"`
	Lines   []Line `json:"lines"`
}

// Diff is how one text became another. Equal texts have no hunks.
//
//	fmt.Printf("+%d -%d", diff.Added, diff.Removed)
type Diff struct {
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Hunks   []Hunk `json:"hunks"`
	// Skipped is how many unchanged lines follow the last hunk.
	Skipped int `json:"skipped"`
	// Omitted is how many lines of the hunks are left out past MaxLines.
	Omitted int `json:"omitted"`
}

// Compare tells how before became after. Texts that differ in too many places are told as
// one replaced stretch, which is true but not the shortest account.
//
//	diff := linediff.Compare("a\nb\n", "a\nc\n")
func Compare(before, after string) Diff {
	old, new := linesOf(before), linesOf(after)
	pairs := commonLines(old, new)
	builder := &hunkBuilder{old: old, new: new, diff: Diff{Hunks: []Hunk{}}}
	builder.walk(pairs)
	return builder.diff
}

// linesOf keeps the line breaks, so that a missing last one is a difference.
func linesOf(text string) []string {
	lines := strings.SplitAfter(text, "\n")
	// After a last line break there is no other line.
	if last := len(lines) - 1; lines[last] == "" {
		return lines[:last]
	}
	return lines
}

// hunkBuilder walks both texts at once.
type hunkBuilder struct {
	old, new         []string
	oldNext, newNext int
	diff             Diff
	kept             int
}

// walk goes through the common lines: what lies between two of them changed.
func (b *hunkBuilder) walk(common []pair) {
	same := []Line{}
	for _, next := range append(common, pair{len(b.old), len(b.new)}) {
		if b.oldNext < next.old || b.newNext < next.new {
			b.openHunk(same)
			same = same[:0]
			b.takeChanges(next)
		}
		if next.old < len(b.old) && next.new < len(b.new) {
			same = append(same, b.line(Same, next.old, next.new))
			b.oldNext, b.newNext = next.old+1, next.new+1
		}
	}
	b.finish(same)
}

// openHunk starts a hunk after the lines same, or goes on with the last one where the
// context of the two would touch.
func (b *hunkBuilder) openHunk(same []Line) {
	isFirst := len(b.diff.Hunks) == 0
	if !isFirst && len(same) <= 2*ContextLines {
		b.keep(same...)
		return
	}
	trailing := 0
	if !isFirst {
		trailing = ContextLines
		b.keep(same[:trailing]...)
	}
	leading := max(trailing, len(same)-ContextLines)
	b.diff.Hunks = append(b.diff.Hunks, Hunk{Skipped: leading - trailing, Lines: []Line{}})
	b.keep(same[leading:]...)
}

func (b *hunkBuilder) finish(same []Line) {
	if len(b.diff.Hunks) == 0 {
		b.diff.Skipped = len(same)
		return
	}
	trailing := min(ContextLines, len(same))
	b.keep(same[:trailing]...)
	b.diff.Skipped = len(same) - trailing
}

// takeChanges puts what was removed before what was added.
func (b *hunkBuilder) takeChanges(until pair) {
	for ; b.oldNext < until.old; b.oldNext++ {
		b.keep(b.line(Removed, b.oldNext, -1))
		b.diff.Removed++
	}
	for ; b.newNext < until.new; b.newNext++ {
		b.keep(b.line(Added, -1, b.newNext))
		b.diff.Added++
	}
}

func (b *hunkBuilder) keep(lines ...Line) {
	hunk := &b.diff.Hunks[len(b.diff.Hunks)-1]
	for _, line := range lines {
		if b.kept == MaxLines {
			b.diff.Omitted++
			continue
		}
		hunk.Lines = append(hunk.Lines, line)
		b.kept++
	}
}

// line describes the line at the two indexes, of which one is -1 where it is not there.
func (b *hunkBuilder) line(kind Kind, old, new int) Line {
	text, hasBreak := strings.CutSuffix(b.textAt(old, new), "\n")
	shown := text
	if len(text) > MaxLineBytes {
		shown = strings.ToValidUTF8(text[:MaxLineBytes], "")
	}
	return Line{
		Kind: kind, Old: old + 1, New: new + 1,
		Text: shown, Cut: len(text) - len(shown), NoBreak: !hasBreak,
	}
}

func (b *hunkBuilder) textAt(old, new int) string {
	if new >= 0 {
		return b.new[new]
	}
	return b.old[old]
}
