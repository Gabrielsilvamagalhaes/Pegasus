import type { HostId } from '../../../types/hosts/host'
import type { AgentAccessService } from '../agentAccessService'

/** Keeps the switches in memory. Set `error` to make every call reject with it. */
export class FakeAgentAccessService implements AgentAccessService {
  error: Error | null = null
  readonly allowed: Set<HostId>
  readonly writes: { id: HostId; allowed: boolean }[] = []

  constructor(allowed: HostId[] = []) {
    this.allowed = new Set(allowed)
  }

  async isAllowed(id: HostId): Promise<boolean> {
    if (this.error) throw this.error
    return this.allowed.has(id)
  }

  async setAllowed(id: HostId, allowed: boolean): Promise<void> {
    if (this.error) throw this.error
    this.writes.push({ id, allowed })
    if (allowed) this.allowed.add(id)
    else this.allowed.delete(id)
  }
}
