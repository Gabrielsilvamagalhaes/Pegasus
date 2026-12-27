import type { HostId } from '../../../types/hosts/host'
import type { ShellIntegrationService } from '../shellIntegrationService'

/** Keeps the hosts switched off in memory. Set `error` to make calls reject. */
export class FakeShellIntegrationService implements ShellIntegrationService {
  error: Error | null = null
  readonly off = new Set<HostId>()

  async isOn(id: HostId): Promise<boolean> {
    if (this.error) throw this.error
    return !this.off.has(id)
  }

  async setOn(id: HostId, isOn: boolean): Promise<void> {
    if (this.error) throw this.error
    if (isOn) this.off.delete(id)
    else this.off.add(id)
  }
}
