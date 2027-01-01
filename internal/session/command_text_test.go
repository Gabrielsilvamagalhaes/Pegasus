package session

import (
	"slices"
	"strings"
	"testing"
)

// marked writes the parts as text, with the escaped ones between braces.
func marked(parts []CommandPart) string {
	text := strings.Builder{}
	for _, part := range parts {
		if part.Escaped {
			text.WriteString("{" + part.Text + "}")
			continue
		}
		text.WriteString(part.Text)
	}
	return text.String()
}

func TestVisibleCommandShowsWhatWouldNotBeSeen(t *testing.T) {
	cases := map[string]struct{ command, want string }{
		"plain":               {"ls -la /tmp", "ls -la /tmp"},
		"written escape":      {`printf '\n\x1b'`, `printf '\n\x1b'`},
		"accents and symbols": {"echo ação 日本 €", "echo ação 日本 €"},
		"line end":            {"ls\nrm x", "ls{\\n}\nrm x"},
		"carriage return":     {"rm x\rls  ", "rm x{\\r}ls  "},
		"tab":                 {"a\tb", "a{\\t}b"},
		"escape sequence":     {"a\x1b[2Jb", "a{\\x1b}[2Jb"},
		"delete and bell":     {"a\x7f\ab", "a{\\x7f\\x07}b"},
		"C1 control":          {"a\u009bb", "a{\\u009b}b"},
		"bidi override":       {"echo \u202egpj.exe", "echo {\\u202e}gpj.exe"},
		"zero width":          {"r\u200bm \ufeff", "r{\\u200b}m {\\ufeff}"},
		"other spaces":        {"rm\u00a0x\u3000y", "rm{\\u00a0}x{\\u3000}y"},
		"line separator":      {"a\u2028b", "a{\\u2028}b"},
		"tag characters":      {"a\U000e0041b", "a{\\U000e0041}b"},
		"invisible letters":   {"a\u3164\u115f\u2800b", "a{\\u3164\\u115f\\u2800}b"},
		"variation selector":  {"a\ufe0fb", "a{\\ufe0f}b"},
		"private use":         {"a\ue000b", "a{\\ue000}b"},
		"invalid UTF-8":       {"a\xffb", "a{\\xff}b"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := marked(VisibleCommand(tc.command)); got != tc.want {
				t.Errorf("VisibleCommand(%q) = %q, want %q", tc.command, got, tc.want)
			}
		})
	}
}

func TestADrawnCommandSendsNoControlOfItsOwnToTheTerminal(t *testing.T) {
	drawn := drawCommand("ls\n\x1b[2Jrm \u202ex\r")
	want := "ls\x1b[7m\\n\x1b[27m\r\n> \x1b[7m\\x1b\x1b[27m[2Jrm \x1b[7m\\u202e\x1b[27mx\x1b[7m\\r\x1b[27m\r\n"
	if drawn != want {
		t.Errorf("drawCommand() = %q, want %q", drawn, want)
	}
}

func TestValidateCommand(t *testing.T) {
	longest := strings.Repeat("x", MaxCommandBytes)
	for command, valid := range map[string]bool{
		"ls": true, "": false, " \n\t": false, "a\x00b": false, longest: true, longest + "x": false, "a\xff": false,
	} {
		if err := validateCommand(command); (err == nil) != valid {
			t.Errorf("validateCommand(%.10q, %d bytes) error = %v, want valid = %t", command, len(command), err, valid)
		}
	}
}

func TestVisibleQueryKeepsTheLinesOfSQL(t *testing.T) {
	got := VisibleQuery("SELECT 1\n\tFROM a\r\u202e")
	want := []CommandPart{{Text: "SELECT 1\n\tFROM a"}, {Text: `\r\u202e`, Escaped: true}}
	if !slices.Equal(got, want) {
		t.Errorf("VisibleQuery() = %+v, want %+v", got, want)
	}
}
