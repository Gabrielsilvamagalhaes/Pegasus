import type {
  Forward,
  ForwardDetails,
  ForwardId,
  ForwardStatus,
} from '../../../types/forward/forward'
import type { HostId } from '../../../types/hosts/host'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ForwardService } from '../forwardService'

/**
 * Keeps forwards in memory and announces what `start` and `stop` do. Set
 * `error` to make every call reject with it.
 */
export class FakeForwardService implements ForwardService {
  error: Error | null = null
  running: ForwardStatus[] = []
  private readonly listeners = new Set<(status: ForwardStatus) => void>()
  private created = 0

  constructor(public forwards: Forward[] = []) {}

  async list(hostId: HostId): Promise<Forward[]> {
    this.failIfTold()
    return this.forwards.filter((forward) => forward.hostId === hostId)
  }

  async create(hostId: HostId, details: ForwardDetails): Promise<Forward> {
    this.failIfTold()
    this.created += 1
    const forward = { ...details, hostId, id: `created-${this.created}` }
    this.forwards.push(forward)
    return forward
  }

  async update(id: ForwardId, details: ForwardDetails): Promise<Forward> {
    this.failIfTold()
    const forward = { ...details, id, hostId: this.forwards.find((f) => f.id === id)?.hostId ?? '' }
    this.forwards = this.forwards.map((saved) => (saved.id === id ? forward : saved))
    return forward
  }

  async delete(id: ForwardId): Promise<void> {
    this.failIfTold()
    this.forwards = this.forwards.filter((saved) => saved.id !== id)
  }

  async start(id: ForwardId): Promise<void> {
    this.failIfTold()
    this.announce({ forwardId: id, state: 'active', code: '', params: {} })
  }

  async stop(id: ForwardId): Promise<void> {
    this.failIfTold()
    this.announce({ forwardId: id, state: 'stopped', code: '', params: {} })
  }

  async statuses(): Promise<ForwardStatus[]> {
    this.failIfTold()
    return [...this.running]
  }

  onChanged(listener: (status: ForwardStatus) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** What the backend would emit. */
  announce(status: ForwardStatus): void {
    for (const listener of this.listeners) listener(status)
  }

  private failIfTold(): void {
    if (this.error) throw this.error
  }
}
