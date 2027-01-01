package app

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

// chatAgentServer is the part of mcp.Server that lets an agent of the chat in.
type chatAgentServer interface {
	ServeDoor(ctx context.Context, door mcp.Door) error
}

// chatAgentDoors is the chat.DoorKeeper: a socket for each agent, beside the one that
// all agents share, so that Pegasus knows which one calls. It implements
// chatAgentTerminals too.
type chatAgentDoors struct {
	server chatAgentServer
	tabs   chatAgentTabs
	models *chatModelList
	folder string
	// tell is called after an agent came, with no lock held.
	tell   func()
	skills skillfiles.Library

	mutex sync.Mutex
	// clients has who came last through each door that is open, and nobody before.
	clients map[chat.AgentNumber]session.OwnerID
	// chosen is the tab the user chose for each, which it may be told before it comes.
	chosen map[chat.AgentNumber]session.ID
}

func newChatAgentDoors(
	server chatAgentServer, tabs chatAgentTabs, models chatModelSource, folder string, skills skillfiles.Library, tell func(),
) *chatAgentDoors {
	return &chatAgentDoors{
		server: server, tabs: tabs, folder: folder, tell: tell, models: &chatModelList{source: models}, skills: skills,
		clients: map[chat.AgentNumber]session.OwnerID{}, chosen: map[chat.AgentNumber]session.ID{},
	}
}

// chatAgentDoor implements chat.Door.
type chatAgentDoor struct {
	socket string
	stop   context.CancelFunc
	served chan struct{}
	forget func()
}

// Socket implements chat.Door.
func (d *chatAgentDoor) Socket() string { return d.socket }

// Close implements chat.Door.
func (d *chatAgentDoor) Close() {
	d.stop()
	<-d.served
	d.forget()
}

// OpenDoor implements chat.DoorKeeper.
func (c *chatAgentDoors) OpenDoor(colleague *chat.Colleague) (chat.Door, error) {
	number := colleague.Number()
	name := "agent-" + number.String()
	socket := filepath.Join(c.folder, name+".sock")
	ctx, stop := context.WithCancel(context.Background())
	listener, err := agentsocket.Listen(ctx, socket)
	if err != nil {
		stop()
		return nil, err
	}
	c.expect(number)
	door := &chatAgentDoor{socket: socket, stop: stop, served: make(chan struct{}), forget: func() { c.forget(number) }}
	go func() {
		defer close(door.served)
		c.serve(ctx, colleague, mcp.Door{Listener: listener, Name: name})
	}()
	return door, nil
}

func (c *chatAgentDoors) serve(ctx context.Context, colleague *chat.Colleague, door mcp.Door) {
	door.Tools = c.toolsOf(colleague)
	door.Arrived = func(client mcp.ClientID) { c.arrived(colleague.Number(), session.OwnerID(client)) }
	if err := c.server.ServeDoor(ctx, door); err != nil {
		slog.Error("chat_agent_door_failed", "agent", door.Name, "error", err.Error())
	}
}

func (c *chatAgentDoors) toolsOf(colleague *chat.Colleague) []mcp.Tool {
	tools := []mcp.Tool{mcp.NewReadSkillFileTool(chatSkillFiles{chosen: colleague, library: c.skills})}
	if !colleague.IsOneOfSeveral() {
		return tools
	}
	team := chatTeam{colleague: colleague, models: c.models}
	tools = append(tools, mcp.NewListAgentsTool(team), mcp.NewMessageAgentTool(team))
	if colleague.CanOpen() {
		tools = append(tools, mcp.NewOpenAgentTool(team))
	}
	return tools
}

func (c *chatAgentDoors) expect(number chat.AgentNumber) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.clients[number] = ""
}

func (c *chatAgentDoors) arrived(number chat.AgentNumber, client session.OwnerID) {
	c.noteClient(number, client)
	c.tell()
}

func (c *chatAgentDoors) noteClient(number chat.AgentNumber, client session.OwnerID) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.noteTabOf(c.clients[number], "")
	c.clients[number] = client
	c.tabs.NoteChatTab(client, c.chosen[number])
}

func (c *chatAgentDoors) forget(number chat.AgentNumber) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.clients, number)
}

// noteTab tells the sessions where the user sent an agent.
func (c *chatAgentDoors) noteTab(number chat.AgentNumber, id session.ID) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.chosen[number] = id
	c.noteTabOf(c.clients[number], id)
}

// noteTabOf leaves out an agent that has not come in yet: arrived tells of its tab.
func (c *chatAgentDoors) noteTabOf(client session.OwnerID, id session.ID) {
	if client != "" {
		c.tabs.NoteChatTab(client, id)
	}
}

func (c *chatAgentDoors) sessionsOf(number chat.AgentNumber) []session.ID {
	client := c.clientOf(number)
	if client == "" {
		return []session.ID{}
	}
	return c.tabs.OwnedIDs(client)
}

// clientOf is empty for an agent that did not come yet.
func (c *chatAgentDoors) clientOf(number chat.AgentNumber) session.OwnerID {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.clients[number]
}
