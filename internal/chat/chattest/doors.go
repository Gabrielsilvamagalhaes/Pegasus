package chattest

import (
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

// FakeDoors keeps what each agent would reach the others by, and which doors are open.
// A test writes for an agent with Of.
//
//	doors := chattest.NewDoors()
//	_, err := doors.Of(1).Write(2, "Which release is it?")
type FakeDoors struct {
	Err error

	mu   sync.Mutex
	open map[chat.AgentNumber]*chat.Colleague
}

// NewDoors returns the keeper with no door open.
//
//	team := chat.NewTeam(newChats, chattest.NewDoors())
func NewDoors() *FakeDoors { return &FakeDoors{open: map[chat.AgentNumber]*chat.Colleague{}} }

// OpenDoor implements chat.DoorKeeper.
//
//	door, err := doors.OpenDoor(colleague)
func (f *FakeDoors) OpenDoor(colleague *chat.Colleague) (chat.Door, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	f.open[colleague.Number()] = colleague
	return fakeDoor{doors: f, number: colleague.Number()}, nil
}

// Of returns the agent behind an open door, or nil.
//
//	colleague := doors.Of(1)
func (f *FakeDoors) Of(number chat.AgentNumber) *chat.Colleague {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.open[number]
}

type fakeDoor struct {
	doors  *FakeDoors
	number chat.AgentNumber
}

func (d fakeDoor) Socket() string { return "/run/pegasus/agent-" + d.number.String() + ".sock" }

func (d fakeDoor) Close() {
	d.doors.mu.Lock()
	defer d.doors.mu.Unlock()
	delete(d.doors.open, d.number)
}
