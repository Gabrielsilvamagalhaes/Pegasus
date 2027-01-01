package chat

import (
	"bufio"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func exit(code int) *int { return &code }

func TestReadStreamLine(t *testing.T) {
	const call = `{"type":"assistant","message":{"content":[{"type":"text","text":"I look."},` +
		`{"type":"tool_use","id":"t1","name":"mcp__pegasus__run_command","input":{"session_id":"s1","command":"df -h"}}]}}`
	for name, test := range map[string]struct {
		line string
		want []Event
	}{
		"init": {
			`{"type":"system","subtype":"init","tools":["mcp__pegasus__run_command"],"mcp_servers":[{"name":"pegasus","status":"connected"}],` +
				`"plugins":[{"name":"superpowers","path":"/plugins/superpowers","source":"superpowers@official"}]}`,
			[]Event{{
				Kind: EventReady, Tools: []string{"mcp__pegasus__run_command"}, Servers: map[string]string{"pegasus": "connected"},
				Plugins: map[string]string{"superpowers": "/plugins/superpowers"},
			}},
		},
		"a message waits":   {`{"type":"command_lifecycle","command_uuid":"m1","state":"queued"}`, []Event{{Kind: EventQueued, MessageID: "m1"}}},
		"a message is read": {`{"type":"command_lifecycle","command_uuid":"m1","state":"started"}`, []Event{{Kind: EventRead, MessageID: "m1"}}},
		"a message is taken back": {
			`{"type":"command_lifecycle","command_uuid":"m1","state":"cancelled"}`, []Event{{Kind: EventWithdrawn, MessageID: "m1"}},
		},
		"a message is answered":  {`{"type":"command_lifecycle","command_uuid":"m1","state":"completed"}`, nil},
		"another system message": {`{"type":"system","subtype":"post_turn_summary"}`, nil},
		"a retry":                {`{"type":"system","subtype":"api_retry","attempt":1,"error":"overloaded"}`, []Event{{Kind: EventRetrying}}},
		"the chat was summed up": {`{"type":"system","subtype":"compact_boundary"}`, []Event{{Kind: EventCompacted}}},
		"a message begins": {
			`{"type":"stream_event","event":{"type":"message_start"},"parent_tool_use_id":null}`, []Event{{Kind: EventRestarted}},
		},
		"a message ends": {
			`{"type":"stream_event","event":{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":2,` +
				`"cache_creation_input_tokens":300,"cache_read_input_tokens":12000,"output_tokens":40}}}`,
			[]Event{{Kind: EventMeasured, Context: ContextUse{Used: 12342}}},
		},
		"a message ends without its size": {
			`{"type":"stream_event","event":{"type":"message_delta","delta":{"stop_reason":"end_turn"}}}`, nil,
		},
		"the size of the context": {
			`{"type":"control_response","response":{"subtype":"success","request_id":"pegasus-context",` +
				`"response":{"totalTokens":12502,"maxTokens":400000}}}`,
			[]Event{{Kind: EventMeasured, Context: ContextUse{Used: 12502, Window: 400000}}},
		},
		"no size, from an earlier version": {
			`{"type":"control_response","response":{"subtype":"error","request_id":"pegasus-context","error":"Unsupported"}}`, nil,
		},
		"the answer to a stop": {
			`{"type":"control_response","response":{"subtype":"success","request_id":"pegasus-stop","response":{"still_queued":[]}}}`, nil,
		},
		"a piece of text": {
			`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Ho"}}}`,
			[]Event{{Kind: EventGrew, Text: "Ho"}},
		},
		"a piece of a thought": {
			`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"hm"}}}`, nil,
		},
		"text and a call": {call, []Event{
			{Kind: EventSaid, Text: "I look."},
			{Kind: EventCalled, Call: ToolCall{ID: "t1", Tool: "mcp__pegasus__run_command", Input: ToolInput{SessionID: "s1", Command: "df -h"}}},
		}},
		"arguments that do not fit": {
			`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"x","input":[1]}]}}`,
			[]Event{{Kind: EventCalled, Call: ToolCall{ID: "t1", Tool: "x"}}},
		},
		"an answer as text": {
			`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"{\"status\":\"completed\",\"exit_code\":3}"}]}}`,
			[]Event{{Kind: EventAnswered, Answer: ToolAnswer{ID: "t1", Status: "completed", ExitCode: exit(3)}}},
		},
		"an answer in blocks": {
			`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"{\"status\":\"denied\"}"}]}]}}`,
			[]Event{{Kind: EventAnswered, Answer: ToolAnswer{ID: "t1", Status: "denied"}}},
		},
		"an answer that was cut": {
			`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"{\"status\":\"compl"}]},` +
				`"tool_use_result":{"structuredContent":{"status":"completed","exit_code":0}}}`,
			[]Event{{Kind: EventAnswered, Answer: ToolAnswer{ID: "t1", Status: "completed", ExitCode: exit(0)}}},
		},
		"a refused call": {
			`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"no such session"}]}}`,
			[]Event{{Kind: EventAnswered, Answer: ToolAnswer{ID: "t1", IsError: true}}},
		},
		"what the user wrote": {`{"type":"user","message":{"role":"user","content":"hello"}}`, nil},
		"a failed request": {
			`{"type":"assistant","message":{"content":[{"type":"text","text":"Not logged in"}]},"error":"authentication_failed"}`,
			[]Event{{Kind: EventFailed, Category: "authentication_failed", Text: "Not logged in"}},
		},
		"the end": {`{"type":"result","subtype":"success","is_error":false,"result":"Done."}`, []Event{{Kind: EventTurnEnded, Text: "Done."}}},
		"of a subagent": {
			`{"type":"assistant","message":{"content":[{"type":"text","text":"x"}]},"parent_tool_use_id":"t9"}`, nil,
		},
		"an unknown type":   {`{"type":"galaxy","is_error":true}`, nil},
		"no JSON":           {`Warning: old`, nil},
		"JSON of no object": {`[1,2]`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := ReadStreamLine([]byte(test.line)); !reflect.DeepEqual(got, test.want) {
				t.Errorf("ReadStreamLine() =\n%+v, want\n%+v", got, test.want)
			}
		})
	}
}

// recorded returns what the real program printed (Claude Code 2.1.358).
func recorded(t *testing.T, name string) []Event {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	var events []Event
	for lines := bufio.NewScanner(file); lines.Scan(); {
		events = append(events, ReadStreamLine(lines.Bytes())...)
	}
	return events
}

func kindsOf(events []Event) []EventKind {
	var kinds []EventKind
	for _, event := range events {
		if last := len(kinds) - 1; last < 0 || kinds[last] != event.Kind {
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}

func TestReadStreamLineUnderstandsWhatTheProgramPrinted(t *testing.T) {
	answer := []EventKind{EventReady, EventRestarted, EventGrew, EventSaid, EventMeasured, EventTurnEnded}
	for name, want := range map[string][]EventKind{
		"answer_and_interrupt.jsonl": append([]EventKind{
			EventReady, EventRestarted, EventCalled, EventMeasured, EventAnswered, EventRestarted, EventGrew, EventSaid,
			EventMeasured, EventTurnEnded,
		}, answer...),
		"resumed.jsonl":    answer,
		"signed_out.jsonl": {EventReady, EventFailed, EventTurnEnded},
	} {
		if got := kindsOf(recorded(t, name)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s has %v, want %v", name, got, want)
		}
	}
}
