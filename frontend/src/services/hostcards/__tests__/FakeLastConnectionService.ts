import type { LastConnection } from '../../../types/hostcards/lastConnection'
import type { HostId } from '../../../types/hosts/host'
import type { LastConnectionService } from '../lastConnectionService'

/** Keeps the connections in memory. Set `error` to make `list` reject with it. */
export class FakeLastConnectionService implements LastConnectionService {
  error: Error | null = null
  readonly connections = new Map<HostId, number>()
  readonly listeners = new Set<() => void>()

  async list(): Promise<LastConnection[]> {
    if (this.error) throw this.error
    return [...this.connections].map(([hostId, at]) => ({ hostId, at }))
  }

  onChanged(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** The user connected to a host. */
  note(hostId: HostId, at: number): void {
    this.connections.set(hostId, at)
    for (const listener of this.listeners) listener()
  }
}
