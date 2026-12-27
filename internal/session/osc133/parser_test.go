package osc133_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// parsed is what a stream came apart into: the text between markers, and the
// markers written as "<kind> <exit code or -> <id>".
type parsed struct {
	text    string
	markers []string
}

func describe(marker osc133.Marker) string {
	code := "-"
	if marker.HasNumber {
		code = fmt.Sprint(marker.Number)
	}
	return fmt.Sprintf("%c %s %s", marker.Kind, code, marker.ID)
}

// parse feeds the chunks to one parser. A marker shows in text as "|".
func parse(chunks ...string) parsed {
	parser, result := &osc133.Parser{}, parsed{}
	for _, chunk := range chunks {
		for _, piece := range parser.Parse([]byte(chunk)) {
			if piece.Marker == nil {
				result.text += string(piece.Raw)
				continue
			}
			result.text += "|"
			result.markers = append(result.markers, describe(*piece.Marker))
		}
	}
	return result
}

func expectParsed(t *testing.T, got parsed, text string, markers ...string) {
	t.Helper()
	if got.text != text || !slices.Equal(got.markers, markers) {
		t.Errorf("parsed %q with %q, want %q with %q", got.text, got.markers, text, markers)
	}
}

func TestParse(t *testing.T) {
	long := strings.Repeat("x", 300)
	cases := map[string]struct {
		stream  string
		text    string
		markers []string
	}{
		"nothing":                 {"", "", nil},
		"text without markers":    {"plain\r\ntext", "plain\r\ntext", nil},
		"one command":             {"\x1b]133;C\x07hi\r\n\x1b]133;D;0\x07", "|hi\r\n|", []string{"C - ", "D 0 "}},
		"ended by ST":             {"\x1b]133;A\x1b\\$ ", "|$ ", []string{"A - "}},
		"exit code and id":        {"\x1b]133;D;127;aid=tok\x07", "|", []string{"D 127 tok"}},
		"id without exit code":    {"\x1b]133;D;aid=tok\x07", "|", []string{"D - tok"}},
		"unknown options":         {"\x1b]133;A;cl=m;aid=k;x\x07", "|", []string{"A - k"}},
		"exit code no number":     {"\x1b]133;D;zero\x07", "|", []string{"D - "}},
		"negative exit code":      {"\x1b]133;D;-1\x07", "|", []string{"D - "}},
		"exit code out of range":  {"\x1b]133;D;99999999999999999999\x07", "|", []string{"D - "}},
		"input wanted":            {"\x1b]133;R;aid=k\x07", "|", []string{"R - k"}},
		"prompt lines":            {"\x1b]133;L;2;aid=k\x07", "|", []string{"L 2 k"}},
		"load refused":            {"\x1b]133;F;aid=k\x07", "|", []string{"F - k"}},
		"process of the shell":    {"\x1b]133;P;4242;aid=k\x07", "|", []string{"P 4242 k"}},
		"answer of the shell":     {"\x1b]133;I;1;aid=k\x07", "|", []string{"I 1 k"}},
		"prompt inside output":    {"\x1b]133;C\x07user@web:~$ ls\r\n\x1b]133;D;1\x07", "|user@web:~$ ls\r\n|", []string{"C - ", "D 1 "}},
		"markers in a row":        {"\x1b]133;D;0\x07\x1b]133;A\x07", "||", []string{"D 0 ", "A - "}},
		"other OSC":               {"\x1b]0;title\x07x", "\x1b]0;title\x07x", nil},
		"other OSC, same start":   {"\x1b]1337;A\x07x", "\x1b]1337;A\x07x", nil},
		"other escape sequences":  {"\x1b[31mred\x1b[0m", "\x1b[31mred\x1b[0m", nil},
		"no kind":                 {"\x1b]133;\x07x", "\x1b]133;\x07x", nil},
		"kind of two letters":     {"\x1b]133;DD;0\x07x", "\x1b]133;DD;0\x07x", nil},
		"unknown kind":            {"\x1b]133;Z\x07x", "\x1b]133;Z\x07x", nil},
		"control inside":          {"\x1b]133;D;0\nmore\x07", "\x1b]133;D;0\nmore\x07", nil},
		"never terminated":        {"\x1b]133;D;0;" + long + "\x07", "\x1b]133;D;0;" + long + "\x07", nil},
		"cut short by a marker":   {"\x1b]133;D;0;aid=x\x1b]133;D;5;aid=y\x07", "\x1b]133;D;0;aid=x|", []string{"D 5 y"}},
		"lone escape before one":  {"\x1b\x1b]133;D;5\x07", "\x1b|", []string{"D 5 "}},
		"half ST before a marker": {"\x1b]133;D;0\x1b\x1b]133;D;5\x07", "\x1b]133;D;0\x1b|", []string{"D 5 "}},
		"title cut by a marker":   {"\x1b]0;evil\x1b]133;D;5\x07", "\x1b]0;evil|", []string{"D 5 "}},
		"binary":                  {"\x00\xff\xfe\x1b]133;C\x07\xc3", "\x00\xff\xfe|\xc3", []string{"C - "}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			expectParsed(t, parse(tc.stream), tc.text, tc.markers...)
			// The same stream in two reads, cut at every place.
			for cut := range tc.stream {
				expectParsed(t, parse(tc.stream[:cut], tc.stream[cut:]), tc.text, tc.markers...)
			}
			// And one byte at a time.
			expectParsed(t, parse(strings.Split(tc.stream, "")...), tc.text, tc.markers...)
		})
	}
}

func TestAPartialMarkerIsHeldUntilItIsDecided(t *testing.T) {
	parser := &osc133.Parser{}
	pieces := parser.Parse([]byte("done\x1b]133;D;"))
	if len(pieces) != 1 || string(pieces[0].Raw) != "done" {
		t.Fatalf("Parse() = %+v, want only the text before the marker", pieces)
	}
	if held := parser.Flush(); string(held) != "\x1b]133;D;" {
		t.Errorf("Flush() = %q, want what was held", held)
	}
	if held := parser.Flush(); len(held) != 0 {
		t.Errorf("second Flush() = %q, want nothing", held)
	}
}

func TestTheParserKeepsNothingOfTheChunkItWasGiven(t *testing.T) {
	parser := &osc133.Parser{}
	chunk := []byte("\x1b]133;D;7")
	parser.Parse(chunk)
	copy(chunk, "overwritten")
	pieces := parser.Parse([]byte("\x07"))
	if len(pieces) != 1 || pieces[0].Marker == nil || pieces[0].Marker.Number != 7 {
		t.Errorf("Parse() = %+v, want the marker with exit code 7", pieces)
	}
}
