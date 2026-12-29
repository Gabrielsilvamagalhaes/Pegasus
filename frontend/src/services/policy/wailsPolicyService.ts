import type { HostPolicy, PolicyLevel } from '../../types/policy/hostPolicy'
import type { PolicyService } from './policyService'

/** A policy as Wails types it: a Go slice can be null. */
interface PolicyMessage {
  // A plain string here: the generated functions take a TS enum, which a string
  // literal type would not match.
  level: string
  allowlist: string[] | null
}

/** The functions Wails generates for PolicyService in internal/app. */
export interface PolicyBindings {
  HostPolicy(id: string): PromiseLike<PolicyMessage>
  SetHostPolicy(id: string, chosen: PolicyMessage): PromiseLike<PolicyMessage>
  DefaultAllowlist(): PromiseLike<string[] | null>
}

const levels: readonly PolicyLevel[] = ['approve_all', 'allowlist', 'automatic']

function levelOf(received: string): PolicyLevel {
  const level = levels.find((known) => known === received)
  if (!level) throw new Error(`invalid policy level: ${received}; expected ${levels.join(', ')}`)
  return level
}

function savedPolicyOf(message: PolicyMessage): HostPolicy {
  const { level, allowlist } = message
  return { level: levelOf(level), allowlist: allowlist ?? [] }
}

/**
 * Creates the PolicyService that talks to the Go backend.
 *
 * @example createWailsPolicyService(policyBindings)
 */
export function createWailsPolicyService(bindings: PolicyBindings): PolicyService {
  return {
    read: async (id) => savedPolicyOf(await bindings.HostPolicy(id)),
    save: async (id, policy) => savedPolicyOf(await bindings.SetHostPolicy(id, policy)),
    defaultAllowlist: async () => (await bindings.DefaultAllowlist()) ?? [],
  }
}
