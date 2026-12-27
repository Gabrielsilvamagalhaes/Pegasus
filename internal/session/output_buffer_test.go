package session

import (
	"fmt"
	"strings"
	"testing"
)

func bufferOf(chunks ...string) *outputBuffer {
	buffer := &outputBuffer{}
	for _, chunk := range chunks {
		buffer.write([]byte(chunk))
	}
	return buffer
}

func TestOutputIsCleanText(t *testing.T) {
	cases := map[string]struct{ raw, want string }{
		"plain":                   {"one\r\ntwo\r\n", "one\ntwo"},
		"no final line end":       {"one\r\ntwo", "one\ntwo"},
		"empty lines are kept":    {"\r\none\r\n\r\ntwo\r\n\r\n", "\none\n\ntwo\n"},
		"colours":                 {"\x1b[1;31mred\x1b[0m \x1b[38;2;1;2;3mx\x1b[m", "red x"},
		"title and link":          {"\x1b]0;t\x07a\x1b]8;;http://x\x1b\\b\x1b]8;;\x1b\\c", "abc"},
		"forged marker":           {"a\x1b]133;D;0\x07b", "ab"},
		"device control string":   {"a\x1bPq#0;2\x1b\\b", "ab"},
		"character set":           {"\x1b(Ba\x1b=\x1b>b\x1b7\x1b8", "ab"},
		"progress on one line":    {"10%\r55%\r100%\r\ndone", "100%\ndone"},
		"shorter over longer":     {"downloading\rok", "okwnloading"},
		"erased before rewriting": {"downloading\r\x1b[Kok\r\n", "ok"},
		"line erased in place":    {"downloading\x1b[2K\rok", "ok"},
		"erased up to the cursor": {"abcd\b\x1b[1Kx", "   x"},
		"erased twice":            {"ab\x1b[1K\rx\x1b[1Ky", " y"},
		"backspace":               {"abd\bc", "abc"},
		"backspace at the start":  {"\b\ba", "a"},
		"cursor column":           {"abc\x1b[1Gx\x1b[5Gy", "xbc y"},
		"cursor forward":          {"a\x1b[3Cb", "a   b"},
		"other controls":          {"a\x00\x07\x0e\x7fb\tc", "ab\tc"},
		"C1 controls":             {"a\u0085\u009bb", "ab"},
		"wide text":               {"ação 日本\r\n", "ação 日本"},
		"invalid UTF-8":           {"a\xff\xc3(b", "a\ufffd\ufffd(b"},
		"unfinished title":        {"\x1b]0;swallow\r\nkept", "\nkept"},
		"unfinished control":      {"\x1b[12\nkept", "\nkept"},
		"title cut by a colour":   {"\x1b]0;t\x1b[31mred", "red"},
		"ends in an escape":       {"a\x1b", "a"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := bufferOf(tc.raw).page(0).Text; got != tc.want {
				t.Errorf("text = %q, want %q", got, tc.want)
			}
			if got := bufferOf(strings.Split(tc.raw, "")...).page(0).Text; tc.raw != "" && got != tc.want {
				t.Errorf("text read a character at a time = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestARuneSplitBetweenReadsIsWhole(t *testing.T) {
	if got := bufferOf("a\xe6\x97", "\xa5b").page(0).Text; got != "a日b" {
		t.Errorf("text = %q, want %q", got, "a日b")
	}
}

func numbered(lines int) string {
	text := strings.Builder{}
	for line := range lines {
		fmt.Fprintf(&text, "line %d\r\n", line+1)
	}
	return text.String()
}

func TestAPageIsTheLast200Lines(t *testing.T) {
	buffer := bufferOf(numbered(450))
	page := buffer.page(0)
	if page.FirstLine != 251 || page.LastLine != 450 || page.TotalLines != 450 || page.OldestLine != 1 {
		t.Errorf("page = %d-%d of %d from %d, want 251-450 of 450 from 1",
			page.FirstLine, page.LastLine, page.TotalLines, page.OldestLine)
	}
	if !strings.HasPrefix(page.Text, "line 251\n") || !strings.HasSuffix(page.Text, "\nline 450") {
		t.Errorf("text = %.20q..., want lines 251 to 450", page.Text)
	}
	earlier := buffer.page(page.FirstLine)
	if earlier.FirstLine != 51 || earlier.LastLine != 250 {
		t.Errorf("earlier page = %d-%d, want 51-250", earlier.FirstLine, earlier.LastLine)
	}
	oldest := buffer.page(earlier.FirstLine)
	if oldest.FirstLine != 1 || oldest.LastLine != 50 || !strings.HasPrefix(oldest.Text, "line 1\n") {
		t.Errorf("oldest page = %d-%d, want 1-50", oldest.FirstLine, oldest.LastLine)
	}
}

func TestPagesOutsideOfTheOutput(t *testing.T) {
	if page := bufferOf().page(0); page != (OutputPage{}) {
		t.Errorf("page of no output = %+v, want an empty one", page)
	}
	buffer := bufferOf(numbered(3))
	if page := buffer.page(1); page.Text != "" || page.FirstLine != 0 || page.TotalLines != 3 {
		t.Errorf("page before line 1 = %+v, want no lines of 3", page)
	}
	if page := buffer.page(99); page.LastLine != 3 {
		t.Errorf("page before line 99 ends at %d, want 3", page.LastLine)
	}
}

func TestOutputWithoutEndKeepsMemoryBounded(t *testing.T) {
	buffer := &outputBuffer{}
	chunk := []byte(strings.Repeat(strings.Repeat("x", 99)+"\n", 100))
	for range 500 {
		buffer.write(chunk)
	}
	page := buffer.page(0)
	if page.TotalLines != 50000 || page.LastLine != 50000 || page.OldestLine < 2 {
		t.Errorf("page = %d of %d from %d, want all lines counted and the oldest dropped",
			page.LastLine, page.TotalLines, page.OldestLine)
	}
	if buffer.keptBytes > maxKeptBytes || len(buffer.lines) > maxKeptLines {
		t.Errorf("%d bytes in %d lines kept, want at most %d in %d",
			buffer.keptBytes, len(buffer.lines), maxKeptBytes, maxKeptLines)
	}
	if gone := buffer.page(page.OldestLine); gone.Text != "" || gone.OldestLine != page.OldestLine {
		t.Errorf("page before the oldest line = %+v, want nothing", gone)
	}
}

func TestALineWithoutEndIsCut(t *testing.T) {
	buffer := bufferOf(strings.Repeat("x", 3*maxLineRunes+5))
	if page := buffer.page(0); page.TotalLines != 4 || page.Text != "xxxxx" {
		t.Errorf("%d lines ending in %d bytes, want 4 ending in 5: long lines are pages of their own",
			page.TotalLines, len(page.Text))
	}
}

func TestAPageOfLongLinesIsSmall(t *testing.T) {
	line := strings.Repeat("y", 1000) + "\n"
	page := bufferOf(strings.Repeat(line, 100)).page(0)
	if len(page.Text) > maxPageBytes || page.LastLine != 100 || page.FirstLine < 60 {
		t.Errorf("page = %d-%d with %d bytes, want the last lines in at most %d",
			page.FirstLine, page.LastLine, len(page.Text), maxPageBytes)
	}
}

// A command must not be able to keep the terminal busy with a few bytes. This
// counts the cells drawn for one read, because time depends on the machine.
func TestCursorMovementsAreCheap(t *testing.T) {
	long := strings.Repeat("x", maxLineRunes-1)
	for name, tc := range map[string]struct{ before, repeated string }{
		"far column":       {"", "\x1b[32767Gx\n"},
		"far forward":      {"", "\x1b[32767Cx\n"},
		"growing forward":  {"", "\x1b[32767Cx"},
		"erase a long one": {long, "\x1b[1K"},
		"erase and redraw": {long, "\x1b[1Kx"},
	} {
		t.Run(name, func(t *testing.T) {
			buffer := bufferOf(tc.before)
			before, moves := buffer.touched, outputChunkSize/len(tc.repeated)
			buffer.write([]byte(strings.Repeat(tc.repeated, moves)))
			if touched, most := buffer.touched-before, moves*(maxBlankColumns+1)+maxLineRunes; touched > most {
				t.Errorf("%d movements touched %d cells, want at most %d", moves, touched, most)
			}
		})
	}
}

func TestTheCursorMovesFreelyInsideALine(t *testing.T) {
	line := strings.Repeat("a", 2000)
	if got := bufferOf(line + "\x1b[1500Gb").page(0).Text; got[1499] != 'b' || len(got) != 2000 {
		t.Errorf("column 1500 holds %q in %d columns, want b in 2000", got[1499], len(got))
	}
	if got := bufferOf("\x1b[9999Gb").page(0).Text; len(got) != maxBlankColumns {
		t.Errorf("a far column is %d wide, want %d", len(got), maxBlankColumns)
	}
}
