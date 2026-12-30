package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// Model is one the user can choose in Claude Code.
//
//	claudecode.Model{Value: "opus", Name: "Opus 5.6", Note: "For complex work", Efforts: []string{"low", "high"}}
type Model struct {
	// Value is what `claude --model` takes. It is empty for the model Claude Code uses
	// on this computer when none is given.
	Value string `json:"value"`
	Name  string `json:"name"`
	// Note is what Claude Code says about the model. It can be empty.
	Note string `json:"note"`
	// Efforts are the levels `claude --effort` takes with this model, the lowest first.
	// A model without any always answers in the same way.
	Efforts []string `json:"efforts"`
}

// ErrModelsUnread means that `claude` answered without its models, as versions do that
// do not know the question.
var ErrModelsUnread = errors.New("claude did not list its models: expected an answer to initialize")

const (
	defaultModel = "default"
	// modelQuestions ask what the Agent SDK asks before the first message. They reach no
	// model and cost nothing (Claude Code 2.1.358).
	modelQuestions = `{"type":"control_request","request_id":"models","request":{"subtype":"initialize"}}` + "\n" +
		`{"type":"control_request","request_id":"settings","request":{"subtype":"get_settings"}}` + "\n"
)

// modelArguments start a `claude` without tools, servers and hooks.
var modelArguments = []string{
	"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
	"--tools", "", "--strict-mcp-config", "--settings", `{"disableAllHooks":true}`,
}

// Models asks Claude Code which models the user can choose. The first one is the
// default. The answer also has the account and the settings of the user, so neither it
// nor an error returns or logs anything else of it.
//
//	models, err := client.Models(ctx)
func (c *Client) Models(ctx context.Context) ([]Model, error) {
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return nil, &CLIMissingError{Err: err}
	}
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	// What it answered counts, however it ended after that.
	output, err := c.runner.Ask(ctx, cli, modelQuestions, modelArguments...)
	if models := readModels(output); len(models) > 0 {
		return models, nil
	}
	if err != nil {
		return nil, &CommandError{Command: cliName, Err: err}
	}
	return nil, ErrModelsUnread
}

// modelAnswer is a line of the stream with the fields that are read.
type modelAnswer struct {
	Response struct {
		Response struct {
			Models  []listedModel `json:"models"`
			Applied struct {
				Model string `json:"model"`
			} `json:"applied"`
		} `json:"response"`
	} `json:"response"`
}

type listedModel struct {
	Value       string   `json:"value"`
	Resolved    string   `json:"resolvedModel"`
	DisplayName string   `json:"displayName"`
	Description string   `json:"description"`
	Efforts     []string `json:"supportedEffortLevels"`
}

func readModels(output string) []Model {
	var listed []listedModel
	var applied string
	for line := range strings.SplitSeq(output, "\n") {
		var answer modelAnswer
		if json.Unmarshal([]byte(line), &answer) != nil {
			continue
		}
		read := answer.Response.Response
		if len(read.Models) > 0 {
			listed = read.Models
		}
		if read.Applied.Model != "" {
			applied = read.Applied.Model
		}
	}
	if len(listed) == 0 {
		return nil
	}
	return withDefaultFirst(listed, applied)
}

// withDefaultFirst names the default after the model that is applied: the user can have
// set another one than the default that Claude Code lists.
func withDefaultFirst(listed []listedModel, applied string) []Model {
	usual := listedModel{Resolved: applied}
	var others []Model
	for _, model := range listed {
		if model.Value != defaultModel {
			others = append(others, model.read())
		}
		isApplied := model.Resolved == applied || model.Value == applied
		if isApplied || (applied == "" && model.Value == defaultModel) {
			usual = model
		}
	}
	first := usual.read()
	first.Value, first.Note = "", ""
	return append([]Model{first}, others...)
}

func (m listedModel) read() Model {
	name := versionedName(m.Resolved)
	if name == "" {
		name = m.DisplayName
	}
	if name == "" {
		name = m.Resolved
	}
	efforts := m.Efforts
	if efforts == nil {
		efforts = []string{}
	}
	return Model{Value: m.Value, Name: name, Note: noteOf(m.Description, name), Efforts: efforts}
}

// modelID is the ID of a model of Anthropic, such as "claude-opus-5-6".
var modelID = regexp.MustCompile(`^claude-([a-z]+)-(\d{1,2})(?:-(\d{1,2}))?(?:-\d{8})?$`)

// versionedName is empty for an ID that is written in another way.
func versionedName(id string) string {
	parts := modelID.FindStringSubmatch(id)
	if parts == nil {
		return ""
	}
	name := strings.ToUpper(parts[1][:1]) + parts[1][1:] + " " + parts[2]
	if parts[3] != "" {
		name += "." + parts[3]
	}
	return name
}

// noteOf leaves out the name, which stands above it, and the prices of the API, which a
// user with a plan does not pay.
func noteOf(description, name string) string {
	var kept []string
	for part := range strings.SplitSeq(description, " · ") {
		if part != name && !strings.HasPrefix(part, "$") {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, " · ")
}
