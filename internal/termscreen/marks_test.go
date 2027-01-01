package termscreen

import (
	"strings"
	"testing"
)

func TestMarkedFindsWhereAMenuIs(t *testing.T) {
	const blue, window = "\x1b[44m", "\x1b[47;30m"
	dialog := blue + "\x1b[2J" +
		"\x1b[2;4H" + window + " Delete it?   \x1b[3;4H              \x1b[4;4H \x1b[41;37m<Yes>\x1b[47;30m <No>   \x1b[5;4H              "
	for name, tc := range map[string]struct{ output, want string }{
		"reverse video":        {"one\r\n\x1b[7mtwo\x1b[0m\r\nthree", "two"},
		"a background":         {"one\r\n\x1b[46mtwo  2\x1b[K\x1b[0m\r\nthree", "two  2"},
		"a dialog in a window": {dialog, "<Yes>"},
		"a bar of keys":        {"\x1b[6;1HF1\x1b[46mHelp\x1b[0mF2\x1b[46mSetup\x1b[0mF3\x1b[46mFind\x1b[0m", ""},
		"vim at the start":     {"\x1b[2;2H\x1b[100mne two\x1b[0m\x1b[2;1Ho\b", "one two"},
		"vim at the end":       {"\x1b[100mone tw\x1b[0mo\b", "one two"},
		"behind the mark":      {"\x1b[7m(END)\x1b[0m", "(END)"},
		"blanks":               {"one\x1b[7m   \x1b[0m", ""},
		"nothing":              {"\x1b[31mred\x1b[0m", ""},
	} {
		if got := strings.Join(pictured(t, tc.output).Marked(), "|"); got != tc.want {
			t.Errorf("%s: Marked() = %q, want %q", name, got, tc.want)
		}
	}
}

func TestFocusStaysWhileOnlyFiguresChange(t *testing.T) {
	line := func(text string) string { return "\x1b[?25lhead 1\r\n\x1b[7m" + text + "\x1b[0m" }
	before := pictured(t, line("812 www 2.3 R web")).Focus()
	for text, isSame := range map[string]bool{
		"812 www 9.1 S web": true, "812 www 12.4M D web": true, "812 www 3h12:01 web": true, "812 www 97% web": true,
		"813 www 2.3 R web": false, "812 root 2.3 R web": false, "812 www 2.3 R 7zip": false,
	} {
		if got := pictured(t, line(text)).Focus() == before; got != isSame {
			t.Errorf("the focus of %q is the same: %t, want %t", text, got, isSame)
		}
	}
	if pictured(t, line("812 www web")+"\x1b[1;1Hhead 2").Focus() != pictured(t, line("812 www web")).Focus() {
		t.Error("the focus changed with a line that is not marked")
	}
}

func TestFocusFollowsACursorThatOneSees(t *testing.T) {
	before := pictured(t, "Name: \x1b[3;1H12 rows\x1b[1;7H")
	if before.Focus() != pictured(t, "Name: \x1b[3;1H99 rows\x1b[1;7H").Focus() {
		t.Error("the focus changed with text elsewhere")
	}
	for _, other := range []string{"Name: \x1b[3;1H12 rows", "Host: ", "Name: \x1b[2;7H"} {
		if pictured(t, other).Focus() == before.Focus() {
			t.Errorf("the focus of %q is the same", other)
		}
	}
}
