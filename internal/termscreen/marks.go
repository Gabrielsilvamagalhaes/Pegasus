package termscreen

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	// plainShare is the part of a screen, one in so many cells, over which a background is that
	// of a window or of the screen itself. A marked line has less.
	plainShare = 7
	// minPlainRows keeps the one marked line of a small screen from being plain.
	minPlainRows = 2
	// barStretches is how many marked stretches make a row a bar with the names of keys, as
	// the last one of htop and of nano.
	barStretches = 3
)

// Marked returns what the program draws in reverse video or on a background of its own, by
// which a menu or a list shows the entry it is at, from the top. Bars that name keys are left
// out, and so are stretches without text.
//
//	marked := picture.Marked()
func (p Picture) Marked() []string {
	marked, plain := []string{}, p.plainGrounds()
	for index, line := range p.lines {
		if p.IsCursorShown && index+1 == p.CursorRow {
			line = withMarkedCursor(line, p.CursorColumn, plain)
		}
		if stretches := markedIn(line, plain); len(stretches) < barStretches {
			marked = append(marked, stretches...)
		}
	}
	return marked
}

// ground is what is behind a character.
type ground struct {
	color      Color
	isReversed bool
}

func (s Style) ground() ground {
	if s.IsReversed {
		return ground{color: s.Foreground, isReversed: true}
	}
	return ground{color: s.Background}
}

// plainGrounds returns the most common one and all that cover much of the screen: a dialog
// has a window in one color on a screen in another.
func (p Picture) plainGrounds() map[ground]bool {
	counts := map[ground]int{}
	for _, line := range p.lines {
		for _, drawn := range line {
			counts[drawn.style.ground()] += drawn.width
		}
	}
	most, plain := 0, map[ground]bool{}
	for _, count := range counts {
		most = max(most, count)
	}
	least := max(p.Columns*p.Rows/plainShare, p.Columns*minPlainRows)
	for behind, count := range counts {
		plain[behind] = count == most || count > least
	}
	return plain
}

// withMarkedCursor gives the character under the cursor the ground of a marked neighbor: vim
// leaves it out of the line that it marks, where the cursor of a terminal covers it.
func withMarkedCursor(line []cell, cursor int, plain map[ground]bool) []cell {
	at := indexAt(line, cursor)
	if at == len(line) || strings.TrimSpace(line[at].text) == "" || !plain[line[at].style.ground()] {
		return line
	}
	for _, beside := range []int{at - 1, at + 1} {
		if beside < 0 || beside >= len(line) || plain[line[beside].style.ground()] {
			continue
		}
		line = slices.Clone(line)
		line[at].style = line[beside].style
		return line
	}
	return line
}

// indexAt returns len(line) for a column behind its end.
func indexAt(line []cell, column int) int {
	at := 0
	for ; at < len(line) && line[at].width < column; at++ {
		column -= line[at].width
	}
	return at
}

func markedIn(line []cell, plain map[ground]bool) []string {
	stretches, from := []string{}, -1
	for index := 0; index <= len(line); index++ {
		isMarked := index < len(line) && !plain[line[index].style.ground()]
		if isMarked && from < 0 {
			from = index
		}
		if isMarked || from < 0 {
			continue
		}
		if text := strings.TrimSpace(textOf(line[from:index])); text != "" {
			stretches = append(stretches, text)
		}
		from = -1
	}
	return stretches
}

// Focus returns a text that stays the same while the program is at the same place, although
// it draws new figures: where the cursor is, if one sees it, and the words left of it, and of
// each marked stretch its first column and its words.
//
//	hasMoved := now.Focus() != before.Focus()
func (p Picture) Focus() string {
	parts := []string{}
	if p.IsCursorShown {
		at := strconv.Itoa(p.CursorRow) + ":" + strconv.Itoa(p.CursorColumn)
		parts = append(parts, at+" "+wordsOf(strings.Fields(p.BeforeCursor())))
	}
	for _, text := range p.Marked() {
		fields := strings.Fields(text)
		parts = append(parts, fields[0]+" "+wordsOf(fields[1:]))
	}
	return strings.Join(parts, "\n")
}

// figure matches numbers, sizes, shares and times, and the one letter of a state.
var figure = regexp.MustCompile(`^(?:[-+~<>]?[0-9][0-9.,:/]*(?:[a-zA-Z%]{1,3}[0-9:.]+){0,3}[a-zA-Z%]{0,3}|\pL|[^\pL\pN]+)$`)

func wordsOf(fields []string) string {
	words := []string{}
	for _, field := range fields {
		if !figure.MatchString(field) {
			words = append(words, field)
		}
	}
	return strings.Join(words, " ")
}
