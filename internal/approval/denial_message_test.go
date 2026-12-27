package approval_test

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func TestADenialAlwaysWorksAndItsMessageIsPlainText(t *testing.T) {
	long := strings.Repeat("é", approval.MaxDenialMessage)
	for typed, want := range map[string]string{
		"":                          "",
		"  use the staging host \n": "use the staging host",
		"a\nb\tc\r\x1b[31md\x00e":   "a b c  [31md e",
		"x\u202ey\u200bz\ufeff":     "xyz",
		"one\u2028two\u0085three":   "one two three",
		"bad \xff bytes":            "bad  bytes",
		"\x1b\x07\u200b":            "",
		long:                        long,
		long + "more":               long,
		"olá, use \"x\" <b> `y` 日本": "olá, use \"x\" <b> `y` 日本",
	} {
		d := newDesk(t)
		waiting := d.ask(t.Context(), command("a", "rm x"))
		if err := d.Answer(receive(t, d.asked).ID, approval.Decision{Verdict: approval.Denied, Message: typed}); err != nil {
			t.Errorf("Answer(%q) error = %v", typed, err)
		}
		if got := receive(t, waiting).decision; got.Verdict != approval.Denied || got.Message != want {
			t.Errorf("Ask() = %+v for the message %q, want it denied with %q", got, typed, want)
		}
	}
}
