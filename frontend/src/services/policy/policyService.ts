import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'
import type { AllowlistEntry, HostPolicy, SavedHostPolicy } from '../../types/policy/hostPolicy'

/**
 * What an agent may do on each host without asking, kept on the backend. Every
 * call rejects with an error that `readCallFailure` understands.
 */
export interface PolicyService {
  read(id: HostId): Promise<SavedHostPolicy>
  /** Counts from the next command on. Resolves to the policy as stored. */
  save(id: HostId, policy: HostPolicy): Promise<SavedHostPolicy>
  /** The list that ships with the application. */
  defaultAllowlist(): Promise<AllowlistEntry[]>
}

/**
 * Injects the policy service.
 *
 * @example const service = inject(policyServiceKey, null)
 */
export const policyServiceKey: InjectionKey<PolicyService> = Symbol('PolicyService')
