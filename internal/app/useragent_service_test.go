package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeHeldKeys holds Held, or fails with Err.
type FakeHeldKeys struct {
	Held []ssh.HeldKey
	Err  error
}

func (f FakeHeldKeys) Keys(context.Context) ([]ssh.HeldKey, error) { return f.Held, f.Err }

func TestUserAgentServiceListsTheKeys(t *testing.T) {
	want := ssh.HeldKey{Fingerprint: "SHA256:a", Algorithm: "ssh-ed25519", Name: "ana@laptop"}
	service := NewUserAgentService(FakeHeldKeys{Held: []ssh.HeldKey{want}}, newSigningNotice(func(bool) {}))
	if keys, err := service.HeldKeys(t.Context()); err != nil || len(keys) != 1 || keys[0] != want {
		t.Errorf("HeldKeys() = %+v, %v; want %+v", keys, err, want)
	}
	service.held = FakeHeldKeys{Err: ssh.ErrNoUserAgent}
	var coded *CodedError
	if _, err := service.HeldKeys(t.Context()); !errors.As(err, &coded) || coded.Code != codeUserAgentMissing {
		t.Errorf("HeldKeys() error = %v, want %s", err, codeUserAgentMissing)
	}
}
