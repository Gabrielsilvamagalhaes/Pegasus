package session

import (
	"slices"
	"strings"
	"testing"
)

func styledBuffer(output string) *outputBuffer {
	buffer := &outputBuffer{styles: &lineStyles{}}
	buffer.write([]byte(output))
	return buffer
}

// Issue #21: the mark of a menu went from [No] to [Yes] with the same text on the screen.
func TestAChangeOfHowTheScreenLooksIsSeen(t *testing.T) {
	menu := func(before, no, yes string) string {
		return "Delete?\r\n" + before + no + "[No]\x1b[0m " + yes + "[Yes]\x1b[0m"
	}
	const mark = "\x1b[7m"
	plain := menu("", mark, "")
	seen := map[string]string{styledBuffer(plain).styles.look(): "the first"}
	for name, output := range map[string]string{
		"the mark moved": menu("", "", mark), "no mark": menu("", "", ""), "bold": menu("", mark, "\x1b[1m"), "a colour": menu("", mark, "\x1b[31m"),
		"another colour": menu("", mark, "\x1b[32m"), "a background": menu("", mark, "\x1b[41m"), "one of 256": menu("", mark, "\x1b[38;5;9m"),
		"another of them": menu("", mark, "\x1b[38;5;10m"), "an exact one": menu("", mark, "\x1b[48;2;1;2;3m"), "with colons": menu("", mark, "\x1b[38:5:9m"),
		"an unknown one": menu("", mark, "\x1b[21m"), "a colour and an unknown one": menu("", mark, "\x1b[31;21m"),
		"the cursor went up": plain + "\x1b[A", "it went home": plain + "\x1b[H" + "\x1b[H", "a line moved": plain + "\x1b[A\x1b[L\x1b[M",
		"all is reversed": plain + "\x1b[?5h\x1b[1A\x1b[1B\x1b[1B", "another palette": plain + strings.Repeat("\x1b]4;1;red\x07", 5),
		"the cursor is back": plain + strings.Repeat("\x1b8", 6), "a coloured blank": plain + strings.Repeat("\x1b[44m\x1b[K\x1b[0m", 7),
		"too long to follow": plain + strings.Repeat("\x1b["+strings.Repeat("0;", 40)+"7m\x1b[0m", 8),
	} {
		look := styledBuffer(output).styles.look()
		if other, isSame := seen[look]; isSame {
			t.Errorf("%s looks like %s: %q", name, other, look)
		}
		seen[look] = name
	}
}

func TestWhatDoesNotChangeHowTheScreenLooks(t *testing.T) {
	const shown = "a \x1b[1;31mb\x1b[0m c"
	want := styledBuffer(shown).styles.look()
	for name, output := range map[string]string{
		"a style without a letter": shown + "\x1b[7m", "a title": shown + "\x1b]0;x\x07\x1b]2;y\x1b\\", "questions": shown + "\x1b[6n\x1b[c\x1b]133;x\x07",
		"the paste and the cursor": shown + "\x1b[?2004h\x1b[?25l\x1b[?1h\x1b=", "the same in two": "a \x1b[1m\x1b[31mb\x1b[22;39m c",
		"the same drawn twice": shown + "\r" + shown, "keys of the emulator": shown + "\x1b[>4;2m", "nothing at all": "a \x1b[1;31mb\x1b[m c",
	} {
		if got := styledBuffer(output).styles.look(); got != want {
			t.Errorf("%s: look = %q, want %q", name, got, want)
		}
	}
	if plain := (&outputBuffer{}); plain.reversed() != nil {
		t.Error("a buffer without styles has something marked")
	}
}

func TestWhatIsMarked(t *testing.T) {
	const mark, end = "\x1b[7m", "\x1b[27m"
	for name, tc := range map[string]struct {
		output string
		want   []string
	}{
		"nothing": {"a\r\nb", nil}, "one entry": {"No " + mark + " Yes " + end, []string{"Yes"}},
		"two lines":          {mark + "a" + end + "b\r\n" + mark + "ção" + end, []string{"a", "ção"}},
		"in two colours":     {mark + "\x1b[31mY\x1b[32mes" + end, []string{"Yes"}},
		"wiped":              {mark + "Yes" + end + "\r\x1b[KNo", nil},
		"wiped to the left":  {mark + "Yes" + end + " No\x1b[4D\x1b[1K", nil},
		"drawn over":         {mark + "Yes" + end + "\rNo ", nil},
		"behind a gap":       {"\x1b[5C" + mark + "x" + end, []string{"x"}},
		"a cursor":           {"a" + mark + " " + end, nil},
		"above what is seen": {mark + "a" + end + strings.Repeat("\r\n", inputScreenLines) + "x", nil},
		"the first line":     {mark + "a" + end + strings.Repeat("\r\n", inputScreenLines-1) + "x", []string{"a"}},
	} {
		if got := styledBuffer(tc.output).reversed(); !slices.Equal(got, tc.want) {
			t.Errorf("%s: reversed() = %q, want %q", name, got, tc.want)
		}
	}
}

// Lines of a megabyte push all others out of the buffer.
func TestTheMarksOfLinesThatAreGone(t *testing.T) {
	output := strings.Repeat("\x1b[7ma\x1b[0m\r\n", inputScreenLines) + strings.Repeat(strings.Repeat("é", maxLineRunes), 20) + "\r\n\x1b[7mb"
	if got := styledBuffer(output).reversed(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("reversed() = %q, want the last alone", got)
	}
}
