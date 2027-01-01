package chat

import (
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// The names Claude Code gives to what the relay offers.
const (
	serverName = "pegasus"
	toolPrefix = "mcp__pegasus__"
	runCommand = "run_command"
	// messageAgent is the tool of internal/mcp by which agents of the chat write to each
	// other.
	messageAgent = "message_agent"
	// openAgent is the one by which an agent opens another.
	openAgent = "open_agent"
	// readSkillFile is the tool of internal/mcp that reads the files of a skill.
	readSkillFile = "read_skill_file"
	queryDatabase = "query_database"
	connected     = "connected"
)

// transcript is what was said and done in a chat, and whose turn it is. It is pure:
// it takes the events of the stream and tells what changed.
type transcript struct {
	items   []Item
	turn    Turn
	failure *Failure
	// calls has the item of each call that has no answer yet.
	calls map[string]int
	// writing is the item of the text that is being written, or -1.
	writing int
	// isReady is whether Claude Code listed its tools, and they were those of Pegasus.
	isReady bool
	// refusal is the failure of a request, until the turn ends with it or goes on.
	refusal *Failure
	// isCut is set when the user interrupts the calls that are open, until the agent reads
	// what they wrote instead.
	isCut   bool
	context ContextUse
	changed map[int]bool
	growth  *Growth
}

func newTranscript(items []Item) *transcript {
	t := &transcript{items: items, turn: TurnIdle, writing: -1, calls: map[string]int{}, changed: map[int]bool{}}
	for index := range t.items {
		t.items[index].State = settledState(t.items[index].State)
	}
	return t
}

// settledState is what becomes of an item nobody hears about any more.
func settledState(state ItemState) ItemState {
	if state == StateRunning {
		return StateUnfinished
	}
	return state
}

func questionItem(message Message, skill string) Item {
	return Item{
		Kind: KindUser, State: StateDone, Text: message.Text, Attachments: filesOf(message.Attachments), Tool: skill,
	}
}

// begin begins a turn with what the user or other agents wrote.
func (t *transcript) begin(written []Item) {
	for _, item := range written {
		t.add(item)
	}
	t.turn, t.failure, t.refusal, t.isCut = TurnWorking, nil, nil, false
}

// join adds what the agent reads in the middle of its work. A stop that was asked for
// stays.
func (t *transcript) join(item Item) {
	t.settleWriting()
	t.add(item)
	if t.turn != TurnStopping {
		t.begin(nil)
	}
}

// wasCut tells whether a call that failed was ended by the user.
func (t *transcript) wasCut() bool { return t.isCut || t.turn == TurnStopping }

// isAnswered tells whether the agent ever said or did something.
func (t *transcript) isAnswered() bool {
	return slices.ContainsFunc(t.items, func(item Item) bool { return !item.beginsTurn() })
}

// beginsTurn tells what was written to the agent from what it said and did.
func (i Item) beginsTurn() bool { return i.Kind == KindUser || i.Kind == KindFromAgent }

// lastWords returns what the agent said last in the turn that ended, or nothing.
func (t *transcript) lastWords() string {
	for _, item := range slices.Backward(t.items) {
		if item.beginsTurn() {
			return ""
		}
		if item.Kind == KindAgent && item.Text != "" {
			return item.Text
		}
	}
	return ""
}

// take adds what one event says. It reports false when Claude Code can do something
// that is not of Pegasus: the process must end then.
func (t *transcript) take(event Event) bool {
	switch event.Kind {
	case EventReady:
		return t.checkTools(event)
	case EventCalled:
		return t.call(event.Call)
	default:
		t.note(event)
		return true
	}
}

func (t *transcript) note(event Event) {
	switch event.Kind {
	case EventRestarted:
		t.restart()
	case EventGrew:
		t.grow(event.Text)
	case EventSaid:
		t.say(event.Text)
	case EventAnswered:
		t.answer(event.Answer)
	case EventRetrying:
		t.proceed(TurnRetrying)
	case EventFailed:
		t.refusal = classifyFailure(event.Category, event.Text)
	case EventMeasured:
		t.measure(event.Context)
	case EventTurnEnded:
		t.endTurn(t.failureOf(event))
	}
}

func (t *transcript) measure(use ContextUse) {
	t.context.Used = use.Used
	if use.Window > 0 {
		t.context.Window = use.Window
	}
}

// contextUse is nil until the window is known.
func (t *transcript) contextUse() *ContextUse {
	if t.context.Window == 0 {
		return nil
	}
	use := t.context
	return &use
}

// checkTools refuses anything but the tools of Pegasus. Nothing else was asked for,
// but a later version or a managed setting could add some, and those would pass by
// the approvals.
func (t *transcript) checkTools(event Event) bool {
	if slices.ContainsFunc(event.Tools, isForeign) {
		t.endTurn(&Failure{Kind: FailureForeignTool})
		return false
	}
	if event.Servers[serverName] != connected {
		t.endTurn(&Failure{Kind: FailureNotConnected})
		return false
	}
	t.isReady = true
	t.proceed(TurnWorking)
	return true
}

func isForeign(tool string) bool { return !strings.HasPrefix(tool, toolPrefix) }

// proceed notes that the agent does something. A stop that was asked for stays.
func (t *transcript) proceed(turn Turn) {
	if t.turn != TurnStopping {
		t.turn = turn
	}
}

// restart empties a text that was cut off: the model writes it again.
func (t *transcript) restart() {
	t.proceed(TurnWorking)
	if t.writing >= 0 {
		t.items[t.writing].Text = ""
		t.touch(t.writing)
	}
}

func (t *transcript) grow(text string) {
	t.proceed(TurnWorking)
	if t.writing < 0 {
		t.writing = t.add(Item{Kind: KindAgent, State: StateRunning, Text: text})
		return
	}
	t.items[t.writing].Text += text
	if t.growth == nil {
		t.growth = &Growth{Position: t.writing}
	}
	t.growth.Text += text
}

func (t *transcript) say(text string) {
	t.proceed(TurnWorking)
	if t.writing < 0 {
		t.add(Item{Kind: KindAgent, State: StateDone, Text: text})
		return
	}
	t.items[t.writing].Text = text
	t.settleWriting()
}

func (t *transcript) settleWriting() {
	if t.writing < 0 {
		return
	}
	t.items[t.writing].State = StateDone
	t.touch(t.writing)
	t.writing = -1
}

func (t *transcript) call(call ToolCall) bool {
	if !t.isReady || isForeign(call.Tool) {
		t.endTurn(&Failure{Kind: FailureForeignTool})
		return false
	}
	t.proceed(TurnWorking)
	t.settleWriting()
	item := itemOf(call)
	if last := len(t.items) - 1; last >= 0 && isRepeated(t.items[last], item) {
		t.items[last].State = StateRunning
		t.calls[call.ID] = last
		t.touch(last)
		return true
	}
	t.calls[call.ID] = t.add(item)
	return true
}

func itemOf(call ToolCall) Item {
	item := Item{
		Kind: KindTool, State: StateRunning, Tool: strings.TrimPrefix(call.Tool, toolPrefix),
		Text: visibleText(call.Input.RemotePath + call.Input.Table), SessionID: session.ID(call.Input.SessionID),
		ConnectionID: call.Input.ConnectionID, Database: call.Input.Database,
	}
	switch item.Tool {
	case runCommand:
		item.Kind, item.Text = KindCommand, visibleText(call.Input.Command)
	case queryDatabase:
		item.Kind, item.Text = KindQuery, visibleQuery(call.Input.Query)
	case readSkillFile:
		item.Text = visibleText(skillFileName(call.Input.Skill, call.Input.Path))
	case messageAgent:
		item.Kind, item.Text, item.Tool = KindToAgent, shortened(call.Input.Message), call.Input.Agent.String()
	case openAgent:
		item.Kind, item.Text, item.Tool = KindOpenedAgent, shortened(call.Input.Message), ""
	}
	return item
}

// shortened keeps a message that the tool is going to refuse from filling the chat.
func shortened(text string) string {
	if len(text) <= MaxAgentMessageBytes {
		return text
	}
	return strings.ToValidUTF8(text[:MaxAgentMessageBytes], "") + "…"
}

// visibleText writes out what would not be seen or would change how the rest looks.
func visibleText(text string) string { return joinedParts(session.VisibleCommand(cutText(text))) }

// visibleQuery is the same text that the request about the query has, which is how the
// window finds the one by the other.
func visibleQuery(query string) string { return joinedParts(session.VisibleQuery(cutText(query))) }

func cutText(text string) string {
	if len(text) > session.MaxCommandBytes {
		return text[:session.MaxCommandBytes] + "…"
	}
	return text
}

func joinedParts(parts []session.CommandPart) string {
	var joined strings.Builder
	for _, part := range parts {
		joined.WriteString(part.Text)
	}
	return joined.String()
}

// isRepeated keeps an agent that waits for a command from filling the chat with
// "Read the terminal".
func isRepeated(last, item Item) bool {
	return item.Kind == KindTool && last.Kind == KindTool && last.Tool == item.Tool &&
		last.Text == item.Text && last.SessionID == item.SessionID &&
		last.ConnectionID == item.ConnectionID && last.Database == item.Database
}

func (t *transcript) answer(answer ToolAnswer) {
	position, isKnown := t.calls[answer.ID]
	if !isKnown {
		return
	}
	delete(t.calls, answer.ID)
	item := &t.items[position]
	t.noteAnswer(item, answer)
	t.touch(position)
	if item.Kind == KindTool {
		t.finishEarlierCommand(item.SessionID, answer)
	}
	if answer.Rules != nil {
		t.showRules(position, answer)
	}
}

// noteAnswer writes in the line of a call how it ended.
func (t *transcript) noteAnswer(item *Item, answer ToolAnswer) {
	if item.SessionID == "" {
		item.SessionID = session.ID(answer.SessionID)
	}
	item.State = stateOf(answer, item.Kind)
	if item.State == StateFailed && t.wasCut() {
		item.State = StateInterrupted
	}
	noteResult(item, answer)
}

// noteResult keeps on the line what its kind shows of an answer.
func noteResult(item *Item, answer ToolAnswer) {
	switch {
	case item.Kind == KindCommand && item.State == StateDone:
		item.ExitCode = answer.ExitCode
	case item.Kind == KindQuery && answer.Status == statusCompleted:
		item.RowCount = answer.RowCount
	case item.Kind == KindOpenedAgent && !answer.IsError:
		item.Tool, item.Engine = answer.Agent.String(), Engine{Model: answer.Model, Effort: answer.Effort}
	}
}

// showRules tells the user that the agent got their AGENTS.md: after the session that
// brought it, or in place of a call that was refused because of it and did nothing.
func (t *transcript) showRules(position int, answer ToolAnswer) {
	rules := Item{Kind: KindRules, State: StateDone, Text: answer.Rules.HostName, Tool: string(answer.Rules.HostID)}
	if answer.Rules.Text == "" {
		rules.State = StateRemoved
	}
	if answer.Status != statusRulesChanged {
		t.add(rules)
		return
	}
	rules.Position = position
	t.items[position] = rules
}

// finishEarlierCommand takes the end of a command that outlasted its call from a
// later look at the terminal.
func (t *transcript) finishEarlierCommand(id session.ID, answer ToolAnswer) {
	if answer.Status != statusCompleted || answer.ExitCode == nil {
		return
	}
	for position := len(t.items) - 1; position >= 0; position-- {
		item := &t.items[position]
		if item.Kind != KindCommand || item.SessionID != id {
			continue
		}
		if item.State == StateStillRunning {
			item.State, item.ExitCode = StateDone, answer.ExitCode
			t.touch(position)
		}
		return
	}
}

// failureOf is why the turn ended. A request that failed and was repeated with
// success is no failure.
func (t *transcript) failureOf(end Event) *Failure {
	switch {
	case t.turn == TurnStopping:
		return &Failure{Kind: FailureStopped}
	case !end.IsError:
		return nil
	case t.refusal != nil:
		return t.refusal
	default:
		return classifyFailure("", end.Text)
	}
}

// endTurn lets the user write again. No answer comes any more for what is open.
func (t *transcript) endTurn(failure *Failure) {
	t.settleWriting()
	for id, position := range t.calls {
		t.items[position].State = settledState(t.items[position].State)
		t.touch(position)
		delete(t.calls, id)
	}
	t.turn, t.failure, t.refusal, t.isCut = TurnIdle, failure, nil, false
}

func (t *transcript) add(item Item) int {
	item.Position = len(t.items)
	t.items = append(t.items, item)
	t.touch(item.Position)
	return item.Position
}

func (t *transcript) touch(position int) { t.changed[position] = true }

// takeChanges returns the items that changed since the last call, in order, and the
// growth of the text that is being written when that item itself is not among them.
func (t *transcript) takeChanges() ([]Item, *Growth) {
	items := make([]Item, 0, len(t.changed))
	growth := t.growth
	for position := range t.changed {
		items = append(items, t.items[position])
		if growth != nil && growth.Position == position {
			growth = nil
		}
	}
	slices.SortFunc(items, func(a, b Item) int { return a.Position - b.Position })
	clear(t.changed)
	t.growth = nil
	return items, growth
}
