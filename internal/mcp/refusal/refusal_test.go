package refusal

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func refusalOf(id string) string {
	return `{"jsonrpc":"2.0","id":` + id + `,"error":{"code":-32000,"message":"closed"}}`
}

func TestAnswerRequests(t *testing.T) {
	const next = "\n" + `{"jsonrpc":"2.0","id":"next","method":"initialize"}` + "\n"
	cases := []struct{ name, sent, want string }{
		{"request", `{"jsonrpc":"2.0","id":0,"method":"server/discover"}`, refusalOf("0") + "\n"},
		{"notification", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, ""},
		{"response", `{"jsonrpc":"2.0","id":3,"result":{}}`, ""},
		{"error response", `{"jsonrpc":"2.0","id":3,"error":{"code":1,"message":"x"}}`, ""},
		{"batch", `[{"jsonrpc":"2.0","id":1,"method":"initialize"}]`, "[" + refusalOf("1") + "]\n"},
		{"mixed batch", `[{"id":1,"method":"a"},{"method":"b"},7,{"id":"c","method":"c"}]`,
			"[" + refusalOf("1") + "," + refusalOf(`"c"`) + "]\n"},
		{"batch without requests", `[{"method":"b"}]`, ""},
		{"empty batch", `[]`, ""},
		{"method of the wrong type", `{"jsonrpc":"2.0","id":-5,"method":5}`, refusalOf("-5") + "\n"},
		{"no method", `{"id":6}`, refusalOf("6") + "\n"},
		{"unusable IDs", `[{"id":null,"method":"a"},{"id":{},"method":"a"},{"id":true,"method":"a"}]`, ""},
		{"not JSON", `garbage`, ""},
		{"cut short", `{"id":1,"method":`, ""},
		{"batch cut short", `[{"id":1`, ""},
		{"a plain value", `5`, ""},
		{"blank line", "  \r", ""},
	}
	for _, tc := range cases {
		var answers strings.Builder
		err := AnswerRequests(strings.NewReader(tc.sent+next), &answers, "closed")
		if want := tc.want + refusalOf(`"next"`) + "\n"; err != nil || answers.String() != want {
			t.Errorf("%s: answered %q, %v; want %q", tc.name, answers.String(), err, want)
		}
	}
}

func TestTheLastLineNeedsNoLineBreak(t *testing.T) {
	var answers strings.Builder
	err := AnswerRequests(strings.NewReader(`{"id":1,"method":"a"}`), &answers, "closed")
	if err != nil || answers.String() != refusalOf("1")+"\n" {
		t.Errorf("answered %q, %v", answers.String(), err)
	}
}

func TestBrokenStreamsAreReported(t *testing.T) {
	broken := errors.New("broken")
	if err := AnswerRequests(iotest.ErrReader(broken), io.Discard, "closed"); !errors.Is(err, broken) {
		t.Errorf("error = %v, want the read failure", err)
	}
	reader, writer := io.Pipe()
	_ = reader.CloseWithError(broken)
	if err := AnswerRequests(strings.NewReader(`{"id":1}`), writer, "closed"); !errors.Is(err, broken) {
		t.Errorf("error = %v, want the write failure", err)
	}
}
