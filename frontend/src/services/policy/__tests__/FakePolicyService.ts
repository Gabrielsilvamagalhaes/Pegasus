import type { HostId } from '../../../types/hosts/host'
import type { AllowlistEntry, HostPolicy, SavedHostPolicy } from '../../../types/policy/hostPolicy'
import type { PolicyService } from '../policyService'

export const fakeDefaultAllowlist: readonly AllowlistEntry[] = ['ls', 'pwd']

/** Keeps the policies in memory. Set `error` to make calls reject. */
export class FakePolicyService implements PolicyService {
  error: Error | null = null
  canBeAutomatic = true
  readonly policies: Record<HostId, HostPolicy> = {}

  async read(id: HostId): Promise<SavedHostPolicy> {
    if (this.error) throw this.error
    const saved = this.policies[id] ?? { level: 'allowlist', allowlist: [...fakeDefaultAllowlist] }
    return { ...saved, canBeAutomatic: this.canBeAutomatic }
  }

  async save(id: HostId, policy: HostPolicy): Promise<SavedHostPolicy> {
    if (this.error) throw this.error
    this.policies[id] = policy
    return this.read(id)
  }

  async defaultAllowlist(): Promise<AllowlistEntry[]> {
    if (this.error) throw this.error
    return [...fakeDefaultAllowlist]
  }
}
