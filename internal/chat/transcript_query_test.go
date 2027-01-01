package chat

import "testing"

func queried(t *testing.T, answer ToolAnswer) Item {
	t.Helper()
	answer.ID = "t1"
	input := ToolInput{ConnectionID: "d1", Database: "shop", Query: "SELECT *\nFROM orders"}
	return asked(t, called("t1", "query_database", input), Event{Kind: EventAnswered, Answer: answer}).items[1]
}

func TestTranscriptKnowsHowEachQueryEnded(t *testing.T) {
	rows := 42
	for _, test := range []struct {
		answer    ToolAnswer
		want      ItemState
		isCounted bool
	}{
		{ToolAnswer{Status: "completed", RowCount: &rows}, StateDone, true},
		{ToolAnswer{Status: "denied", RowCount: new(int)}, StateDenied, false},
		{ToolAnswer{Status: "approval_timed_out"}, StateUnanswered, false},
		{ToolAnswer{IsError: true}, StateFailed, false},
	} {
		got := queried(t, test.answer)
		if got.Kind != KindQuery || got.Text != "SELECT *\nFROM orders" || got.ConnectionID != "d1" || got.Database != "shop" {
			t.Errorf("item = %+v, want the query of shop in d1", got)
		}
		if got.State != test.want || (got.RowCount != nil) != test.isCounted {
			t.Errorf("%+v: state = %s, rows = %v, want %s", test.answer, got.State, got.RowCount, test.want)
		}
	}
}

func TestTranscriptNamesTheTableThatWasLookedAt(t *testing.T) {
	talk := asked(t,
		called("t1", "describe_table", ToolInput{ConnectionID: "d1", Database: "shop", Table: "orders"}), answered("t1", "", nil),
		called("t2", "describe_table", ToolInput{ConnectionID: "d2", Database: "shop", Table: "orders"}), answered("t2", "", nil),
	)
	if len(talk.items) != 3 || talk.items[1].Text != "orders" || talk.items[2].ConnectionID != "d2" || talk.items[1].State != StateDone {
		t.Errorf("items = %+v, want a line for each connection", talk.items)
	}
}

func TestReadStreamLineHasTheQueryAndItsRowCount(t *testing.T) {
	call := ReadStreamLine([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1",` +
		`"name":"mcp__pegasus__query_database","input":{"connection_id":"d1","database":"shop","query":"SELECT 1"}}]}}`))
	if len(call) != 1 || call[0].Call.Input != (ToolInput{ConnectionID: "d1", Database: "shop", Query: "SELECT 1"}) {
		t.Errorf("call = %+v, want the query", call)
	}
	answer := ReadStreamLine([]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1",` +
		`"content":"{\"status\":\"completed\",\"row_count\":7,\"rows\":[[\"7\"]]}"}]}}`))
	if len(answer) != 1 || answer[0].Answer.RowCount == nil || *answer[0].Answer.RowCount != 7 {
		t.Errorf("answer = %+v, want 7 rows", answer)
	}
}
