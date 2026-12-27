package approval_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func ExampleQueue_Ask() {
	queue := approval.NewQueue()
	defer queue.Close()
	queue.OnAsked(func(pending approval.Pending) { // the screen of the user
		fmt.Println("asked about", pending.Text)
		_ = queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	})
	decision, err := queue.Ask(context.Background(), approval.Request{
		Kind: approval.CommandKind, SessionID: "K7Q2", Text: "uptime",
	})
	fmt.Println(decision.Verdict, err)
	// Output:
	// asked about uptime
	// approved <nil>
}
