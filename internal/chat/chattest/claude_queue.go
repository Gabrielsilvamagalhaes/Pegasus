package chattest

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
)

const (
	lifecycleLine = `{"type":"command_lifecycle","command_uuid":%s,"state":%s}`
	cutLine       = `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","is_error":true,` +
		`"content":"The tool call was interrupted before a result was received."}]},"parent_tool_use_id":null}`
)

// queuedMessage is a message the fake did not read yet.
type queuedMessage struct {
	line     string
	id       string
	isUrgent bool
	// isSkill is set for one that waits for the end of the answer.
	isSkill bool
	text    string
}

// WithoutQueueNews has the fake say nothing of its queue, like an earlier Claude Code.
//
//	programs.WithoutQueueNews(t)
func (f *FakePrograms) WithoutQueueNews(t interface{ Setenv(key, value string) }) {
	t.Setenv(quietName, "1")
}

func sayOfQueue(id, state string) {
	if os.Getenv(quietName) == "" {
		say(lifecycleLine, quoted(id), quoted(state))
	}
}

// queueLine has what a line says of the queue.
type queueLine struct {
	UUID           string `json:"uuid"`
	Priority       string `json:"priority"`
	ClientComposed bool   `json:"client_composed"`
	Request        struct {
		Subtype string `json:"subtype"`
		UUID    string `json:"message_uuid"`
	} `json:"request"`
}

// enqueue takes a message, or does what a request about the queue asks for. It reports
// false for any other line.
func (c *fakeClaude) enqueue(line string) bool {
	var read queueLine
	_ = json.Unmarshal([]byte(line), &read)
	if read.Request.Subtype == "cancel_async_message" {
		c.withdraw(read.Request.UUID)
		return true
	}
	_, text, isMessage := readMessage(line)
	if !isMessage {
		return false
	}
	c.queue = append(c.queue, queuedMessage{
		line: line, id: read.UUID, isUrgent: read.Priority == "now", isSkill: !read.ClientComposed, text: text,
	})
	sayOfQueue(read.UUID, "queued")
	return true
}

func (c *fakeClaude) withdraw(id string) {
	at := slices.IndexFunc(c.queue, func(m queuedMessage) bool { return m.id == id })
	if at >= 0 {
		c.queue = slices.Delete(c.queue, at, at+1)
		sayOfQueue(id, "cancelled")
	}
}

// answerQueue begins a turn with each message that waits, the urgent ones first.
func (c *fakeClaude) answerQueue() int {
	for len(c.queue) > 0 {
		at := max(slices.IndexFunc(c.queue, func(m queuedMessage) bool { return m.isUrgent }), 0)
		next := c.queue[at]
		c.queue = slices.Delete(c.queue, at, at+1)
		sayOfQueue(next.id, "started")
		if code := c.answer(next.line); code != 0 {
			return code
		}
		sayOfQueue(next.id, "completed")
	}
	return 0
}

// answerInSteps runs a command until a message says EndStep, and reads then what waits. A
// request to stop or an urgent message cuts the command off.
func (c *fakeClaude) answerInSteps() int {
	say(callLine)
	for line := range c.lines {
		c.enqueue(line)
		isUrgent := slices.ContainsFunc(c.queue, func(m queuedMessage) bool { return m.isUrgent })
		switch {
		case isUrgent:
			say(cutLine + "\n" + endLine)
			return 0
		case strings.Contains(line, `"interrupt"`):
			say(cutLine + "\n" + stopLine)
			return 0
		case slices.ContainsFunc(c.queue, func(m queuedMessage) bool { return m.text == EndStep }):
			say(answerLine)
			c.readInStep()
			return 0
		}
	}
	return 0
}

func (c *fakeClaude) readInStep() {
	var texts []string
	c.queue = slices.DeleteFunc(c.queue, func(m queuedMessage) bool {
		if !m.isSkill {
			sayOfQueue(m.id, "started")
			texts = append(texts, m.text)
		}
		return !m.isSkill
	})
	say(startOf)
	sayText("I read: " + strings.Join(texts, ", "))
	say(endLine)
}
