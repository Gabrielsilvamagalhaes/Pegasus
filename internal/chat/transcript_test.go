package chat

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

var ready = Event{
	Kind: EventReady, Tools: []string{"mcp__pegasus__run_command"}, Servers: map[string]string{"pegasus": "connected"},
}

func called(id, tool string, input ToolInput) Event {
	return Event{Kind: EventCalled, Call: ToolCall{ID: id, Tool: toolPrefix + tool, Input: input}}
}

func answered(id, status string, code *int) Event {
	return Event{Kind: EventAnswered, Answer: ToolAnswer{ID: id, Status: status, ExitCode: code}}
}

func question(text string) Item { return Item{Kind: KindUser, State: StateDone, Text: text} }

// asked returns a transcript after a question and the events that followed it.
func asked(t *testing.T, events ...Event) *transcript {
	t.Helper()
	talk := newTranscript(nil)
	talk.begin([]Item{question("Is the disk full?")})
	for index, event := range append([]Event{ready}, events...) {
		if !talk.take(event) {
			t.Fatalf("take() refused event %d: %+v", index, event)
		}
	}
	return talk
}

func TestTranscriptReplaysTheRecordedAnswer(t *testing.T) {
	talk := newTranscript(nil)
	talk.begin([]Item{question("Run hostname.")})
	events := recorded(t, "answer_and_interrupt.jsonl")
	for _, event := range events {
		if !talk.take(event) {
			t.Fatalf("take(%+v) refused what the program printed", event)
		}
	}
	command, answer := talk.items[1], talk.items[2]
	if command.Kind != KindCommand || command.Text != "hostname" || command.State != StateDone || *command.ExitCode != 0 {
		t.Errorf("command = %+v", command)
	}
	if answer.Kind != KindAgent || answer.State != StateDone || answer.Text == "" {
		t.Errorf("answer = %+v", answer)
	}
	if last := talk.items[len(talk.items)-1]; !strings.HasPrefix(last.Text, "one\n") || talk.turn != TurnIdle {
		t.Errorf("last item = %+v, turn %s", last, talk.turn)
	}
}

func TestTranscriptOfAUserWhoIsNotSignedIn(t *testing.T) {
	talk := newTranscript(nil)
	talk.begin([]Item{question("hi")})
	for _, event := range recorded(t, "signed_out.jsonl")[1:] {
		talk.take(event)
	}
	if talk.failure == nil || talk.failure.Kind != FailureSignedOut || len(talk.items) != 1 {
		t.Errorf("failure = %+v, items %+v", talk.failure, talk.items)
	}
}

func TestTranscriptGrowsATextAndThenReplacesItWithTheWholeOne(t *testing.T) {
	talk := asked(t, Event{Kind: EventRestarted}, Event{Kind: EventGrew, Text: "The disk"})
	if items, growth := talk.takeChanges(); len(items) != 2 || items[1].State != StateRunning || growth != nil {
		t.Errorf("first piece: items = %+v, growth = %+v", items, growth)
	}
	talk.take(Event{Kind: EventGrew, Text: " is"})
	talk.take(Event{Kind: EventGrew, Text: " full"})
	if items, growth := talk.takeChanges(); len(items) != 0 || growth == nil || *growth != (Growth{1, " is full"}) {
		t.Errorf("later pieces: items = %+v, growth = %+v", items, growth)
	}
	talk.take(Event{Kind: EventSaid, Text: "The disk is full."})
	want := Item{Position: 1, Kind: KindAgent, State: StateDone, Text: "The disk is full."}
	if items, growth := talk.takeChanges(); len(items) != 1 || !reflect.DeepEqual(items[0], want) || growth != nil {
		t.Errorf("whole text: items = %+v, growth = %+v", items, growth)
	}
}

func TestTranscriptDropsATextThatWasCutOffAndBeginsAgain(t *testing.T) {
	talk := asked(t, Event{Kind: EventGrew, Text: "The di"}, Event{Kind: EventRetrying})
	if talk.turn != TurnRetrying {
		t.Errorf("turn = %s, want retrying", talk.turn)
	}
	talk.take(Event{Kind: EventRestarted})
	talk.take(Event{Kind: EventGrew, Text: "No"})
	if talk.turn != TurnWorking || len(talk.items) != 2 || talk.items[1].Text != "No" {
		t.Errorf("turn = %s, items = %+v", talk.turn, talk.items)
	}
}

func TestTranscriptKnowsHowEachCommandEnded(t *testing.T) {
	for status, want := range map[string]ItemState{
		"completed": StateDone, "running": StateStillRunning, "running_or_waiting_for_input": StateStillRunning,
		"denied": StateDenied, "approval_timed_out": StateUnanswered, "user_in_control": StateTakenOver,
		"handed_back": StateTakenOver, "outcome_unknown": StateUnfinished, "galaxy": StateUnfinished,
	} {
		talk := asked(t, called("t1", "run_command", ToolInput{SessionID: "s1", Command: "df"}), answered("t1", status, exit(1)))
		if got := talk.items[1]; got.State != want || (got.ExitCode != nil) != (want == StateDone) {
			t.Errorf("%s: item = %+v, want %s", status, got, want)
		}
	}
	talk := asked(t, called("t1", "run_command", ToolInput{}), Event{Kind: EventAnswered, Answer: ToolAnswer{ID: "t1", IsError: true}})
	if got := talk.items[1].State; got != StateFailed {
		t.Errorf("refused call: state = %s", got)
	}
}

func TestTranscriptTakesTheEndOfALongCommandFromALaterLook(t *testing.T) {
	talk := asked(t,
		called("t1", "run_command", ToolInput{SessionID: "s1", Command: "make"}), answered("t1", "running", nil),
		called("t2", "run_command_output", ToolInput{SessionID: "s2"}), answered("t2", "completed", exit(9)),
		called("t3", "run_command_output", ToolInput{SessionID: "s1"}), answered("t3", "running", nil),
	)
	if got := talk.items[1].State; got != StateStillRunning {
		t.Fatalf("state = %s before the end", got)
	}
	talk.take(called("t4", "run_command_output", ToolInput{SessionID: "s1"}))
	talk.take(answered("t4", "completed", exit(2)))
	if got := talk.items[1]; got.State != StateDone || *got.ExitCode != 2 {
		t.Errorf("command = %+v", got)
	}
	if len(talk.items) != 4 {
		t.Errorf("%d items, want the two looks at s1 in one", len(talk.items))
	}
}

func TestTranscriptKeepsTheFileOfATransferAndTheSessionThatWasOpened(t *testing.T) {
	opened := answered("t2", "", nil)
	opened.Answer.SessionID = "s7"
	talk := asked(t,
		called("t1", "upload_file", ToolInput{SessionID: "s1", RemotePath: "/srv/app.conf"}), answered("t1", "completed", nil),
		called("t2", "open_session", ToolInput{}), opened,
	)
	want := []Item{
		{Position: 1, Kind: KindTool, State: StateDone, Text: "/srv/app.conf", Tool: "upload_file", SessionID: "s1"},
		{Position: 2, Kind: KindTool, State: StateDone, Tool: "open_session", SessionID: "s7"},
	}
	if !reflect.DeepEqual(talk.items[1:], want) {
		t.Errorf("items = %+v", talk.items[1:])
	}
}

func TestTranscriptHidesNothingInACommand(t *testing.T) {
	talk := asked(t, called("t1", "run_command", ToolInput{Command: "ls \u202egpj.x"}))
	if got := talk.items[1].Text; strings.ContainsRune(got, '\u202e') || !strings.Contains(got, "202e") {
		t.Errorf("text = %q, want the mark written out", got)
	}
	long := visibleText(strings.Repeat("a", session.MaxCommandBytes+5))
	if !strings.HasSuffix(long, "…") {
		t.Errorf("a long command ends in %q", long[len(long)-5:])
	}
}

func TestTranscriptRefusesWhatIsNotOfPegasus(t *testing.T) {
	foreign, lost := ready, ready
	foreign.Tools = []string{"mcp__pegasus__run_command", "Bash"}
	lost.Servers = map[string]string{"pegasus": "failed"}
	bash := Event{Kind: EventCalled, Call: ToolCall{ID: "t1", Tool: "Bash"}}
	for name, test := range map[string]struct {
		events []Event
		want   FailureKind
	}{
		"a foreign tool":           {[]Event{foreign}, FailureForeignTool},
		"no connection":            {[]Event{lost}, FailureNotConnected},
		"a call of a foreign tool": {[]Event{ready, bash}, FailureForeignTool},
		"a call before the list":   {[]Event{called("t1", "run_command", ToolInput{})}, FailureForeignTool},
	} {
		talk := newTranscript(nil)
		talk.begin([]Item{question("hi")})
		isRefused := false
		for _, event := range test.events {
			isRefused = !talk.take(event)
		}
		if !isRefused || talk.failure.Kind != test.want || talk.turn != TurnIdle || len(talk.items) != 1 {
			t.Errorf("%s: refused = %t, failure = %+v, items = %+v", name, isRefused, talk.failure, talk.items)
		}
	}
}

func TestTranscriptEndsATurn(t *testing.T) {
	limit := Event{Kind: EventFailed, Category: "rate_limit", Text: "You've hit your session limit"}
	for name, test := range map[string]struct {
		events     []Event
		isStopping bool
		want       *Failure
	}{
		"well":                     {[]Event{{Kind: EventTurnEnded}}, false, nil},
		"with a failed request":    {[]Event{limit, {Kind: EventTurnEnded, IsError: true}}, false, &Failure{FailureLimit, limit.Text}},
		"after a repeated one":     {[]Event{limit, {Kind: EventTurnEnded}}, false, nil},
		"with an error of its own": {[]Event{{Kind: EventTurnEnded, IsError: true, Text: "x"}}, false, &Failure{FailureOther, "x"}},
		"stopped":                  {[]Event{{Kind: EventTurnEnded, IsError: true}}, true, &Failure{Kind: FailureStopped}},
	} {
		talk := asked(t, called("t1", "run_command", ToolInput{Command: "sleep 9"}))
		if test.isStopping {
			talk.turn = TurnStopping
		}
		for _, event := range test.events {
			talk.take(event)
		}
		if !reflect.DeepEqual(talk.failure, test.want) || talk.turn != TurnIdle || talk.items[1].State != StateUnfinished {
			t.Errorf("%s: failure = %+v, turn = %s, item = %+v", name, talk.failure, talk.turn, talk.items[1])
		}
	}
}

func TestTranscriptOfAnEarlierChatHasNothingRunning(t *testing.T) {
	talk := newTranscript([]Item{{Kind: KindCommand, State: StateRunning}, {Position: 1, Kind: KindUser, State: StateDone}})
	if talk.items[0].State != StateUnfinished || talk.items[1].State != StateDone || !talk.isAnswered() {
		t.Errorf("items = %+v", talk.items)
	}
}

func TestTranscriptKnowsTheContextOnceItsWindowIsKnown(t *testing.T) {
	talk := asked(t, Event{Kind: EventMeasured, Context: ContextUse{Used: 12000}})
	if got := talk.contextUse(); got != nil {
		t.Errorf("context = %+v before the window is known", got)
	}
	talk.take(Event{Kind: EventMeasured, Context: ContextUse{Used: 12500, Window: 200000}})
	talk.take(Event{Kind: EventMeasured, Context: ContextUse{Used: 14000}})
	if got := talk.contextUse(); got == nil || *got != (ContextUse{Used: 14000, Window: 200000}) {
		t.Errorf("context = %+v, want the new size in the same window", got)
	}
}

func answeredWithRules(id, status, text string) Event {
	event := answered(id, status, nil)
	event.Answer.Rules = &ToolRules{HostID: "h1", HostName: "web-1", Text: text}
	return event
}

func TestTranscriptShowsTheRulesAfterTheSessionThatBroughtThem(t *testing.T) {
	talk := asked(t, called("o", "open_session", ToolInput{}), answeredWithRules("o", "", "- No restarts."))
	if len(talk.items) != 3 || talk.items[1].Kind != KindTool || talk.items[1].State != StateDone {
		t.Fatalf("items = %+v, want the session and the rules", talk.items)
	}
	want := Item{Position: 2, Kind: KindRules, State: StateDone, Text: "web-1", Tool: "h1"}
	if got := talk.items[2]; !reflect.DeepEqual(got, want) {
		t.Errorf("rules = %+v, want %+v", got, want)
	}
}

func TestTranscriptShowsTheRulesInPlaceOfTheCallTheyStopped(t *testing.T) {
	for text, state := range map[string]ItemState{"- Ask first.": StateDone, "": StateRemoved} {
		call := called("c", "run_command", ToolInput{SessionID: "s1", Command: "df -h"})
		talk := asked(t, call, answeredWithRules("c", "rules_changed", text))
		want := Item{Position: 1, Kind: KindRules, State: state, Text: "web-1", Tool: "h1"}
		if len(talk.items) != 2 || !reflect.DeepEqual(talk.items[1], want) {
			t.Errorf("with %q items = %+v, want %+v", text, talk.items, want)
		}
	}
}

func TestTranscriptShowsThatUnreadableRulesStoppedACommand(t *testing.T) {
	call := called("c", "run_command", ToolInput{SessionID: "s1", Command: "df -h"})
	if item := asked(t, call, answered("c", "rules_unreadable", nil)).items[1]; item.Kind != KindCommand || item.State != StateFailed {
		t.Errorf("command = %+v, want it failed", item)
	}
}

func TestTranscriptNotesTheAgentThatWasOpenedAndALetterThatReachedNobody(t *testing.T) {
	talk := asked(
		t,
		called("1", openAgent, ToolInput{Message: "Which release?"}),
		Event{Kind: EventAnswered, Answer: ToolAnswer{ID: "1", Status: "sent", Agent: 2, Model: "haiku", Effort: "low"}},
		called("2", openAgent, ToolInput{Message: "And there?"}),
		Event{Kind: EventAnswered, Answer: ToolAnswer{ID: "2", IsError: true}},
		called("3", messageAgent, ToolInput{Agent: 4, Message: "Are you there?"}),
		Event{Kind: EventAnswered, Answer: ToolAnswer{ID: "3", IsError: true}},
	)
	want := []Item{
		{Position: 1, Kind: KindOpenedAgent, State: StateDone, Text: "Which release?", Tool: "2", Engine: Engine{Model: "haiku", Effort: "low"}},
		{Position: 2, Kind: KindOpenedAgent, State: StateFailed, Text: "And there?"},
		{Position: 3, Kind: KindToAgent, State: StateFailed, Text: "Are you there?", Tool: "4"},
	}
	if !reflect.DeepEqual(talk.items[1:], want) {
		t.Errorf("items = %+v", talk.items[1:])
	}
}
