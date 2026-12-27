package ssh_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// Regression for 31c704f, which reported every failure after the password was
// sent as a rejected password.
func TestInterruptedAuthenticationDoesNotBlameThePassword(t *testing.T) {
	interruptions := map[string]func(*sshtest.LoopbackServer){
		"server stops answering": func(s *sshtest.LoopbackServer) { s.Stall = sshtest.StallAuthentication },
		"server hangs up":        func(s *sshtest.LoopbackServer) { s.HangUp = true },
	}
	for name, interrupt := range interruptions {
		for method, promptToo := range map[string]bool{"password": false, "password and prompt": true} {
			t.Run(name+"/"+method, func(t *testing.T) {
				server := newServer(t)
				server.PromptToo = promptToo
				interrupt(server)
				dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).WithTimeouts(shortTimeout, plenty)
				_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
				if err == nil || errors.Is(err, ssh.ErrAuthRejected) {
					t.Errorf("Dial() error = %v, want one that is not ErrAuthRejected", err)
				}
			})
		}
	}
}

func TestCancelledAuthenticationDoesNotBlameThePassword(t *testing.T) {
	server := newServer(t)
	server.Stall = sshtest.StallAuthentication
	ctx, cancel := context.WithTimeout(t.Context(), shortTimeout)
	defer cancel()
	_, err := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).Dial(ctx, testTarget(), ssh.Password(typedPassword))
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ssh.ErrAuthRejected) {
		t.Errorf("Dial() error = %v, want context.DeadlineExceeded and not ErrAuthRejected", err)
	}
}
