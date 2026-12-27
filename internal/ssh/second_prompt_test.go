package ssh_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestPasswordNeverAnswersASecondPrompt(t *testing.T) {
	cases := map[string]struct {
		promptOnly bool
		answers    []string
	}{
		"both prompts":               {promptOnly: true, answers: []string{typedPassword}},
		"prompt after password step": {promptOnly: false, answers: nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			server := newServer(t)
			server.PromptOnly, server.SecondPrompt = tc.promptOnly, "Verification code: "
			dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
			_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
			if err == nil || errors.Is(err, ssh.ErrAuthRejected) {
				t.Errorf("Dial() error = %v, want one that does not blame the password", err)
			}
			if got := server.Answers(); !slices.Equal(got, tc.answers) {
				t.Errorf("the server received %d prompt answers, want %d", len(got), len(tc.answers))
			}
		})
	}
}

func TestRejectedPasswordIsNotRetriedAtThePrompt(t *testing.T) {
	server := newServer(t)
	server.PromptToo = true
	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
	_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password("wrong"))
	if !errors.Is(err, ssh.ErrAuthRejected) {
		t.Errorf("Dial() error = %v, want ErrAuthRejected", err)
	}
	if got := server.Answers(); len(got) != 0 {
		t.Errorf("the server received %d prompt answers, want none", len(got))
	}
}
