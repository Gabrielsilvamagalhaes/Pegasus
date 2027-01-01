package termscreen

import (
	"slices"
	"strings"
)

// stretch is a part of the text of all rows, in bytes.
type stretch struct{ start, end int }

// Hide returns the picture with stars in place of the letters of each secret. It finds one that
// goes on at the start of the next row, and none that a program broke up in another way. Empty
// ones are nothing to hide.
//
//	picture = picture.Hide([]string{string(password)})
func (p Picture) Hide(secrets []string) Picture {
	text := strings.Builder{}
	for _, line := range p.lines {
		text.WriteString(textOf(line))
	}
	hidden := []stretch{}
	for _, secret := range secrets {
		hidden = append(hidden, placesOf(text.String(), secret)...)
	}
	if len(hidden) > 0 {
		p.lines = starred(p.lines, hidden)
	}
	return p
}

// placesOf also finds the places that overlap.
func placesOf(text, wanted string) []stretch {
	places := []stretch{}
	if wanted == "" {
		return places
	}
	for from := 0; ; {
		at := strings.Index(text[from:], wanted)
		if at < 0 {
			return places
		}
		places = append(places, stretch{start: from + at, end: from + at + len(wanted)})
		from += at + 1
	}
}

func starred(lines [][]cell, hidden []stretch) [][]cell {
	starred, offset := make([][]cell, 0, len(lines)), 0
	for _, line := range lines {
		shown := slices.Clone(line)
		for index, drawn := range line {
			letter := stretch{start: offset, end: offset + len(drawn.text)}
			offset = letter.end
			if slices.ContainsFunc(hidden, letter.meets) {
				shown[index].text = strings.Repeat("*", drawn.width)
			}
		}
		starred = append(starred, shown)
	}
	return starred
}

func (s stretch) meets(other stretch) bool { return s.start < other.end && other.start < s.end }
