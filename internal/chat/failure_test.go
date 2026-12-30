package chat

import (
	"strings"
	"testing"
)

func TestClassifyFailure(t *testing.T) {
	for name, test := range map[string]struct {
		category, text string
		want           FailureKind
	}{
		"signed out":     {"authentication_failed", "Not logged in", FailureSignedOut},
		"plan used up":   {"rate_limit", "You've hit your session limit · resets 3pm", FailureLimit},
		"no credit":      {"billing_error", "Credit balance is too low", FailureLimit},
		"no network":     {"unknown", "Can't reach the API server — check your internet or DNS (ENOTFOUND)", FailureOffline},
		"no route":       {"server_error", "Unable to connect to API. Check your internet connection", FailureOffline},
		"busy":           {"server_error", "API Error: 529 Overloaded", FailureOverloaded},
		"no such model":  {"model_not_found", "There's an issue with the selected model", FailureModel},
		"something else": {"invalid_request", "Prompt is too long", FailureOther},
		"new category":   {"galaxy", "x", FailureOther},
	} {
		if got := classifyFailure(test.category, test.text); got.Kind != test.want || got.Detail != test.text {
			t.Errorf("%s: classifyFailure() = %+v, want %s", name, got, test.want)
		}
	}
}

func TestClassifyExit(t *testing.T) {
	if got := classifyExit("No conversation found with session ID: 1"); got.Kind != FailureForgotten {
		t.Errorf("classifyExit() = %+v, want forgotten", got)
	}
	if got := classifyExit("error: unknown option '--tools'\n"); *got != (Failure{FailureEnded, "error: unknown option '--tools'"}) {
		t.Errorf("classifyExit() = %+v", got)
	}
}

func TestReadableDetailHidesTheAccountAndControls(t *testing.T) {
	if got := readableDetail("\x1b[31mstarted with me@example.test\u202e now\r\n"); got != "[31mstarted with … now" {
		t.Errorf("readableDetail() = %q", got)
	}
	if got := readableDetail(strings.Repeat("é", maxDetail+1)); got != strings.Repeat("é", maxDetail)+"…" {
		t.Errorf("readableDetail() kept %d bytes", len(got))
	}
}
