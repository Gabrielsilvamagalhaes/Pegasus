package termscreen

import (
	"reflect"
	"strings"
	"testing"
)

func TestWhatOneSeesOfACell(t *testing.T) {
	for name, tc := range map[string]struct{ output, want string }{
		"blanks at the end":     {"a  \r\n\r\nb", "a\n\nb"},
		"a wide letter":         {"日本x", "日本x"},
		"a mark that turns":     {"a\u202eb", "ab"},
		"an accent of its own":  {"e\u0301", "e\u0301"},
		"drawn over":            {"abc\rX", "Xbc"},
		"a letter that is none": {"\u3164x", "\ufffdx"},
	} {
		if got := pictured(t, tc.output).Text(); got != tc.want {
			t.Errorf("%s: Text() = %q, want %q", name, got, tc.want)
		}
	}
}

func TestBeforeCursorCountsColumns(t *testing.T) {
	for output, want := range map[string]string{
		"\x1b[3;1HName: ann\x1b[3;7H": "Name: ", "日本x\x1b[1;5H": "日本", "abc\r": "", "ab\x1b[1;5H": "ab  ",
	} {
		if got := pictured(t, output).BeforeCursor(); got != want {
			t.Errorf("BeforeCursor() of %q = %q, want %q", output, got, want)
		}
	}
	if got := (Picture{}).BeforeCursor() + (Picture{}).RowText(1); got != "" {
		t.Errorf("an empty picture has %q", got)
	}
}

func TestSpansHoldEveryStyleAndTheCursor(t *testing.T) {
	got := pictured(t, "\x1b[1;36mok\x1b[0m \x1b[7;48;5;196mno\x1b[0m\x1b[38;2;1;2;3mx\x1b[0m\x1b[1;2H").Spans()[0]
	bold := Style{Foreground: "6", IsBold: true}
	want := []Span{
		{Text: "o", Style: bold}, {Text: "k", Style: bold, IsCursor: true}, {Text: " "},
		{Text: "no", Style: Style{Background: "#ff0000", IsReversed: true}}, {Text: "x", Style: Style{Foreground: "#010203"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Spans() = %+v, want %+v", got, want)
	}
	if hidden := pictured(t, "a\x1b[?25l").Spans()[0]; len(hidden) != 1 {
		t.Errorf("Spans() = %+v, want no cursor where the program hides it", hidden)
	}
}

func TestTwoPicturesAreTheSame(t *testing.T) {
	before := pictured(t, "abc")
	if !before.IsSame(pictured(t, "ab\x1b[5Gz\x1b[2K\rabc")) {
		t.Error("IsSame() = false for the same screen drawn in another way")
	}
	for _, other := range []string{"abd", "\x1b[1mabc", "abc\r", "abc\x1b[?25l"} {
		if before.IsSame(pictured(t, other)) {
			t.Errorf("IsSame() = true for %q", other)
		}
	}
}

func TestHideFindsASecretThatWraps(t *testing.T) {
	const secret = "correct horse"
	for name, tc := range map[string]struct{ output, want string }{
		"in a row":       {"a " + secret + " b", "a ************* b"},
		"over two rows":  {strings.Repeat("x", 15) + secret, strings.Repeat("x", 15) + "*****\n********"},
		"twice":          {secret + "\r\n" + secret, "*************\n*************"},
		"only its start": {"correct", "correct"},
	} {
		picture := pictured(t, tc.output)
		if got := picture.Hide([]string{"", secret}).Text(); got != tc.want {
			t.Errorf("%s: Hide() = %q, want %q", name, got, tc.want)
		}
		if strings.Contains(picture.Text(), "*") {
			t.Errorf("%s: Hide() changed the picture it was called on", name)
		}
	}
	if got := pictured(t, "ab日c").Hide([]string{"b日", "日c"}).Text(); got != "a****" {
		t.Errorf("Hide() of two that overlap = %q", got)
	}
}
