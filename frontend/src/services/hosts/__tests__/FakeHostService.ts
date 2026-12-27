import type { Host, HostDetails, HostId } from '../../../types/hosts/host'
import type { HostService } from '../hostService'

/** Keeps hosts in memory. Set `error` to make every call reject with it. */
export class FakeHostService implements HostService {
  error: Error | null = null
  private created = 0

  constructor(public hosts: Host[] = []) {}

  async list(): Promise<Host[]> {
    this.failIfTold()
    return [...this.hosts]
  }

  async create(details: HostDetails): Promise<Host> {
    this.failIfTold()
    this.created += 1
    const host = { ...details, id: `created-${this.created}` }
    this.hosts.push(host)
    return host
  }

  async update(id: HostId, details: HostDetails): Promise<Host> {
    this.failIfTold()
    const host = { ...details, id }
    this.hosts = this.hosts.map((saved) => (saved.id === id ? host : saved))
    return host
  }

  async delete(id: HostId): Promise<void> {
    this.failIfTold()
    this.hosts = this.hosts.filter((saved) => saved.id !== id)
  }

  private failIfTold(): void {
    if (this.error) throw this.error
  }
}
