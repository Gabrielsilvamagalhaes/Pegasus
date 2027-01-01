package chat

import (
	"encoding/json"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// EventKind is what a line of the stream of `claude` says.
//
//	if event.Kind == chat.EventTurnEnded { letTheUserSend() }
type EventKind string

// The kinds of events. A line of any other type has none.
const (
	// EventReady comes first in every turn and lists the tools.
	EventReady EventKind = "ready"
	// EventRestarted: the model begins a message, so what was written of the last one
	// and never finished is void.
	EventRestarted EventKind = "restarted"
	// EventGrew has a piece of a text that is being written.
	EventGrew EventKind = "grew"
	// EventSaid has a whole text.
	EventSaid     EventKind = "said"
	EventCalled   EventKind = "called"
	EventAnswered EventKind = "answered"
	// EventRetrying: a request failed and is repeated.
	EventRetrying EventKind = "retrying"
	// EventFailed: a request failed for good.
	EventFailed EventKind = "failed"
	// EventCompacted: Claude Code summed up what was said so far, and the model has only
	// the summary of it.
	EventCompacted EventKind = "compacted"
	// EventMeasured has how much of the context is used.
	EventMeasured  EventKind = "measured"
	EventTurnEnded EventKind = "turn_ended"
	// EventQueued: a message waits to be read. EventRead: the agent reads it now.
	// EventWithdrawn: it is not going to.
	EventQueued    EventKind = "queued"
	EventRead      EventKind = "read"
	EventWithdrawn EventKind = "withdrawn"
)

// queueKinds are the states of a message that count (not documented, recorded from
// 2.1.358). "completed" only says that the answer after it ended.
var queueKinds = map[string]EventKind{
	"queued": EventQueued, "started": EventRead, "cancelled": EventWithdrawn,
}

// ToolCall is the agent calling a tool.
//
//	chat.ToolCall{ID: "toolu_1", Tool: "mcp__pegasus__run_command", Input: chat.ToolInput{Command: "id"}}
type ToolCall struct {
	ID string
	// Tool is the whole name, with the one of the server.
	Tool  string
	Input ToolInput
}

// ToolInput has the fields of the tools of Pegasus that are shown.
//
//	chat.ToolInput{SessionID: id, Command: "uptime"}
type ToolInput struct {
	SessionID  string `json:"session_id"`
	Command    string `json:"command"`
	RemotePath string `json:"remote_path"`
	// Skill and Path are of read_skill_file.
	Skill string `json:"skill"`
	Path  string `json:"path"`
	// Agent and Message are of message_agent, and Message of open_agent too.
	Agent   AgentNumber `json:"agent"`
	Message string      `json:"message"`
	// ConnectionID, Database, Table and Query are of the tools for databases.
	ConnectionID database.ID `json:"connection_id"`
	Database     string      `json:"database"`
	Table        string      `json:"table"`
	Query        string      `json:"query"`
}

// ToolAnswer is what a tool of Pegasus returned.
//
//	chat.ToolAnswer{ID: "toolu_1", Status: "completed", ExitCode: &code}
type ToolAnswer struct {
	ID        string `json:"-"`
	IsError   bool   `json:"-"`
	Status    string `json:"status"`
	ExitCode  *int   `json:"exit_code"`
	SessionID string `json:"session_id"`
	RowCount  *int   `json:"row_count"`
	// Rules are nil unless the answer has the AGENTS.md of a host.
	Rules *ToolRules `json:"agents_md"`
	// Agent, Model and Effort are of open_agent.
	Agent  AgentNumber `json:"agent"`
	Model  string      `json:"model"`
	Effort string      `json:"effort"`
}

// ToolRules is the AGENTS.md of a host in an answer.
//
//	chat.ToolRules{HostID: saved.ID, HostName: saved.Name, Text: "- Do not restart the database."}
type ToolRules struct {
	HostID   host.ID `json:"host_id"`
	HostName string  `json:"host_name"`
	// Text is empty when the user removed the file.
	Text string `json:"text"`
}

// Event is one thing the stream says. Which fields it has depends on Kind.
//
//	for _, event := range chat.ReadStreamLine(line) { transcript.take(event) }
type Event struct {
	Kind EventKind
	// Tools and Servers are of EventReady. Servers has the status of each by name.
	Tools   []string
	Servers map[string]string
	// Plugins is of EventReady too, and has the folder of each plugin by name.
	Plugins map[string]string
	// Text is of EventGrew, EventSaid, EventFailed and EventTurnEnded.
	Text   string
	Call   ToolCall
	Answer ToolAnswer
	// Category is what Claude Code calls the failure, such as "rate_limit".
	Category string
	// Context is of EventMeasured. Its Window is 0 where the line does not tell.
	Context ContextUse
	// IsError is of EventTurnEnded.
	IsError bool
	// MessageID is of EventQueued, EventRead and EventWithdrawn.
	MessageID string
}

func (e Event) isOfQueue() bool { return e.MessageID != "" }

// ReadStreamLine reads one line of `--output-format stream-json`. Types and fields
// it does not know are left out, and so is a line that is no JSON: the format grows
// with each version of Claude Code (recorded from 2.1.358).
//
//	events := chat.ReadStreamLine([]byte(`{"type":"result","subtype":"success"}`))
func ReadStreamLine(line []byte) []Event {
	var read streamLine
	if err := json.Unmarshal(line, &read); err != nil {
		return nil
	}
	if read.ParentToolUseID != nil {
		return read.forkedEvents()
	}
	return read.events()
}

func (l streamLine) events() []Event {
	switch l.Type {
	case "system":
		return l.systemEvents()
	case "stream_event":
		return l.Event.events()
	case "assistant":
		return l.assistantEvents()
	case userType:
		return l.answerEvents()
	case "control_response":
		return l.Response.events()
	case "command_lifecycle":
		return l.queueEvents()
	case "result":
		return []Event{{Kind: EventTurnEnded, Text: l.Result, IsError: l.IsError}}
	default:
		return nil
	}
}

func (l streamLine) queueEvents() []Event {
	kind, isKnown := queueKinds[l.State]
	if !isKnown || l.CommandUUID == "" {
		return nil
	}
	return []Event{{Kind: kind, MessageID: l.CommandUUID}}
}

// forkedEvents are those of a skill that runs apart ("context: fork"). What it calls is
// shown and checked like any other call. Its texts are not for the user: Claude Code says
// the last one again as the answer.
func (l streamLine) forkedEvents() []Event {
	switch l.Type {
	case "assistant":
		return onlyCalls(l.assistantEvents())
	case userType:
		return l.answerEvents()
	default:
		return nil
	}
}

func onlyCalls(events []Event) []Event {
	var calls []Event
	for _, event := range events {
		if event.Kind == EventCalled {
			calls = append(calls, event)
		}
	}
	return calls
}

// streamLine has the fields of every type of line that Pegasus reads.
type streamLine struct {
	Type            string          `json:"type"`
	Subtype         string          `json:"subtype"`
	ParentToolUseID *string         `json:"parent_tool_use_id"`
	Tools           []string        `json:"tools"`
	MCPServers      []streamServer  `json:"mcp_servers"`
	Plugins         []streamPlugin  `json:"plugins"`
	Event           streamPiece     `json:"event"`
	Message         streamMessage   `json:"message"`
	Error           json.RawMessage `json:"error"`
	IsError         bool            `json:"is_error"`
	Result          string          `json:"result"`
	ToolUseResult   json.RawMessage `json:"tool_use_result"`
	Response        streamResponse  `json:"response"`
	// CommandUUID and State are of a message in the queue, which Claude Code calls a
	// command.
	CommandUUID string `json:"command_uuid"`
	State       string `json:"state"`
}

// streamResponse is what Claude Code says to a request of Pegasus.
type streamResponse struct {
	RequestID string `json:"request_id"`
	// Response is of another shape for each request.
	Response json.RawMessage `json:"response"`
}

type streamServer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type streamPlugin struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// streamPiece is an event of the Messages API: a message while it is written.
type streamPiece struct {
	Type  string `json:"type"`
	Delta struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
	Usage streamUsage `json:"usage"`
}

// streamUsage counts the tokens of one request to the model and its answer. What came
// from the cache is in the context like the rest.
type streamUsage struct {
	Input         int `json:"input_tokens"`
	CacheCreation int `json:"cache_creation_input_tokens"`
	CacheRead     int `json:"cache_read_input_tokens"`
	Output        int `json:"output_tokens"`
}

type streamMessage struct {
	// Content is a text or a list of blocks.
	Content json.RawMessage `json:"content"`
}

type streamBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

func (l streamLine) systemEvents() []Event {
	switch l.Subtype {
	case "init":
		return []Event{l.readyEvent()}
	case "api_retry":
		return []Event{{Kind: EventRetrying}}
	case "compact_boundary":
		return []Event{{Kind: EventCompacted}}
	default:
		return nil
	}
}

func (l streamLine) readyEvent() Event {
	ready := Event{
		Kind: EventReady, Tools: l.Tools,
		Servers: make(map[string]string, len(l.MCPServers)), Plugins: make(map[string]string, len(l.Plugins)),
	}
	for _, server := range l.MCPServers {
		ready.Servers[server.Name] = server.Status
	}
	for _, plugin := range l.Plugins {
		ready.Plugins[plugin.Name] = plugin.Path
	}
	return ready
}

func (p streamPiece) events() []Event {
	switch {
	case p.Type == "message_start":
		return []Event{{Kind: EventRestarted}}
	case p.Type == "content_block_delta" && p.Delta.Type == "text_delta" && p.Delta.Text != "":
		return []Event{{Kind: EventGrew, Text: p.Delta.Text}}
	case p.Type == "message_delta":
		return p.Usage.events()
	default:
		return nil
	}
}

func (u streamUsage) events() []Event {
	used := u.Input + u.CacheCreation + u.CacheRead + u.Output
	if used <= 0 {
		return nil
	}
	return []Event{{Kind: EventMeasured, Context: ContextUse{Used: used}}}
}

// events reads the answer to contextLine. An earlier Claude Code refuses that request,
// and then the size stays unknown.
func (r streamResponse) events() []Event {
	var read struct {
		TotalTokens int `json:"totalTokens"`
		MaxTokens   int `json:"maxTokens"`
	}
	if r.RequestID != contextRequest || json.Unmarshal(r.Response, &read) != nil || read.MaxTokens <= 0 {
		return nil
	}
	return []Event{{Kind: EventMeasured, Context: ContextUse{Used: read.TotalTokens, Window: read.MaxTokens}}}
}

// assistantEvents takes the message of a failed request for the failure, and not for
// something the agent said.
func (l streamLine) assistantEvents() []Event {
	blocks := l.Message.blocks()
	var category string
	if json.Unmarshal(l.Error, &category) == nil && category != "" {
		return []Event{{Kind: EventFailed, Category: category, Text: joinedText(blocks)}}
	}
	var events []Event
	for _, block := range blocks {
		switch {
		case block.Type == textType && strings.TrimSpace(block.Text) != "":
			events = append(events, Event{Kind: EventSaid, Text: block.Text})
		case block.Type == "tool_use":
			events = append(events, Event{Kind: EventCalled, Call: block.call()})
		}
	}
	return events
}

func (b streamBlock) call() ToolCall {
	call := ToolCall{ID: b.ID, Tool: b.Name}
	// Arguments that do not fit are refused by the tool, which says so in its answer.
	_ = json.Unmarshal(b.Input, &call.Input)
	return call
}

func (l streamLine) answerEvents() []Event {
	blocks := l.Message.blocks()
	var events []Event
	for _, block := range blocks {
		if block.Type != "tool_result" {
			continue
		}
		answer := readToolAnswer(block.Content)
		if answer.Status == "" && len(blocks) == 1 {
			answer = readStructuredAnswer(l.ToolUseResult)
		}
		answer.ID, answer.IsError = block.ToolUseID, block.IsError
		events = append(events, Event{Kind: EventAnswered, Answer: answer})
	}
	return events
}

// readToolAnswer reads the content of a result: the output of the tool as JSON, in
// a text or in a list of text blocks.
func readToolAnswer(content json.RawMessage) ToolAnswer {
	var answer ToolAnswer
	var text string
	if json.Unmarshal(content, &text) != nil {
		text = joinedText(streamMessage{Content: content}.blocks())
	}
	if json.Unmarshal([]byte(text), &answer) != nil {
		return ToolAnswer{}
	}
	return answer
}

func readStructuredAnswer(result json.RawMessage) ToolAnswer {
	var read struct {
		StructuredContent ToolAnswer `json:"structuredContent"`
	}
	if json.Unmarshal(result, &read) != nil {
		return ToolAnswer{}
	}
	return read.StructuredContent
}

// blocks is empty for a message that is a plain text: only the user writes those.
func (m streamMessage) blocks() []streamBlock {
	var blocks []streamBlock
	if json.Unmarshal(m.Content, &blocks) != nil {
		return nil
	}
	return blocks
}

func joinedText(blocks []streamBlock) string {
	var text strings.Builder
	for _, block := range blocks {
		text.WriteString(block.Text)
	}
	return text.String()
}
