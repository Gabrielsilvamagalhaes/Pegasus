// Package refusal turns an agent away in terms it understands: a JSON-RPC
// error for each request, without running an MCP server. The relay uses it when
// the application is closed, the server when it is full.
package refusal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
)

// code is in the range JSON-RPC leaves to the implementation.
const code = -32000

// message is all that is read of what the agent sends. Everything stays raw,
// so a member of the wrong type does not hide the ID needed to answer.
type message struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

type answer struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   reason          `json:"error"`
}

type reason struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// AnswerRequests refuses every request with text until the agent stops
// sending. Hanging up instead would leave the agent with a server that died for
// no stated reason. It answers more than the first request because a client may
// try `server/discover` and then fall back to `initialize`, and only shows the
// error of the last one.
//
//	err := refusal.AnswerRequests(os.Stdin, os.Stdout, "Pegasus is not running")
func AnswerRequests(agent io.Reader, answers io.Writer, text string) error {
	lines, encoder := bufio.NewReader(agent), json.NewEncoder(answers)
	for {
		line, readErr := lines.ReadBytes('\n')
		if err := refuseLine(line, encoder, text); err != nil {
			return err
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

// refuseLine answers one message, or a batch with a batch. What has no usable
// ID gets no answer: the agent could not tell which request it belongs to.
func refuseLine(line []byte, encoder *json.Encoder, text string) error {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return nil
	}
	if line[0] == '[' {
		if refused := refuseBatch(line, text); len(refused) > 0 {
			return encoder.Encode(refused)
		}
		return nil
	}
	if refused, ok := refuse(line, text); ok {
		return encoder.Encode(refused)
	}
	return nil
}

func refuseBatch(line []byte, text string) []answer {
	var batch []json.RawMessage
	if err := json.Unmarshal(line, &batch); err != nil {
		logUnreadable(err)
		return nil
	}
	refused := []answer{}
	for _, sent := range batch {
		if one, ok := refuse(sent, text); ok {
			refused = append(refused, one)
		}
	}
	return refused
}

func refuse(sent []byte, text string) (answer, bool) {
	var received message
	if err := json.Unmarshal(sent, &received); err != nil {
		logUnreadable(err)
		return answer{}, false
	}
	isResponse := received.Result != nil || received.Error != nil
	if isResponse || !isRequestID(received.ID) {
		return answer{}, false
	}
	return answer{Version: "2.0", ID: received.ID, Error: reason{Code: code, Message: text}}, true
}

// isRequestID accepts what JSON-RPC does: a string or a number. A notification
// has none.
func isRequestID(id json.RawMessage) bool {
	return len(id) > 0 && (id[0] == '"' || id[0] == '-' || id[0] >= '0' && id[0] <= '9')
}

func logUnreadable(err error) {
	slog.Warn("agent_message_unreadable", "error", err.Error())
}
