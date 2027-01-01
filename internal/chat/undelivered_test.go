package chat

import (
	"slices"
	"testing"
)

// Pegasus can close while the process that gets a letter starts. Then the letter was lost,
// and who wrote it waited for an answer that never came.
func TestALetterOnItsWayIsNotLost(t *testing.T) {
	question, answer := letter{from: 1, text: "How full?", wantsAnswer: true}, letter{from: 3, text: "71 %"}
	s := &seat{reading: []letter{question}, inbox: []letter{answer}, owes: map[AgentNumber]bool{2: true}}
	s.shown.Turn = TurnIdle
	if letters, owes := s.undelivered(); !slices.Equal(letters, []letter{question, answer}) || !slices.Equal(owes, []AgentNumber{2}) {
		t.Errorf("before the turn: letters = %+v, owes %v", letters, owes)
	}
	s.shown.Turn = TurnWorking
	if letters, owes := s.undelivered(); !slices.Equal(letters, []letter{answer}) || !slices.Equal(owes, []AgentNumber{2, 1}) {
		t.Errorf("in the turn: letters = %+v, owes %v", letters, owes)
	}
}
