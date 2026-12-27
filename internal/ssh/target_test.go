package ssh_test

import (
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestTargetValidate(t *testing.T) {
	cases := map[string]struct {
		address, user string
		port          int
		valid         bool
	}{
		"complete":      {"203.0.113.7", "root", 22, true},
		"blank address": {"  ", "root", 22, false},
		"port zero":     {"host", "root", 0, false},
		"port too high": {"host", "root", 65536, false},
		"blank user":    {"host", "", 22, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			target := ssh.Target{Endpoint: ssh.Endpoint{Address: tc.address, Port: tc.port}, User: tc.user}
			err := target.Validate()
			if tc.valid && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}
			if !tc.valid && !errors.Is(err, ssh.ErrInvalidTarget) {
				t.Errorf("Validate() error = %v, want ErrInvalidTarget", err)
			}
		})
	}
}

func TestEndpointStringBracketsIPv6(t *testing.T) {
	if got := (ssh.Endpoint{Address: "::1", Port: 22}).String(); got != "[::1]:22" {
		t.Errorf("String() = %q, want %q", got, "[::1]:22")
	}
}
