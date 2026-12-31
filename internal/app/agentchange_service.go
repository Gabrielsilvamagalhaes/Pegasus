package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of the agent changes, translated under errors in
// locales/en/agentchanges.json. The others come from packages agentchange and files.
const (
	codeAgentChangeNotConnected ErrorCode = "agentchanges.not_connected"
	codeAgentChangeUnknown      ErrorCode = "agentchanges.unknown"
)

// agentChangesChanged tells that the list is to be read again.
const agentChangesChanged = "agentchanges:changed"

// expiryInterval is how often old versions are deleted while the application is open.
const expiryInterval = time.Hour

// AgentChangeReach says whether a change can be undone right now.
//
//	if change.Reach == ReachSaved { offerToConnect(change.HostID) }
type AgentChangeReach string

// The ways to reach the server of a change.
const (
	// ReachConnected means that a session of the same login is open.
	ReachConnected AgentChangeReach = "connected"
	// ReachSaved means that the user can connect to the saved host.
	ReachSaved AgentChangeReach = "saved"
	// ReachGone means that the host is deleted, or has another address or user now.
	ReachGone AgentChangeReach = "gone"
)

// AgentChange is what an agent did to one file, as the frontend lists it.
//
//	AgentChange{ID: change.ID, Path: change.Path, Added: change.LinesAdded, CanTurn: change.CanTurn()}
type AgentChange struct {
	ID agentchange.ID `json:"id"`
	// At is in milliseconds since 1970.
	At       int64                `json:"at"`
	Undone   bool                 `json:"undone"`
	Tool     agentchange.Tool     `json:"tool"`
	Approval agentchange.Approval `json:"approval"`
	HostID   host.ID              `json:"hostId"`
	HostName string               `json:"hostName"`
	User     string               `json:"user"`
	Path     string               `json:"path"`
	// Created is set when there was no file before.
	Created bool `json:"created"`
	// BeforeSize is what the replaced file had, in bytes.
	BeforeSize int64 `json:"beforeSize"`
	HasLines   bool  `json:"hasLines"`
	Added      int   `json:"added"`
	Removed    int   `json:"removed"`
	// Missing is why the earlier version is not kept, or empty.
	Missing agentchange.Missing `json:"missing"`
	// CanTurn tells whether it can be undone, or redone when Undone is set.
	CanTurn bool             `json:"canTurn"`
	Reach   AgentChangeReach `json:"reach"`
	// Batch names the copy of a folder that the file came with, and BatchFolder is where
	// that is on the server. Both are empty for a file on its own.
	Batch       agentchange.BatchID `json:"batch"`
	BatchFolder string              `json:"batchFolder"`
	// Size is what the agent left, in bytes.
	Size int64 `json:"size"`
}

// AgentChangeOutcome is the answer of an undo or a redo. Changed is nil when it was done.
//
//	if outcome.Changed != nil { ask(outcome.Changed) }
type AgentChangeOutcome struct {
	Changed *ChangedSince `json:"changed"`
}

// ChangedSince is a file that somebody changed after the agent. Nothing was done to it.
//
//	outcome, err = service.UndoAgentChange(ctx, id, outcome.Changed.Version)
type ChangedSince struct {
	Exists bool `json:"exists"`
	// ModifiedAt is in milliseconds since 1970, by the clock of the server.
	ModifiedAt int64         `json:"modifiedAt"`
	Version    files.Version `json:"version"`
	// Effect is what going on would do to the file.
	Effect linediff.Comparison `json:"effect"`
}

// agentHistory is the part of agentchange.History this service uses.
type agentHistory interface {
	List(ctx context.Context) ([]agentchange.Change, error)
	Difference(ctx context.Context, id agentchange.ID) (linediff.Comparison, error)
	Login(ctx context.Context, id agentchange.ID) (agentchange.Login, error)
	Undo(ctx context.Context, id agentchange.ID, through session.ID, seen files.Version) (agentchange.Outcome, error)
	Redo(ctx context.Context, id agentchange.ID, through session.ID, seen files.Version) (agentchange.Outcome, error)
	BatchLogin(ctx context.Context, batch agentchange.BatchID) (agentchange.Login, error)
	UndoBatch(ctx context.Context, batch agentchange.BatchID, through session.ID) (agentchange.BatchOutcome, error)
	RedoBatch(ctx context.Context, batch agentchange.BatchID, through session.ID) (agentchange.BatchOutcome, error)
	DeleteAll(ctx context.Context) error
	Expire(ctx context.Context) error
}

// openSessions lists the live sessions. *session.Registry implements it.
type openSessions interface{ List() []session.Entry }

// savedHosts lists the hosts. *host.Repository implements it.
type savedHosts interface {
	List(ctx context.Context) ([]host.Host, error)
}

// AgentChangesService is the user's access to what agents changed in files, and the only
// way to undo it: it has no MCP counterpart. The content of files is in no log.
//
//	service := NewAgentChangesService(history, registry, hosts)
type AgentChangesService struct {
	history  agentHistory
	sessions openSessions
	hosts    savedHosts
	// atEnd releases what history works with.
	atEnd func()

	stop    context.CancelFunc
	stopped chan struct{}
}

// NewAgentChangesService returns the service.
//
//	application.NewService(NewAgentChangesService(history, deps.registry, deps.hosts))
func NewAgentChangesService(history agentHistory, sessions openSessions, hosts savedHosts) *AgentChangesService {
	return &AgentChangesService{history: history, sessions: sessions, hosts: hosts, atEnd: func() {}}
}

// ServiceStartup deletes the expired versions, now and every hour. Wails calls it.
//
//	err := service.ServiceStartup(ctx, options)
func (a *AgentChangesService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	ctx, a.stop = context.WithCancel(ctx)
	a.stopped = make(chan struct{})
	go a.expireRegularly(ctx)
	return nil
}

func (a *AgentChangesService) expireRegularly(ctx context.Context) {
	defer close(a.stopped)
	ticker := time.NewTicker(expiryInterval)
	defer ticker.Stop()
	for {
		if err := a.history.Expire(ctx); err != nil && ctx.Err() == nil {
			slog.Error("agent_changes_not_expired", "error", err.Error())
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// ServiceShutdown stops the deletion and waits for it. Wails calls it.
//
//	err := service.ServiceShutdown()
func (a *AgentChangesService) ServiceShutdown() error {
	if a.stop != nil {
		a.stop()
		<-a.stopped
	}
	a.atEnd()
	return nil
}

// ListAgentChanges returns the changes of the last days, newest first.
//
//	changes, err := service.ListAgentChanges(ctx)
func (a *AgentChangesService) ListAgentChanges(ctx context.Context) ([]AgentChange, error) {
	changes, err := a.history.List(ctx)
	if err != nil {
		return nil, codeError(err, agentChangeFailureCode)
	}
	saved, err := a.hosts.List(ctx)
	if err != nil {
		return nil, codeError(err, agentChangeFailureCode)
	}
	listed := make([]AgentChange, 0, len(changes))
	for _, change := range changes {
		shown := shownChange(change)
		shown.Reach = a.reach(change.Login, saved)
		listed = append(listed, shown)
	}
	return listed, nil
}

func shownChange(change agentchange.Change) AgentChange {
	return AgentChange{
		ID: change.ID, At: change.At.UnixMilli(), Undone: change.IsUndone(), Tool: change.Tool, Approval: change.Approval,
		HostID: change.Login.HostID, HostName: change.HostName, User: change.Login.User, Path: change.Path,
		Created: !change.Before.Exists, BeforeSize: change.Before.Size,
		HasLines: change.HasLines, Added: change.LinesAdded, Removed: change.LinesRemoved,
		Missing: change.Missing, CanTurn: change.CanTurn(),
		Batch: change.Batch.ID, BatchFolder: change.Batch.Folder, Size: change.After.Size,
	}
}

func (a *AgentChangesService) reach(login agentchange.Login, saved []host.Host) AgentChangeReach {
	if _, isOpen := a.sessionOf(login); isOpen {
		return ReachConnected
	}
	for _, known := range saved {
		same := agentchange.Login{HostID: known.ID, Address: known.Address, Port: known.Port, User: known.User}
		if same == login {
			return ReachSaved
		}
	}
	return ReachGone
}

// sessionOf finds a session of the same login: another one could write another file, or
// write it as somebody else.
func (a *AgentChangesService) sessionOf(login agentchange.Login) (session.ID, bool) {
	for _, open := range a.sessions.List() {
		if login == (agentchange.Login{HostID: open.HostID, Address: open.Address, Port: open.Port, User: open.User}) {
			return open.SessionID, true
		}
	}
	return "", false
}

// AgentChangeDifference tells what a change did to the file.
//
//	comparison, err := service.AgentChangeDifference(ctx, id)
func (a *AgentChangesService) AgentChangeDifference(ctx context.Context, id agentchange.ID) (linediff.Comparison, error) {
	comparison, err := a.history.Difference(ctx, id)
	if err != nil {
		return linediff.Comparison{}, codeError(err, agentChangeFailureCode)
	}
	return comparison, nil
}

// UndoAgentChange puts the earlier version of the file back. seen is the version that the
// user agreed to lose, empty at first.
//
//	outcome, err := service.UndoAgentChange(ctx, id, "")
func (a *AgentChangesService) UndoAgentChange(
	ctx context.Context, id agentchange.ID, seen files.Version,
) (AgentChangeOutcome, error) {
	return a.turn(ctx, id, seen, "undo", a.history.Undo)
}

// RedoAgentChange makes a change again that was undone.
//
//	outcome, err := service.RedoAgentChange(ctx, id, "")
func (a *AgentChangesService) RedoAgentChange(
	ctx context.Context, id agentchange.ID, seen files.Version,
) (AgentChangeOutcome, error) {
	return a.turn(ctx, id, seen, "redo", a.history.Redo)
}

func (a *AgentChangesService) turn(
	ctx context.Context, id agentchange.ID, seen files.Version, direction string,
	run func(context.Context, agentchange.ID, session.ID, files.Version) (agentchange.Outcome, error),
) (AgentChangeOutcome, error) {
	login, err := a.history.Login(ctx, id)
	if err != nil {
		return AgentChangeOutcome{}, codeError(err, agentChangeFailureCode)
	}
	through, isOpen := a.sessionOf(login)
	if !isOpen {
		return AgentChangeOutcome{}, noSessionOfLogin()
	}
	outcome, err := run(ctx, id, through, seen)
	if err != nil {
		return AgentChangeOutcome{}, codeError(err, agentChangeFailureCode)
	}
	if outcome.Changed != nil {
		return AgentChangeOutcome{Changed: changedSince(outcome.Changed)}, nil
	}
	slog.Info("agent_change_turned", "direction", direction, "change_id", id, "session_id", through)
	return AgentChangeOutcome{}, nil
}

func changedSince(found *agentchange.Interference) *ChangedSince {
	shown := &ChangedSince{Exists: found.Exists, Version: found.Version, Effect: found.Effect}
	if found.Exists {
		shown.ModifiedAt = found.ModifiedAt.UnixMilli()
	}
	return shown
}

// DeleteAgentChanges forgets every change with its versions. The files on the servers stay
// as they are.
//
//	err := service.DeleteAgentChanges(ctx)
func (a *AgentChangesService) DeleteAgentChanges(ctx context.Context) error {
	if err := a.history.DeleteAll(ctx); err != nil {
		return codeError(err, agentChangeFailureCode)
	}
	slog.Info("agent_changes_deleted")
	return nil
}

func agentChangeFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrUnknownSession) {
		return codeAgentChangeNotConnected
	}
	return codeAgentChangeUnknown
}
