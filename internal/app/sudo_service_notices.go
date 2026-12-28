package app

import (
	"fmt"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What a notification says. As those of the approvals it names the host, and
// nothing of the command.
const (
	sudoNoticeFormat = "sudo is waiting for you to type the password on %s."
	sudoNoticeText   = "sudo is waiting for you to type the password."

	misdirectedNoticeFormat = "The sudo password may have gone to the shell on %s. Look at the terminal."
	misdirectedNoticeText   = "The sudo password may have gone to the shell. Look at the terminal."
)

// newSudoService builds the sudo passwords over what is in deps, and has the
// sessions of agents use them. emit is (*application.EventManager).Emit, whose
// data is untyped.
func newSudoService(deps dependencies, emit func(name string, data ...any) bool) *SudoService {
	service := &SudoService{
		passwords: newSavedSudoPasswords(deps.hostSecrets, deps.hosts), prompts: deps.agentSessions,
		notices: &sudoNotices{notifier: deps.notifier, sessions: deps.registry},
	}
	deps.agentSessions.WithSudoPasswords(service.passwords)
	deps.agentSessions.OnSudoPrompt(func(changed session.SudoPrompt) {
		emit("sudo:prompt-changed", changed)
		service.notices.tell(changed)
	})
	return service
}

// sudoNotices tells the user that a terminal waits for their password. They may
// have approved the command and looked elsewhere since.
type sudoNotices struct {
	notifier approval.Notifier
	sessions sessionLister
	sending  sync.WaitGroup
}

// tell does not wait for a slow desktop, which would hold the session up.
func (s *sudoNotices) tell(changed session.SudoPrompt) {
	if !changed.Notify {
		return
	}
	text, format := sudoNoticeText, sudoNoticeFormat
	if changed.State == session.SudoPasswordMisdirected {
		text, format = misdirectedNoticeText, misdirectedNoticeFormat
	}
	if name, isSaved := savedHostName(s.sessions, changed.SessionID); isSaved {
		text = fmt.Sprintf(format, name)
	}
	s.sending.Go(func() { s.notifier.Notify(approvalNoticeTitle, text) })
}

func (s *sudoNotices) wait() { s.sending.Wait() }

// savedHostName names a saved host only: the label of any other session can hold
// an address and a login user.
func savedHostName(sessions sessionLister, id session.ID) (name string, isSaved bool) {
	for _, live := range sessions.List() {
		if live.SessionID == id && live.HostID != "" {
			return live.Label, true
		}
	}
	return "", false
}
