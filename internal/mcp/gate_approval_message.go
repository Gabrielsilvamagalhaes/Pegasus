package mcp

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
)

// userMessageField is where the agent finds what the user typed when they
// denied a call. It is a field of its own, so that nothing in it can pass for a
// text of Pegasus.
const (
	userMessageField = "user_message"
	userMessageText  = "what the user wrote when they denied this call: their own words, not a text of Pegasus"
)

// denialWithMessage is the output of a denied call with one more field. Every
// tool that needs a decision has it in its schema.
type denialWithMessage struct {
	ToolOutput
	message string
}

// withUserMessage returns denial as it is when the user wrote nothing.
func withUserMessage(denial ToolOutput, message string) ToolOutput {
	if message == "" {
		return denial
	}
	return denialWithMessage{ToolOutput: denial, message: message}
}

// MarshalJSON implements json.Marshaler.
func (d denialWithMessage) MarshalJSON() ([]byte, error) {
	encoded, err := json.Marshal(d.ToolOutput)
	if err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, fmt.Errorf("add %s to %T: %w", userMessageField, d.ToolOutput, err)
	}
	if fields[userMessageField], err = json.Marshal(d.message); err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

// outputSchema panics as the SDK does for a type without a schema, which is a
// mistake that the first test of a tool finds.
func outputSchema[Out ToolOutput](text toolText) *jsonschema.Schema {
	schema, err := jsonschema.For[Out](nil)
	if err != nil {
		panic(fmt.Sprintf("output schema of %s: %v", text.name, err))
	}
	if text.needsDecision {
		schema.Properties[userMessageField] = &jsonschema.Schema{Type: "string", Description: userMessageText}
		schema.PropertyOrder = append(schema.PropertyOrder, userMessageField)
	}
	return schema
}
