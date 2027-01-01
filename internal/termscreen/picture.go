package termscreen

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Color is a color that a program chose: empty for the one of the terminal, a number from 0
// to 15 for one of the theme, or six hexadecimal digits such as "#12161f".
//
//	termscreen.Color("4") // the blue of the theme
type Color string

// Style is how a cell looks.
//
//	termscreen.Style{Background: "6", IsBold: true}
type Style struct {
	Foreground   Color `json:"foreground"`
	Background   Color `json:"background"`
	IsBold       bool  `json:"isBold"`
	IsFaint      bool  `json:"isFaint"`
	IsItalic     bool  `json:"isItalic"`
	IsUnderlined bool  `json:"isUnderlined"`
	// IsReversed swaps the two colors.
	IsReversed bool `json:"isReversed"`
}

// cell is one character and the one or two columns it takes.
type cell struct {
	text  string
	width int
	style Style
}

// unreadableText stands for a cell with nothing in it that one could see.
const unreadableText = "\ufffd"

// Picture is what a screen shows at one moment. Its methods change nothing in it.
//
//	picture, err := screen.Look()
type Picture struct {
	Columns, Rows int
	// CursorRow and CursorColumn count from 1.
	CursorRow, CursorColumn int
	// IsCursorShown is false for a program that hides it, as htop does.
	IsCursorShown bool
	lines         [][]cell
}

func pictureOf(emulator *cvt.Emulator) Picture {
	at := emulator.CursorPosition()
	picture := Picture{
		Columns: emulator.Width(), Rows: emulator.Height(), CursorRow: at.Y + 1, CursorColumn: at.X + 1,
		IsCursorShown: !emulator.CursorHidden(),
	}
	for row := range picture.Rows {
		picture.lines = append(picture.lines, lineOf(emulator, row, picture.Columns))
	}
	return picture
}

func lineOf(emulator *cvt.Emulator, row, columns int) []cell {
	line := make([]cell, 0, columns)
	for column := 0; column < columns; {
		drawn := cellOf(emulator.CellAt(column, row))
		line = append(line, drawn)
		column += drawn.width
	}
	return line
}

func cellOf(drawn *uv.Cell) cell {
	if drawn == nil {
		return cell{text: " ", width: 1}
	}
	return cell{text: seenText(drawn.Content), width: max(1, drawn.Width), style: styleOf(drawn.Style)}
}

// seenText leaves out what nobody sees or what turns the text around: the user approves by
// what they read.
func seenText(content string) string {
	if content == "" {
		return " "
	}
	seen := strings.Map(func(char rune) rune {
		if !unicode.IsPrint(char) || unicode.In(char, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) {
			return -1
		}
		return char
	}, content)
	if seen == "" {
		return unreadableText
	}
	return seen
}

func styleOf(style uv.Style) Style {
	has := func(attribute uint8) bool { return style.Attrs&attribute != 0 }
	return Style{
		Foreground: colorOf(style.Fg), Background: colorOf(style.Bg),
		IsBold: has(uv.AttrBold), IsFaint: has(uv.AttrFaint), IsItalic: has(uv.AttrItalic),
		IsUnderlined: style.Underline != uv.UnderlineNone, IsReversed: has(uv.AttrReverse),
	}
}

// themeColors is how many of the numbered colors belong to the theme.
const themeColors = 16

func colorOf(chosen color.Color) Color {
	switch number := chosen.(type) {
	case nil:
		return ""
	case ansi.BasicColor:
		return Color(strconv.Itoa(int(number)))
	case ansi.IndexedColor:
		if number < themeColors {
			return Color(strconv.Itoa(int(number)))
		}
	}
	red, green, blue, _ := chosen.RGBA()
	return Color(fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8))
}

// Text returns the rows from the top, without blanks at their ends and without the empty rows
// under the last one.
//
//	page := picture.Text()
func (p Picture) Text() string {
	rows := make([]string, 0, len(p.lines))
	for row := range p.lines {
		rows = append(rows, p.RowText(row+1))
	}
	return strings.TrimRight(strings.Join(rows, "\n"), "\n")
}

// RowText returns one row, counted from 1, without blanks at its end. It is empty for a row
// that does not exist.
//
//	line := picture.RowText(picture.CursorRow)
func (p Picture) RowText(row int) string {
	if row < 1 || row > len(p.lines) {
		return ""
	}
	return strings.TrimRight(textOf(p.lines[row-1]), " ")
}

func textOf(cells []cell) string {
	text := strings.Builder{}
	for _, drawn := range cells {
		text.WriteString(drawn.text)
	}
	return text.String()
}

// BeforeCursor returns what stands left of the cursor in its row, blanks included.
//
//	line := picture.BeforeCursor() + input.Text
func (p Picture) BeforeCursor() string {
	if p.CursorRow < 1 || p.CursorRow > len(p.lines) {
		return ""
	}
	line, column := p.lines[p.CursorRow-1], 1
	for index, drawn := range line {
		if column >= p.CursorColumn {
			return textOf(line[:index])
		}
		column += drawn.width
	}
	return textOf(line)
}

// IsSame tells whether both show the same, cursor and colors included.
//
//	hasChanged := !now.IsSame(before)
func (p Picture) IsSame(other Picture) bool {
	return p.Columns == other.Columns && p.Rows == other.Rows &&
		p.CursorRow == other.CursorRow && p.CursorColumn == other.CursorColumn && p.IsCursorShown == other.IsCursorShown &&
		slices.EqualFunc(p.lines, other.lines, slices.Equal[[]cell])
}
