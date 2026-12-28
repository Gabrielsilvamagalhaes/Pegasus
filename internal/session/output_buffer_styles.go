package session

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// cellStyle is how a letter looks: the colours and effects as the program chose them, in
// one text for each. The zero value is a plain one.
type cellStyle struct {
	foreground, background string
	// effects has a bit for each number from 1 to 9, such as 7 for reverse video.
	effects uint16
	// others are the numbers that mean something else, each once.
	others string
}

// maxOtherStyles is more than there are.
const maxOtherStyles = 64

const reverseVideo = 7

func (c cellStyle) isReversed() bool { return c.effects&(1<<reverseVideo) != 0 }

// lineStyles follows how the last lines of a terminal look, and what moves the cursor or
// the lines in ways that an outputBuffer does not follow. An answer to a menu is about the
// entry that is marked, and a program can mark another one without a change of the text
// (issue #21). A nil one follows nothing.
type lineStyles struct {
	pen cellStyle
	// cells belong to the line being drawn, and ended to the last lines before it.
	cells []cellStyle
	ended [][]cellStyle
	// unfollowed counts what can change the screen in any other way.
	unfollowed int
}

func (l *lineStyles) put(column int) {
	if l == nil {
		return
	}
	for len(l.cells) <= column {
		l.cells = append(l.cells, cellStyle{})
	}
	l.cells[column] = l.pen
}

func (l *lineStyles) endLine() {
	if l == nil {
		return
	}
	l.ended = append(l.ended, slices.Clone(l.cells))
	l.ended, l.cells = l.ended[max(0, len(l.ended)-inputScreenLines):], l.cells[:0]
}

// erase is that of outputBuffer. A colour behind the letters fills what is erased.
func (l *lineStyles) erase(part, column int) {
	if l == nil {
		return
	}
	if l.pen.background != "" {
		l.unfollowed++
	}
	at := min(column, len(l.cells))
	switch part {
	case 0:
		l.cells = l.cells[:at]
	case 1:
		clear(l.cells[:min(column+1, len(l.cells))])
	case 2:
		l.cells = l.cells[:0]
	}
}

// choose reads the parameters of the sequence that ends in "m".
func (l *lineStyles) choose(parameters string) {
	if strings.ContainsAny(parameters, "<=>?") {
		return // not about the look
	}
	numbers := strings.Split(parameters, ";")
	for len(numbers) > 0 {
		numbers = l.pen.take(numbers)
	}
	if len(parameters) >= maxParameters || len(l.pen.others) > maxOtherStyles {
		l.pen.others = ""
		l.unfollowed++
	}
}

// take returns what is left after the first choice.
func (c *cellStyle) take(numbers []string) (rest []string) {
	number, err := strconv.Atoi(numbers[0])
	isReset := numbers[0] == "" || number == 0 && err == nil
	switch {
	case isReset:
		*c = cellStyle{}
	case number == 38 || number == 48:
		return c.takeColour(number, numbers[1:])
	case !c.takeEffect(number) && !c.takeBasicColour(number, numbers[0]) && !strings.Contains(c.others, ","+numbers[0]+","):
		c.others += "," + numbers[0] + ","
	}
	return numbers[1:]
}

func (c *cellStyle) takeEffect(number int) (isEffect bool) {
	switch {
	case number >= 1 && number <= 9:
		c.effects |= 1 << number
	case number == 22:
		c.effects &^= 1<<1 | 1<<2
	case number >= 23 && number <= 29:
		c.effects &^= 1 << (number - 20)
	default:
		return false
	}
	return true
}

func (c *cellStyle) takeBasicColour(number int, text string) (isColour bool) {
	switch {
	case number == 39:
		c.foreground = ""
	case number == 49:
		c.background = ""
	case number >= 40 && number <= 47 || number >= 100 && number <= 107:
		c.background = text
	case number >= 30 && number <= 37 || number >= 90 && number <= 97:
		c.foreground = text
	default:
		return false
	}
	return true
}

// takeColour reads the numbers behind 38 and 48: "5;n" or "2;r;g;b".
func (c *cellStyle) takeColour(number int, numbers []string) (rest []string) {
	length := 0
	if len(numbers) > 0 {
		length = map[string]int{"5": 2, "2": 4}[numbers[0]]
	}
	length = min(length, len(numbers))
	colour := strings.Join(numbers[:length], ";")
	if number == 38 {
		c.foreground = colour
	} else {
		c.background = colour
	}
	return numbers[length:]
}

// screenModes change the whole screen, or where on it things go.
var screenModes = []string{"3", "4", "5", "6", "47", "1047", "1048", "1049"}

// noteControl takes the choice of a style, and counts the sequences that move the cursor
// to another line, or lines and letters to another place, and those of screenModes.
func (l *lineStyles) noteControl(end byte, parameters string) {
	switch {
	case l == nil:
	case end == 'm':
		l.choose(parameters)
	case end == 'h' || end == 'l':
		modes := strings.Split(strings.TrimPrefix(parameters, "?"), ";")
		if slices.ContainsFunc(modes, func(mode string) bool { return slices.Contains(screenModes, mode) }) {
			l.unfollowed++
		}
	case strings.IndexByte("@ABEFHIJLMPSTXZ`abdefpru", end) >= 0:
		l.unfollowed++
	}
}

// noteEscape counts those without a "[": save and restore the cursor, move by a line,
// and reset.
func (l *lineStyles) noteEscape(end byte) {
	if l != nil && strings.IndexByte("78DEMc", end) >= 0 {
		l.unfollowed++
	}
}

// noteString counts the ones that change what a colour looks like.
func (l *lineStyles) noteString(command string) {
	number, err := strconv.Atoi(strings.Trim(command, "];"))
	isColour := err == nil && (number == 4 || number == 5 || number >= 10 && number <= 19 || number >= 104 && number <= 119)
	if l != nil && strings.HasPrefix(command, "]") && isColour {
		l.unfollowed++
	}
}

// look returns a text that is the same as long as all of it looks the same.
func (l *lineStyles) look() string {
	look := strings.Builder{}
	fmt.Fprintf(&look, "%d", l.unfollowed)
	for _, line := range append(slices.Clone(l.ended), l.cells) {
		look.WriteByte('\n')
		eachStyle(line, func(style cellStyle, start, end int) {
			if style != (cellStyle{}) {
				fmt.Fprintf(&look, "%d-%d:%s/%s/%d/%s ", start, end, style.foreground, style.background, style.effects, style.others)
			}
		})
	}
	return look.String()
}

// eachStyle calls visit for every stretch of one style.
func eachStyle(line []cellStyle, visit func(style cellStyle, start, end int)) {
	for start := 0; start < len(line); {
		end := start + 1
		for end < len(line) && line[end] == line[start] {
			end++
		}
		visit(line[start], start, end)
		start = end
	}
}

// reversed returns the stretches in reverse video, by which a menu shows the entry it is
// at, out of the last lines of the buffer. Each is part of one line.
func (b *outputBuffer) reversed() []string {
	if b.styles == nil {
		return nil
	}
	ended := b.styles.ended[max(0, len(b.styles.ended)-len(b.lines)):]
	if len(b.cells) > 0 && len(ended) == inputScreenLines {
		ended = ended[1:]
	}
	marked := []string{}
	for index, line := range b.lines[len(b.lines)-len(ended):] {
		marked = append(marked, reversedIn([]rune(line), ended[index])...)
	}
	return append(marked, reversedIn(b.cells, b.styles.cells)...)
}

// reversedIn leaves out what is blank, such as a cursor that a program draws itself.
func reversedIn(line []rune, styles []cellStyle) []string {
	marked := []string{}
	eachReversed(styles, func(start, end int) {
		if text := strings.TrimSpace(string(line[min(start, len(line)):min(end, len(line))])); text != "" {
			marked = append(marked, text)
		}
	})
	return marked
}

// eachReversed joins the stretches that differ in their colours alone.
func eachReversed(line []cellStyle, visit func(start, end int)) {
	from := -1
	for column := 0; column <= len(line); column++ {
		isReversed := column < len(line) && line[column].isReversed()
		switch {
		case isReversed && from < 0:
			from = column
		case !isReversed && from >= 0:
			visit(from, column)
			from = -1
		}
	}
}
