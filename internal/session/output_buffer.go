package session

import (
	"slices"
	"strings"
)

// How much of the output of a command is kept and given out at once. A command
// that prints without end must not fill the memory of the user's machine, nor
// the context of the agent.
const (
	// OutputPageLines is how many lines one page holds at most.
	OutputPageLines = 200
	maxPageBytes    = 32 * 1024
	maxKeptLines    = 10_000
	maxKeptBytes    = 1 << 20
	// maxLineRunes is where a line is cut in two, for output without line ends.
	maxLineRunes = 32 * 1024
	// maxBlankColumns is how far right of the text the cursor moves. Terminals
	// are not wider, and each column passed over costs a blank.
	maxBlankColumns = 512
)

// OutputPage is a run of lines of the output of a command, as clean text: no
// escape sequences, and lines that were drawn over read as they ended up.
// Lines count from 1. FirstLine and LastLine are 0 when the page has none.
//
//	if page.FirstLine > page.OldestLine { offer(page.FirstLine) }
type OutputPage struct {
	Text       string
	FirstLine  int
	LastLine   int
	TotalLines int
	// OldestLine is the first line still kept. Those before it are gone.
	OldestLine int
}

// outputBuffer turns raw terminal output into lines. The zero value is empty.
type outputBuffer struct {
	escapes escapeFilter
	// lines are the finished ones that are still kept, after dropped others.
	lines     []string
	dropped   int
	keptBytes int
	// cells is the line being drawn, and column where the next rune goes.
	cells  []rune
	column int
	// blank is how many cells at the start of the line are known to be erased.
	blank int
	// touched counts the cells ever written, which is the work done.
	touched int
	// styles is nil where only the text counts.
	styles *lineStyles
}

func (b *outputBuffer) write(raw []byte) { b.escapes.feed(raw, b) }

// page returns the lines that end right before the line before, or the last
// ones when before is 0. It holds as many as the limits allow, at least one.
func (b *outputBuffer) page(before int) OutputPage {
	lines := b.lines
	if len(b.cells) > 0 {
		lines = append(slices.Clip(lines), string(b.cells))
	}
	if len(lines) == 0 {
		return OutputPage{}
	}
	page := OutputPage{TotalLines: b.dropped + len(lines), OldestLine: b.dropped + 1}
	end := len(lines)
	if before > 0 {
		end = min(end, max(0, before-1-b.dropped))
	}
	start := pageStart(lines[:end])
	if start < end {
		page.Text = strings.Join(lines[start:end], "\n")
		page.FirstLine, page.LastLine = b.dropped+start+1, b.dropped+end
	}
	return page
}

func pageStart(lines []string) int {
	start, size := len(lines), 0
	for start > 0 && len(lines)-start < OutputPageLines {
		size += len(lines[start-1]) + 1
		if size > maxPageBytes && start < len(lines) {
			break
		}
		start--
	}
	return start
}

// put draws a rune over the one in its place, as a terminal does.
func (b *outputBuffer) put(char rune) {
	if b.column >= maxLineRunes {
		b.endLine()
	}
	b.padTo(b.column + 1)
	b.cells[b.column] = char
	b.styles.put(b.column)
	b.touched++
	b.blank = min(b.blank, b.column)
	b.column++
}

func (b *outputBuffer) padTo(length int) {
	for len(b.cells) < length {
		b.cells = append(b.cells, ' ')
		b.touched++
	}
}

func (b *outputBuffer) endLine() {
	line := string(b.cells)
	b.styles.endLine()
	b.cells, b.column, b.blank = b.cells[:0], 0, 0
	b.lines = append(b.lines, line)
	b.keptBytes += len(line) + 1
	for len(b.lines) > maxKeptLines || b.keptBytes > maxKeptBytes {
		b.keptBytes -= len(b.lines[0]) + 1
		b.lines[0] = ""
		b.lines = b.lines[1:]
		b.dropped++
	}
}

func (b *outputBuffer) moveTo(column int) {
	b.column = min(max(0, column), max(len(b.cells), maxBlankColumns-1))
}

// erase blanks part of the line: 0 from the cursor on, 1 up to it, 2 all.
func (b *outputBuffer) erase(part int) {
	b.styles.erase(part, b.column)
	switch part {
	case 0:
		b.cells = b.cells[:min(b.column, len(b.cells))]
	case 1:
		end := min(b.column+1, len(b.cells))
		for index := b.blank; index < end; index++ {
			b.cells[index] = ' '
			b.touched++
		}
		b.blank = max(b.blank, end)
	case 2:
		b.cells = b.cells[:0]
	}
	b.blank = min(b.blank, len(b.cells))
}
