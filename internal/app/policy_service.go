package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// codePolicyStorage is translated under errors in locales/en/policy.json. An
// invalid policy and a host that is gone bring their codes from package policy
// and package host.
const codePolicyStorage ErrorCode = "policy.storage"

// hostPolicies is the part of host.Repository this service uses.
type hostPolicies interface {
	AgentPolicy(ctx context.Context, id host.ID) (host.AgentPolicy, error)
	SetAgentPolicy(ctx context.Context, id host.ID, chosen policy.Policy) error
}

// PolicyService is the frontend's access to what an agent may do on each host
// without asking.
//
//	service := NewPolicyService(repository)
type PolicyService struct {
	hosts hostPolicies
}

// NewPolicyService returns the service over hosts.
//
//	application.NewService(NewPolicyService(deps.hosts))
func NewPolicyService(hosts hostPolicies) *PolicyService {
	return &PolicyService{hosts: hosts}
}

// HostPolicy returns the policy of a host.
//
//	shown, err := service.HostPolicy(ctx, id)
func (p *PolicyService) HostPolicy(ctx context.Context, id host.ID) (host.AgentPolicy, error) {
	shown, err := p.hosts.AgentPolicy(ctx, id)
	if err != nil {
		return host.AgentPolicy{}, codeError(err, policyFailureCode)
	}
	return shown, nil
}

// SetHostPolicy saves the policy of a host, from the next command on, and
// returns it as stored.
//
//	saved, err := service.SetHostPolicy(ctx, id, policy.Policy{Level: policy.ApproveAll})
func (p *PolicyService) SetHostPolicy(ctx context.Context, id host.ID, chosen policy.Policy) (host.AgentPolicy, error) {
	if err := p.hosts.SetAgentPolicy(ctx, id, chosen); err != nil {
		return host.AgentPolicy{}, codeError(err, policyFailureCode)
	}
	slog.Info("host_policy_changed", "host_id", id, "level", chosen.Level, "entries", len(chosen.Allowlist))
	return p.HostPolicy(ctx, id)
}

// DefaultAllowlist returns the list that ships with the application.
//
//	entries := service.DefaultAllowlist()
func (p *PolicyService) DefaultAllowlist() []policy.Entry {
	return policy.DefaultAllowlist()
}

// policyFailureCode covers what carries no code of its own: the database.
func policyFailureCode(error) ErrorCode { return codePolicyStorage }
