package main

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

const (
	notRunningText = "Pegasus is not running"
	// unreachableCode is in the range JSON-RPC leaves to the implementation.
	unreachableCode = -32000
)

// request is all the relay ever reads of a message: enough to answer it.
type request struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}

type refusal struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   refusalReason   `json:"error"`
}

type refusalReason struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func unreachableText(err error) string {
	if errors.Is(err, agentsocket.ErrNotRunning) {
		return notRunningText
	}
	return "Pegasus cannot be reached: " + err.Error()
}

// refuseRequests answers every request with message until the agent closes
// stdin. Exiting instead would leave the agent with a server that died for no
// stated reason. It answers more than the first request because a client may
// try `server/discover` and then fall back to `initialize`, and only shows the
// error of the last one.
func refuseRequests(stdin io.Reader, stdout io.Writer, message string) error {
	requests, answers := json.NewDecoder(stdin), json.NewEncoder(stdout)
	for {
		var received request
		if err := requests.Decode(&received); err != nil {
			return ignoreEnd(err)
		}
		if received.ID == nil || received.Method == "" {
			continue // a notification or a response, which get no answer
		}
		reason := refusalReason{Code: unreachableCode, Message: message}
		if err := answers.Encode(refusal{Version: "2.0", ID: received.ID, Error: reason}); err != nil {
			return err
		}
	}
}

func ignoreEnd(err error) error {
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
