package chattest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	initLine = `{"type":"system","subtype":"init","tools":[%s],"mcp_servers":[{"name":"pegasus","status":"connected"}],` +
		`"plugins":[{"name":"superpowers","path":"/plugins/superpowers"}]}`
	ownTool  = `"mcp__pegasus__run_command"`
	startOf  = `{"type":"stream_event","event":{"type":"message_start"},"parent_tool_use_id":null}`
	pieceOf  = `{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%s}},"parent_tool_use_id":null}`
	saidLine = `{"type":"assistant","message":{"content":[{"type":"text","text":%s}]},"parent_tool_use_id":null}`
	callLine = `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"mcp__pegasus__run_command",` +
		`"input":{"session_id":"s1","command":"hostname"}}]},"parent_tool_use_id":null}`
	answerLine = `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1",` +
		`"content":"{\"status\":\"completed\",\"exit_code\":1}"}]},"parent_tool_use_id":null}`
	forkedCallLine = `{"type":"assistant","message":{"content":[{"type":"text","text":"apart"},{"type":"tool_use","id":"toolu_1",` +
		`"name":"mcp__pegasus__run_command","input":{"session_id":"s1","command":"hostname"}}]},"parent_tool_use_id":"forked-command-apart"}`
	forkedAnswerLine = `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1",` +
		`"content":"{\"status\":\"completed\",\"exit_code\":0}"}]},"parent_tool_use_id":"forked-command-apart"}`
	skillsLine = `{"type":"control_response","response":{"subtype":"success","request_id":"pegasus-skills","response":{"commands":[` +
		`{"name":"disk-check","description":"Find what fills a disk (user)","argumentHint":"[path]","source":"user","descriptionEnding":" (user)"},` +
		`{"name":"superpowers:brainstorming","description":"(superpowers) Think first","argumentHint":""},` +
		`{"name":"clear","description":"Clear the context","argumentHint":"[name]","builtin":true},` +
		`{"name":"apart","description":"Work apart (user)","argumentHint":"","source":"user","descriptionEnding":" (user)"}]}}}`
	limitLine   = `{"type":"assistant","message":{"content":[{"type":"text","text":"You've hit your session limit"}]},"error":"rate_limit"}`
	endLine     = `{"type":"result","subtype":"success","is_error":false,"result":""}`
	failLine    = `{"type":"result","subtype":"success","is_error":true,"result":"You've hit your session limit"}`
	stopLine    = `{"type":"result","subtype":"error_during_execution","is_error":true}`
	compactLine = `{"type":"system","subtype":"compact_boundary","compact_metadata":{"trigger":"auto","pre_tokens":390000}}`
	sizeLine    = `{"type":"control_response","response":{"subtype":"success","request_id":"pegasus-context",` +
		`"response":{"totalTokens":%d,"maxTokens":%d}}}`
	crashCode = 3
	// signalCode is what a program ended by SIGINT exits with.
	signalCode = 130
)

func say(format string, args ...any) { _, _ = fmt.Printf(format+"\n", args...) }

func quoted(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

// answer returns the exit code when the process ends with this message, else 0.
func (c *fakeClaude) answer(line string) int {
	// What Claude Code reads as a command.
	isCommand := strings.Contains(line, `"client_composed":false`)
	place, text, _ := readMessage(line)
	_ = os.WriteFile(c.session, nil, recordLimit)
	if text == AskForeign {
		say(initLine, ownTool+`,"Bash"`)
		say(callLine)
		return 0
	}
	say(initLine, ownTool)
	say(startOf)
	return c.answerText(verbOf(isCommand)+place, text)
}

func answerRequest(line string) {
	switch {
	case strings.Contains(line, `"subtype":"initialize"`):
		say(skillsLine)
	case strings.Contains(line, `"subtype":"get_context_usage"`):
		say(sizeLine, ContextUsed, ContextWindow)
	}
}

func (c *fakeClaude) answerText(opening, text string) int {
	switch text {
	case AskForkedSkill:
		sayHostAfter(forkedCallLine + "\n" + forkedAnswerLine)
	case AskCommand:
		sayHostAfter(callLine + "\n" + answerLine + "\n" + startOf)
	case AskLong:
		say(compactLine)
		sayText("I go on.")
	case AskSlow, AskDeaf, AskStone, AskInSteps:
		return c.answerLong(text)
	case AskLimit:
		say(limitLine + "\n" + failLine)
		return 0
	case AskCrash:
		return crash()
	default:
		sayText(opening + "|" + text)
	}
	say(endLine)
	return 0
}

// sayHostAfter answers with the name of the host after the lines of a call.
func sayHostAfter(lines string) {
	say(lines)
	sayText("It is web-prod-1.")
}

func (c *fakeClaude) answerLong(text string) int {
	if text == AskInSteps {
		return c.answerInSteps()
	}
	return c.answerSlowly(text)
}

func crash() int {
	_, _ = fmt.Fprintln(os.Stderr, "out of memory")
	return crashCode
}

func verbOf(isCommand bool) string {
	if isCommand {
		return "You used: "
	}
	return "You said: "
}

func sayText(text string) {
	half := len(text) / 2
	say(pieceOf, quoted(text[:half]))
	say(pieceOf, quoted(text[half:]))
	say(saidLine, quoted(text))
}

func (c *fakeClaude) answerSlowly(text string) int {
	if text == AskStone {
		signal.Ignore(syscall.SIGINT, syscall.SIGTERM)
	}
	say(pieceOf, quoted("One, two"))
	for {
		select {
		case line, isOpen := <-c.lines:
			if !isOpen {
				time.Sleep(time.Hour)
			}
			c.enqueue(line)
			if text == AskSlow && strings.Contains(line, `"interrupt"`) {
				say(saidLine, quoted("One, two"))
				say(stopLine)
				return 0
			}
		case <-c.signals:
			return signalCode
		}
	}
}

type sentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func readMessage(line string) (place, text string, isMessage bool) {
	var read struct {
		Type    string `json:"type"`
		Message struct {
			Content []sentBlock `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal([]byte(line), &read) != nil || read.Type != "user" || len(read.Message.Content) < 2 {
		return "", "", false
	}
	place, text = readBlocks(read.Message.Content)
	return place, text, true
}

// readBlocks joins the place with the types of the files after it. Without a text the
// last file stands for it.
func readBlocks(blocks []sentBlock) (place, text string) {
	last := len(blocks) - 1
	place, text = blocks[0].Text, blocks[last].Text
	for _, block := range blocks[1:last] {
		place += "|" + block.Type + block.Text
	}
	if blocks[last].Type != "text" {
		text = blocks[last].Type
	}
	return place, text
}
