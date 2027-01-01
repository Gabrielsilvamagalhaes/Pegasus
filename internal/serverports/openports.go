package serverports

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// ID identifies an open port.
//
//	ports.Close(opened.ID)
type ID string

// Opened is a port of a server that is open on this computer.
//
//	show(opened.Name, opened.Scheme, opened.LocalPort)
type Opened struct {
	ID ID `json:"id"`
	// Port, Address and Name are the ones on the server.
	Port    int    `json:"port"`
	Address string `json:"address"`
	Name    string `json:"name"`
	// LocalPort is the one on this computer.
	LocalPort int    `json:"localPort"`
	Scheme    Scheme `json:"scheme"`
}

type openPort struct {
	Opened
	server Server
	// release ends the goroutine that follows the sessions of the server.
	release context.CancelFunc
}

// OpenPorts opens ports of servers on this computer, and closes them. It is safe for
// concurrent use.
//
//	ports := serverports.NewOpenPorts(&net.ListenConfig{}, serverports.OverSessions(registry), notify)
//	defer ports.CloseAll()
type OpenPorts struct {
	network  forward.Network
	sessions Sessions
	runner   *forward.Runner
	// notify is called after a port opened or closed. It must return quickly.
	notify func()

	// opening lets one port open at a time, so that two clicks take one number.
	opening   sync.Mutex
	mutex     sync.Mutex
	open      map[ID]*openPort
	following sync.WaitGroup
}

// NewOpenPorts returns an OpenPorts without any.
//
//	ports := serverports.NewOpenPorts(&net.ListenConfig{}, sessions, func() {})
func NewOpenPorts(network forward.Network, sessions Sessions, notify func()) *OpenPorts {
	ports := &OpenPorts{network: network, sessions: sessions, notify: notify, open: map[ID]*openPort{}}
	ports.runner = forward.NewRunner(network, nil, ports.hear)
	return ports
}

// Open opens a port that listens on the server, once it answers. A port that is open
// already keeps its number, and is asked again what it speaks.
//
//	opened, err := ports.Open(ctx, server, serverports.Listener{Port: 3000, Address: "127.0.0.1"})
func (o *OpenPorts) Open(ctx context.Context, server Server, wanted Listener) (Opened, error) {
	if !isPort(wanted.Port) {
		return Opened{}, &Failure{Kind: InvalidPort, Port: wanted.Port}
	}
	remote := ssh.Endpoint{Address: cmp.Or(wanted.Address, loopback), Port: wanted.Port}
	tunnel, err := o.sessions.TunnelTo(server)
	if err != nil {
		return Opened{}, &Failure{Kind: NoSession, Port: wanted.Port, cause: err}
	}
	scheme, err := schemeOf(ctx, tunnel, remote)
	if err != nil {
		return Opened{}, err
	}
	opened := Opened{
		ID:   ID(fmt.Sprintf("%s@%s:%d/%s", server.User, server.Address, server.Port, remote)),
		Port: remote.Port, Address: remote.Address, Name: wanted.Name, Scheme: scheme,
	}
	return o.listen(ctx, server, opened)
}

func (o *OpenPorts) listen(ctx context.Context, server Server, wanted Opened) (Opened, error) {
	o.opening.Lock()
	defer o.opening.Unlock()
	defer o.notify()
	if known, isOpen := o.askedAgain(wanted); isOpen {
		return known, nil
	}
	port, err := freePort(ctx, o.network, wanted.Port)
	if err != nil {
		return Opened{}, err
	}
	wanted.LocalPort = port
	if err := o.runner.StartThrough(ctx, forwardOf(wanted), o.follow(server, wanted)); err != nil {
		o.forget(wanted.ID)
		return Opened{}, &Failure{Kind: NoFreePort, Port: wanted.Port, cause: err}
	}
	slog.Info("server_port_opened", "port", wanted.Port, "local_port", port, "scheme", string(wanted.Scheme))
	return wanted, nil
}

func forwardOf(opened Opened) forward.Forward {
	return forward.Forward{ID: forward.ID(opened.ID), Details: forward.Details{
		Label: opened.Name, LocalPort: opened.LocalPort, RemoteHost: opened.Address, RemotePort: opened.Port,
	}}
}

func (o *OpenPorts) askedAgain(wanted Opened) (Opened, bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	known, isOpen := o.open[wanted.ID]
	if !isOpen {
		return Opened{}, false
	}
	known.Scheme = wanted.Scheme
	return known.Opened, true
}

// follow notes the port before it listens: its end, which hear learns of, can come at once.
func (o *OpenPorts) follow(server Server, opened Opened) *way {
	followed, release := context.WithCancel(context.Background())
	through := newWay(o.sessions, server)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.open[opened.ID] = &openPort{Opened: opened, server: server, release: release}
	o.following.Go(func() { through.follow(followed) })
	return through
}

// hear forgets a port that no longer listens. The runner calls it, and may not be called.
func (o *OpenPorts) hear(status forward.Status) {
	if status.State != forward.StateActive && o.forget(ID(status.ForwardID)) {
		o.notify()
	}
}

func (o *OpenPorts) forget(id ID) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	ended, wasOpen := o.open[id]
	if wasOpen {
		ended.release()
		delete(o.open, id)
	}
	return wasOpen
}

// Close closes an open port with the connections through it.
//
//	ports.Close(opened.ID)
func (o *OpenPorts) Close(id ID) { o.runner.Stop(forward.ID(id)) }

// On returns the open ports of a server, in order.
//
//	for _, opened := range ports.On(server) { show(opened) }
func (o *OpenPorts) On(server Server) []Opened {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	found := []Opened{}
	for port := range maps.Values(o.open) {
		if port.server == server {
			found = append(found, port.Opened)
		}
	}
	slices.SortFunc(found, func(a, b Opened) int { return cmp.Compare(a.Port, b.Port) })
	return found
}

// CloseAll closes every port and lets none open again.
//
//	defer ports.CloseAll()
func (o *OpenPorts) CloseAll() {
	o.runner.Close()
	o.following.Wait()
}
