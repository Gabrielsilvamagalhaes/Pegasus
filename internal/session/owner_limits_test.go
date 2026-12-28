package session

import "testing"

// Every connection is another client, so what is left of each would add up.
func TestAnOpeningThatIsOverLeavesNothingOfItsClient(t *testing.T) {
	desk := newWatchedDesk(t)
	for range 2 {
		if err := desk.reserve("one", "h"); err != nil {
			t.Fatal(err)
		}
		if desk.ownership.opening["one"] != 1 {
			t.Errorf("opening = %v, want one for the client", desk.ownership.opening)
		}
		desk.unreserve("one", "h")
	}
	if len(desk.ownership.opening) != 0 || len(desk.opening) != 0 {
		t.Errorf("opening = %v on %v, want nothing kept", desk.ownership.opening, desk.opening)
	}
}
