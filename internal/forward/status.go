package forward

import "github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"

// State is what a forward is doing.
//
//	if status.State == forward.StateActive { /* offer to stop it */ }
type State string

// The states of a forward.
const (
	// StateStopped means nothing listens.
	StateStopped State = "stopped"
	// StateActive means the local port accepts connections.
	StateActive State = "active"
	// StateFailed means it could not start or stopped listening on its own.
	StateFailed State = "failed"
)

// Status is the state of one forward, as the user sees it. An active forward
// has a Code when its last connection could not reach the remote service.
//
//	runner := forward.NewRunner(network, sessions, func(status forward.Status) { show(status) })
type Status struct {
	ForwardID ID                `json:"forwardId"`
	HostID    host.ID           `json:"hostId"`
	State     State             `json:"state"`
	Code      string            `json:"code,omitempty"`
	Params    map[string]string `json:"params,omitempty"`
}

func statusOf(saved Forward, state State, failure *Failure) Status {
	status := Status{ForwardID: saved.ID, HostID: saved.HostID, State: state}
	if failure != nil {
		status.Code, status.Params = failure.code, failure.params
	}
	return status
}
