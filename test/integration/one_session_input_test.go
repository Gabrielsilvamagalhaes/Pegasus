//go:build integration

package integration

import (
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// asksTwice is itself on the screen, so what it prints is not in it as one text.
const asksTwice = `printf 'First%s ' '?'; read -r a; printf 'Second%s ' '?'; read -r b; echo "got <$a> <$b>"`

func (d *sharedTabDesk) sendsInput(t *testing.T, input mcp.SendInputInput) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	input.SessionID = d.id
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: string(mcp.SendInputName), Arguments: input})
		results <- result
	}()
	return results
}

// Issues #21 and #22: the agent answers once in the tab, and the user the second time,
// after they stopped sharing it.
func TestOneSessionTakesInputsUntilTheUserStopsSharing(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newSharedTabDesk(t, server, user)
		interrupt, yes := mcp.SendInputInput{Keys: "ctrl+c"}, mcp.SendInputInput{Text: "agent", Keys: "enter"}
		desk.getsTab(t)
		desk.press(t, "x\x7f") // so that the user is in control
		for _, input := range []mcp.SendInputInput{interrupt, yes} {
			if answer := receiveWithin(t, desk.sendsInput(t, input)); !strings.Contains(answer.Content[0].(*mcpsdk.TextContent).Text, string(mcp.StatusUserInControl)) {
				t.Errorf("send_input = %+v before the hand-over, want the user in control", answer)
			}
		}
		desk.handBack(t)
		desk.start(t, asksTwice)
		desk.expect(t, "First? ")
		answered := desk.sendsInput(t, yes)
		if asked := receiveWithin(t, desk.asked); asked.Kind != approval.InputKind {
			t.Errorf("asked %+v, want the input", asked)
		} else {
			check(t, desk.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}))
		}
		desk.expect(t, "Second? ")
		receiveWithin(t, answered)
		waiting := desk.sendsInput(t, yes)
		receiveWithin(t, desk.asked)
		check(t, desk.agents.StopSharing(desk.id))
		for _, results := range []<-chan *mcpsdk.CallToolResult{waiting, desk.sendsInput(t, interrupt)} {
			if text := receiveWithin(t, results).Content[0].(*mcpsdk.TextContent).Text; !strings.Contains(text, "no open session with this session_id") {
				t.Errorf("send_input = %q, want no such session", text)
			}
		}
		if len(desk.queue.Pending()) != 0 || len(desk.asked) != 0 {
			t.Error("a request is still shown")
		}
		desk.press(t, "user\r")
		desk.expect(t, "got <agent> <user>")
	})
}
