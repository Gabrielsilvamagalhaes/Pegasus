package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeHostTrials records the last candidate and answers Err.
type FakeHostTrials struct {
	Tried session.HostCandidate
	Err   error
}

func (f *FakeHostTrials) Try(_ context.Context, candidate session.HostCandidate) error {
	f.Tried = candidate
	return f.Err
}

func TestHostTrialServiceReceivesTheTypedPassword(t *testing.T) {
	var candidate session.HostCandidate
	if err := json.Unmarshal([]byte(`{"address":"web","port":22,"user":"me","password":"typed"}`), &candidate); err != nil {
		t.Fatal(err)
	}
	trials := &FakeHostTrials{}
	if err := NewHostTrialService(trials).TryHost(t.Context(), candidate); err != nil {
		t.Fatalf("TryHost() error = %v", err)
	}
	if string(trials.Tried.Password) != "typed" || trials.Tried.Address != "web" {
		t.Errorf("tried %+v, want what the form has", trials.Tried)
	}
}

func TestHostTrialServiceCodesItsFailures(t *testing.T) {
	cases := map[ErrorCode]error{
		"hosttrial.password_missing":   session.ErrNoTrialPassword,
		"hosttrial.passphrase_missing": session.ErrNoTrialPassphrase,
		"terminal.auth_rejected":       ssh.ErrAuthRejected,
		"terminal.unknown":             errors.New("boom"),
	}
	for code, cause := range cases {
		service := NewHostTrialService(&FakeHostTrials{Err: fmt.Errorf("try: %w", cause)})
		var coded *CodedError
		if err := service.TryHost(t.Context(), session.HostCandidate{}); !errors.As(err, &coded) || coded.Code != code {
			t.Errorf("TryHost() error = %v, want %s", err, code)
		}
	}
}
