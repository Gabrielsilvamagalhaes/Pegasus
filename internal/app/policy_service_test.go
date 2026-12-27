package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// FakeHostPolicies holds the policy of one host. Err fails every call.
type FakeHostPolicies struct {
	Saved policy.Policy
	Err   error
}

func (f *FakeHostPolicies) AgentPolicy(context.Context, host.ID) (host.AgentPolicy, error) {
	return host.AgentPolicy{Policy: f.Saved, CanBeAutomatic: true}, f.Err
}

func (f *FakeHostPolicies) SetAgentPolicy(_ context.Context, _ host.ID, chosen policy.Policy) error {
	if f.Err == nil {
		f.Saved = chosen.Normalized()
	}
	return f.Err
}

func TestPolicyServiceReturnsThePolicyAsStored(t *testing.T) {
	service := NewPolicyService(&FakeHostPolicies{})
	typed := policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{" ls ", ""}}
	saved, err := service.SetHostPolicy(t.Context(), "h", typed)
	if err != nil || saved.Level != policy.Automatic || !slices.Equal(saved.Allowlist, []policy.Entry{"ls"}) || !saved.CanBeAutomatic {
		t.Errorf("SetHostPolicy() = %+v, %v; want what was stored", saved, err)
	}
	if shown, err := service.HostPolicy(t.Context(), "h"); err != nil || shown.Level != policy.Automatic {
		t.Errorf("HostPolicy() = %+v, %v; want the saved one", shown, err)
	}
	if !slices.Equal(service.DefaultAllowlist(), policy.DefaultAllowlist()) {
		t.Errorf("DefaultAllowlist() = %q", service.DefaultAllowlist())
	}
}

func TestPolicyServiceCodesItsFailures(t *testing.T) {
	refusal := policy.Policy{Level: policy.Automatic}.ValidateFor("root")
	for want, cause := range map[ErrorCode]error{codePolicyStorage: errors.New("disk full"), "policy.automatic_unavailable": refusal} {
		service := NewPolicyService(&FakeHostPolicies{Err: cause})
		_, readErr := service.HostPolicy(t.Context(), "h")
		_, writeErr := service.SetHostPolicy(t.Context(), "h", policy.Policy{})
		for _, err := range []error{readErr, writeErr} {
			var coded *CodedError
			if !errors.As(err, &coded) || coded.Code != want {
				t.Errorf("error = %v, want %s", err, want)
			}
		}
	}
}
