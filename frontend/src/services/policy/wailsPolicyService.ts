import type { PolicyLevel, SavedHostPolicy } from '../../types/policy/hostPolicy'
import type { PolicyService } from './policyService'

/** A policy as Wails types it: a Go slice can be null. */
interface PolicyMessage {
  // A plain string here: the generated functions take a TS enum, which a string
  // literal type would not match.
  level: string
  allowlist: string[] | null
}

type SavedPolicyMessage = PolicyMessage & { canBeAutomatic: boolean }

/** The functions Wails generates for PolicyService in internal/app. */
export interface PolicyBindings {
  HostPolicy(id: string): PromiseLike<SavedPolicyMessage>
  SetHostPolicy(id: string, chosen: PolicyMessage): PromiseLike<SavedPolicyMessage>
  DefaultAllowlist(): PromiseLike<string[] | null>
}

const levels: readonly PolicyLevel[] = ['approve_all', 'allowlist', 'automatic']

function levelOf(received: string): PolicyLevel {
  const level = levels.find((known) => known === received)
  if (!level) throw new Error(`invalid policy level: ${received}; expected ${levels.join(', ')}`)
  return level
}

function savedPolicyOf(message: SavedPolicyMessage): SavedHostPolicy {
  const { level, allowlist, canBeAutomatic } = message
  return { level: levelOf(level), allowlist: allowlist ?? [], canBeAutomatic }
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
