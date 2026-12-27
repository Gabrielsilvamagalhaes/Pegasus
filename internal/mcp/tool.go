package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolName is the name the agent calls a tool by.
//
//	if call.Tool == mcp.ListHostsName { return next(ctx, call) }
type ToolName string

// ToolInput is the decoded input of a tool: a struct whose fields become the
// input schema. The method only marks it.
//
//	func (ListHostsInput) toolInput() {}
type ToolInput interface{ toolInput() }

// ToolOutput is the result of a tool: a struct whose fields become the output
// schema. It never holds a secret. The method only marks it.
//
//	func (ListHostsOutput) toolOutput() {}
type ToolOutput interface{ toolOutput() }

// Tool is something the agent can call. Each lives in its own file,
// tool_<name>.go, with a constructor that takes what it needs.
//
//	tools := []mcp.Tool{mcp.NewListHostsTool(hosts)}
type Tool struct {
	install func(sdk *mcpsdk.Server, client ClientID, dispatch dispatcher)
}

// dispatcher is Server.dispatch.
type dispatcher func(ctx context.Context, call ToolCall, tool ToolHandler) (ToolOutput, error)

// toolText is what the agent reads about a tool.
type toolText struct {
	name        ToolName
	description string
	// readOnly tells the agent that the tool changes nothing.
	readOnly bool
	// needsDecision keeps the tool from running unless a gate decided so.
	needsDecision bool
}

// newTool builds a tool from a typed function. The schemas come from In and
// Out; the `jsonschema` tag of a field is its description. ctx ends when the
// agent cancels the call or disconnects, and answer must then return. An error
// the agent should read is an *AgentError.
func newTool[In ToolInput, Out ToolOutput](
	text toolText, answer func(ctx context.Context, client ClientID, input In) (Out, error),
) Tool {
	definition := mcpsdk.Tool{
		Name:         string(text.name),
		Description:  text.description,
		Annotations:  &mcpsdk.ToolAnnotations{ReadOnlyHint: text.readOnly},
		OutputSchema: outputSchema[Out](text),
	}
	install := func(sdk *mcpsdk.Server, client ClientID, dispatch dispatcher) {
		mcpsdk.AddTool(sdk, &definition,
			func(ctx context.Context, _ *mcpsdk.CallToolRequest, input In) (*mcpsdk.CallToolResult, any, error) {
				noteToolReached(ctx)
				call := ToolCall{Client: client, Tool: text.name, Input: input}
				answered, err := dispatch(ctx, call, decided(text, untyped(answer)))
				return nil, answered, checkOutput[Out](call, answered, err)
			})
	}
	return Tool{install: install}
}

// decided fails closed: without a gate that decides, the tool never runs.
func decided(text toolText, tool ToolHandler) ToolHandler {
	if !text.needsDecision {
		return tool
	}
	return func(ctx context.Context, call ToolCall) (ToolOutput, error) {
		if !call.isAllowed() {
			return nil, fmt.Errorf("%s was called with the decision %q: expected a gate to allow it", call.Tool, call.Decision())
		}
		return tool(ctx, call)
	}
}

// untyped runs answer with the input the gates let through.
func untyped[In ToolInput, Out ToolOutput](answer func(context.Context, ClientID, In) (Out, error)) ToolHandler {
	return func(ctx context.Context, call ToolCall) (ToolOutput, error) {
		input, ok := call.Input.(In)
		if !ok {
			return nil, fmt.Errorf("invalid input %T for %s: expected %T", call.Input, call.Tool, input)
		}
		return answer(ctx, call.Client, input)
	}
}

// checkOutput fails when a gate answered with the output of another tool.
func checkOutput[Out ToolOutput](call ToolCall, output ToolOutput, err error) error {
	if err != nil {
		return err
	}
	if answer, isDenial := output.(denialWithMessage); isDenial {
		output = answer.ToolOutput
	}
	if _, ok := output.(Out); !ok {
		return agentFacing(call, fmt.Errorf("invalid tool output %T: expected %T", output, *new(Out)))
	}
	return nil
}
