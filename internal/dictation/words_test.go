package dictation

import (
	"strings"
	"testing"
)

func TestSoundsAreNoText(t *testing.T) {
	for output, want := range map[string]string{
		"Mostra os logs.\n":               "Mostra os logs.",
		" git pull\n na prod-01 \n":       "git pull na prod-01",
		"[BLANK_AUDIO]\n":                 "",
		"(music) *cough*\n":               "",
		"...":                             "",
		"":                                "",
		"tail -f (the one of today) 8080": "tail -f (the one of today) 8080",
		"今天":                              "今天",
	} {
		if got := spokenText(output); got != want {
			t.Errorf("spokenText(%q) = %q, want %q", output, got, want)
		}
	}
}

func TestThePromptHasTheNamesOfTheHostsAndCommands(t *testing.T) {
	if got := promptOf(nil); got != commonCommands {
		t.Errorf("promptOf(nil) = %q", got)
	}
	if got := promptOf([]string{"prod-01", "Hao Edu"}); !strings.HasPrefix(got, "prod-01, Hao Edu. git pull") {
		t.Errorf("promptOf() = %q", got)
	}
	many := strings.Fields(strings.Repeat("host ", maxNames+5))
	if got := strings.Count(promptOf(many), "host"); got != maxNames {
		t.Errorf("promptOf() has %d names, want %d", got, maxNames)
	}
}
