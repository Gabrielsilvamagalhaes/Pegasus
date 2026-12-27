package ssh_test

import (
	"errors"
	"strings"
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
		"host name":     {"db-1.example_lan.com", "root", 22, true},
		"unicode name":  {"café.example", "root", 22, true},
		"bare IPv6":     {"::1", "root", 22, true},
		"zoned IPv6":    {"fe80::1%eth0", "root", 22, true},
		"with port":     {"host:2222", "root", 22, false},
		"with user":     {"root@host", "root", 22, false},
		"with space":    {"a b", "root", 22, false},
		"bracketed":     {"[::1]", "root", 22, false},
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

func TestTargetValidateShowsTheReceivedAddress(t *testing.T) {
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: "root@host", Port: 22}, User: "root"}
	err := target.Validate()
	if err == nil || !strings.Contains(err.Error(), `"root@host": expected a host name or IP`) {
		t.Errorf("Validate() error = %v, want the received value and the expected format", err)
	}
}
