package termscreen

import "strings"

// Span is a stretch of a row that looks the same all over, ready to be shown.
//
//	termscreen.Span{Text: "INSERT", Style: termscreen.Style{IsBold: true}}
type Span struct {
	Text string `json:"text"`
	Style
	// IsCursor is set for the one character that the cursor is at.
	IsCursor bool `json:"isCursor"`
}

// Spans returns every row as the program drew it, without the blanks at its end. The cursor is
// in it where one sees it.
//
//	for _, row := range picture.Spans() { draw(row) }
func (p Picture) Spans() [][]Span {
	rows := make([][]Span, 0, len(p.lines))
	for index, line := range p.lines {
		cursor := 0
		if p.IsCursorShown && p.CursorRow == index+1 {
			cursor = p.CursorColumn
		}
		rows = append(rows, spansOf(line, cursor))
	}
	return rows
}

// spansOf takes the column of the cursor, or 0 for a row without it.
func spansOf(line []cell, cursor int) []Span {
	spans, column := []Span{}, 1
	for _, drawn := range line {
		isCursor := cursor >= column && cursor < column+drawn.width
		spans = withCell(spans, Span{Text: drawn.text, Style: drawn.style, IsCursor: isCursor})
		column += drawn.width
	}
	return withoutBlankEnd(spans)
}

func withCell(spans []Span, next Span) []Span {
	last := len(spans) - 1
	if last < 0 || spans[last].Style != next.Style || spans[last].IsCursor != next.IsCursor {
		return append(spans, next)
	}
	spans[last].Text += next.Text
	return spans
}

func withoutBlankEnd(spans []Span) []Span {
	last := len(spans) - 1
	if last < 0 || spans[last].IsCursor || spans[last].Style != (Style{}) {
		return spans
	}
	if spans[last].Text = strings.TrimRight(spans[last].Text, " "); spans[last].Text == "" {
		return spans[:last]
	}
	return spans
}
