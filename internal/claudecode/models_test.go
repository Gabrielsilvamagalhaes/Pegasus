package claudecode_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

// Cut from what Claude Code 2.1.358 answers.
const (
	listedModels = `{"type":"active_goal","value":null}
{"type":"control_response","response":{"subtype":"success","request_id":"models","response":{"account":{"email":"me@example.test"},"models":[` +
		`{"value":"default","resolvedModel":"claude-opus-5-6","displayName":"Default (recommended)","description":"Use the default model (currently Opus 5.6) · $4/$20 per Mtok","supportedEffortLevels":["low","high"]},` +
		`{"value":"opus","resolvedModel":"claude-opus-5-6","displayName":"Opus","description":"Opus 5.6 · For complex work and everyday tasks · $4/$20 per Mtok","supportedEffortLevels":["low","high"]},` +
		`{"value":"opus[1m]","resolvedModel":"claude-opus-5-6[1m]","displayName":"Opus (1M context)","description":"For long sessions","supportedEffortLevels":["low"]},` +
		`{"value":"haiku","resolvedModel":"claude-haiku-4-5-20251001","displayName":"Haiku","description":"Haiku 4.5 · Fastest for quick answers"}]}}}
`
	appliedHaiku = `{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"effective":{"env":{"TOKEN":"x"}},"applied":{"model":"claude-haiku-4-5-20251001","effort":null}}}}
`
	appliedOther = `{"type":"control_response","response":{"response":{"applied":{"model":"my-gateway/model"}}}}`
)

var (
	opus   = claudecode.Model{Value: "opus", Name: "Opus 5.6", Note: "For complex work and everyday tasks", Efforts: []string{"low", "high"}}
	long   = claudecode.Model{Value: "opus[1m]", Name: "Opus (1M context)", Note: "For long sessions", Efforts: []string{"low"}}
	haiku  = claudecode.Model{Value: "haiku", Name: "Haiku 4.5", Note: "Fastest for quick answers", Efforts: []string{}}
	others = []claudecode.Model{opus, long, haiku}
)

func modelsOf(answer claudecodetest.Reply) ([]claudecode.Model, error) {
	runner := installed()
	runner.Answer = answer
	return claudecode.NewClient(runner, executable).Models(context.Background())
}

func TestModelsStartWithTheOneClaudeCodeUses(t *testing.T) {
	for name, test := range map[string]struct {
		answer claudecodetest.Reply
		first  claudecode.Model
	}{
		"the default":              {claudecodetest.Reply{Output: listedModels}, claudecode.Model{Name: "Opus 5.6", Efforts: opus.Efforts}},
		"one the user set":         {claudecodetest.Reply{Output: listedModels + appliedHaiku}, claudecode.Model{Name: "Haiku 4.5", Efforts: []string{}}},
		"one that is not listed":   {claudecodetest.Reply{Output: listedModels + appliedOther}, claudecode.Model{Name: "my-gateway/model", Efforts: []string{}}},
		"a claude that then fails": {claudecodetest.Reply{Output: listedModels, Err: errExit}, claudecode.Model{Name: "Opus 5.6", Efforts: opus.Efforts}},
	} {
		got, err := modelsOf(test.answer)
		if want := append([]claudecode.Model{test.first}, others...); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Models() = %+v, %v; want %+v", name, got, err, want)
		}
	}
}

func TestModelsSaysWhyThereAreNone(t *testing.T) {
	if _, err := modelsOf(claudecodetest.Reply{Output: "error: me@example.test"}); !errors.Is(err, claudecode.ErrModelsUnread) {
		t.Errorf("Models() error = %v, want ErrModelsUnread", err)
	}
	var failed *claudecode.CommandError
	_, err := modelsOf(claudecodetest.Reply{Output: "me@example.test", Err: errExit})
	if !errors.As(err, &failed) || strings.Contains(err.Error()+failed.Output, "example") {
		t.Errorf("Models() error = %v, want the command without what it printed", err)
	}
	var missing *claudecode.CLIMissingError
	client := claudecode.NewClient(&claudecodetest.FakeCommandRunner{}, executable)
	if _, err := client.Models(context.Background()); !errors.As(err, &missing) {
		t.Errorf("Models() error = %v, want a missing claude", err)
	}
}
