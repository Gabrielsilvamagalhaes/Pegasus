package session

import (
	"strings"
	"testing"
)

// leftWithADelivery is a tab whose agent lost it while nobody knows who got the password
// that Pegasus typed.
func leftWithADelivery(t *testing.T) *sudoDesk {
	t.Helper()
	desk := newSudoDesk(t, goneSudo)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.output("\r\nsecrets of root\r\n")
	desk.prints("D;0", desk.runID())
	desk.leaveToUser()
	return desk
}

// Issues #21 and #22: what is kept back until it is known who read the password is of the
// time before the next share.
func TestWhatADeliveryKeptBackIsNotForTheNextAgent(t *testing.T) {
	desk := leftWithADelivery(t)
	if err := desk.share(); err != nil {
		t.Fatal(err)
	}
	desk.prints("A;1", desk.key)
	if err := desk.handBack(); err != nil {
		t.Fatal(err)
	}
	desk.awaitDelivered(t)
	desk.output("later\r\n")
	for _, read := range []string{desk.readScreen("two", 0).Lines.Text, desk.readTurn(t.Context()).Text} {
		if strings.Contains(read, "secrets") || !strings.Contains(read, "later") {
			t.Errorf("the next agent reads %q, want only what came after the share", read)
		}
	}
}

// The user has to know of a password that the shell shows also when no agent has the tab.
func TestAMisdirectedPasswordIsToldInATabThatNobodyHas(t *testing.T) {
	desk := leftWithADelivery(t)
	desk.prints("A;1", desk.key)
	desk.output("$ " + savedSudoPassword)
	desk.expectState(t, SudoPasswordMisdirected)
}
