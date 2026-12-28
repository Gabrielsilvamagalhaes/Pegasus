package session

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// SudoPromptState is why the user has to act when a command of an agent asks for
// the sudo password, or has to know that sudo may ask for none. The interface explains each one under sudo.prompt.
//
//	if prompt.State == session.SudoPasswordRejected { offerToCorrectTheSavedOne() }
type SudoPromptState string

// The states of the prompt. In those from SudoPasswordMissing to
// SudoNotAlone it is known to be sudo that reads the terminal.
const (
	// SudoNotAsking is also for a password that Pegasus types by itself.
	SudoNotAsking SudoPromptState = ""
	// SudoPasswordMissing means that none is saved for the login of the session.
	SudoPasswordMissing SudoPromptState = "missing"
	// SudoPasswordRejected means that sudo refused the saved one, now or before.
	SudoPasswordRejected SudoPromptState = "rejected"
	// SudoPasswordUnreadable means that the keyring did not hand it over.
	SudoPasswordUnreadable SudoPromptState = "unreadable"
	// SudoPasswordSpent means that the saved one was typed for this command
	// already, which happens once for each approval.
	SudoPasswordSpent SudoPromptState = "spent"
	// SudoPasswordWithheld means that the call the user approved is over, because
	// it returned while the command still ran, the agent was stopped, or the host
	// is not enabled for it anymore.
	SudoPasswordWithheld SudoPromptState = "withheld"
	// SudoNotAlone means that the line has more in it than one plain sudo, see
	// policy.IsSoleSudo. Something else of the line could read the saved one.
	SudoNotAlone SudoPromptState = "not_alone"
	// SudoUnconfirmed means that the text of the prompt is there and nothing
	// shows that sudo itself reads the terminal with the echo off.
	SudoUnconfirmed SudoPromptState = "unconfirmed"
	// SudoNotApproved means that the user approved no sudo for this command.
	SudoNotApproved SudoPromptState = "not_approved"
	// SudoTicketLeft is about no prompt. A command with sudo ended, and Pegasus
	// could not make sudo forget the password: it may ask for none for some
	// minutes, whatever runs it. It lasts until that works.
	SudoTicketLeft SudoPromptState = "ticket_left"
	// SudoPasswordMisdirected is about no prompt either. sudo ended before it read the
	// password that Pegasus typed, and the shell took it for a line, which may be in
	// its history. The user has the terminal, and it lasts until they hand it back.
	SudoPasswordMisdirected SudoPromptState = "misdirected"
)

// ErrSudoPasswordRefused is how SudoPasswords withholds a password that sudo
// refused before, so that nothing locks the account by trying it again.
var ErrSudoPasswordRefused = errors.New("sudo refused the saved password before")

// SudoPrompt tells that the user has to type the sudo password in the terminal
// of an agent, or does not anymore, see SudoPromptState. It holds no secret and nothing of the command.
// It is the payload of the event "sudo:prompt-changed".
//
//	agentSessions.OnSudoPrompt(func(changed session.SudoPrompt) { emit("sudo:prompt-changed", changed) })
type SudoPrompt struct {
	SessionID ID              `json:"sessionId"`
	State     SudoPromptState `json:"state"`
	// Notify is set when the user should hear of it wherever they look.
	Notify bool `json:"-"`
}

// SudoPasswords gives out the saved sudo passwords of the hosts.
//
//	agentSessions.WithSudoPasswords(passwords)
type SudoPasswords interface {
	// SudoPassword returns the password saved for a host, if that still has the
	// login of the session. It fails with vault.ErrNotFound, host.ErrLoginChanged
	// or ErrSudoPasswordRefused, or as the keyring does.
	SudoPassword(ctx context.Context, id host.ID, login ssh.Target) (vault.Secret, error)
	// NoteRefused is told when sudo refused the password of a host.
	NoteRefused(id host.ID)
}

// sudoFollowers is what AgentSessions needs for the sudo passwords. The mutex of
// that guards listeners, and passwords is set before the first command.
type sudoFollowers struct {
	passwords SudoPasswords
	listeners []*newsLane[SudoPrompt]
}

// WithSudoPasswords types the saved password for the commands that the user
// approved with sudo. Without it they type it themselves. Call it before the
// first RunCommand.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry).WithSudoPasswords(passwords)
func (a *AgentSessions) WithSudoPasswords(passwords SudoPasswords) *AgentSessions {
	a.sudo.passwords = passwords
	return a
}

// OnSudoPrompt calls listener from now on whenever the user has to type a sudo
// password for an agent, and when that is over. No terminal waits for it.
//
//	agentSessions.OnSudoPrompt(func(changed session.SudoPrompt) { showBanner(changed) })
func (a *AgentSessions) OnSudoPrompt(listener func(SudoPrompt)) {
	lane := &newsLane[SudoPrompt]{sessionOf: func(changed SudoPrompt) ID { return changed.SessionID }, tell: listener}
	a.registry.sessions.addLane(lane)
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.sudo.listeners = append(a.sudo.listeners, lane)
}

// SudoPrompts returns the sessions with something to tell about sudo, oldest
// first.
//
//	for _, prompt := range agentSessions.SudoPrompts() { showBanner(prompt) }
func (a *AgentSessions) SudoPrompts() []SudoPrompt {
	prompts := []SudoPrompt{}
	for _, entry := range a.registry.List() {
		live, err := a.registry.sessions.find(entry.SessionID)
		if err != nil || live.terminal == nil {
			continue
		}
		if state := live.terminal.sudoState(); state != SudoNotAsking {
			prompts = append(prompts, SudoPrompt{SessionID: entry.SessionID, State: state})
		}
	}
	return prompts
}

type approvedSudoKey struct{}

// WithApprovedSudo marks ctx as the one of a call whose command the user approved
// knowing that it runs sudo. Only for that exact command, and only until ctx ends,
// does Pegasus type the saved password.
//
//	output, err := next(session.WithApprovedSudo(ctx, input.Command), call)
func WithApprovedSudo(ctx context.Context, command string) context.Context {
	return context.WithValue(ctx, approvedSudoKey{}, command)
}

func isApprovedSudo(ctx context.Context, command string) bool {
	approved, isMarked := ctx.Value(approvedSudoKey{}).(string)
	return isMarked && approved == command
}

// sudoSource is where the password of one session comes from, and who hears of
// its prompts.
type sudoSource struct {
	password func(ctx context.Context) (vault.Secret, error)
	refused  func()
	announce func(SudoPrompt)
}

// serveSudo tells a terminal its source.
func (a *AgentSessions) serveSudo(terminal *commandTerminal, id ID) {
	entry, isRunning := a.registry.runningEntry(id)
	if !isRunning || a.sudo.passwords == nil {
		return
	}
	source := sudoSource{
		password: func(ctx context.Context) (vault.Secret, error) { return a.sudoPasswordOf(ctx, entry) },
		refused: func() {
			slog.Warn("sudo_password_refused", "session_id", id, "host_id", entry.HostID)
			a.sudo.passwords.NoteRefused(entry.HostID)
		},
		announce: a.announceSudo,
	}
	terminal.mutex.Lock()
	defer terminal.mutex.Unlock()
	terminal.sudo.source = source
}

// sudoPasswordOf asks for the login of the session: the host may have been edited
// since. It may have been switched off for the agent too.
func (a *AgentSessions) sudoPasswordOf(ctx context.Context, entry Entry) (vault.Secret, error) {
	if err := a.requireEnabled(ctx, entry.HostID); err != nil {
		return "", err
	}
	login := ssh.Target{Endpoint: ssh.Endpoint{Address: entry.Address, Port: entry.Port}, User: entry.User}
	return a.sudo.passwords.SudoPassword(ctx, entry.HostID, login)
}

func (a *AgentSessions) announceSudo(changed SudoPrompt) {
	a.mutex.Lock()
	lanes := slices.Clone(a.sudo.listeners)
	a.mutex.Unlock()
	for _, lane := range lanes {
		lane.post(changed)
	}
}
