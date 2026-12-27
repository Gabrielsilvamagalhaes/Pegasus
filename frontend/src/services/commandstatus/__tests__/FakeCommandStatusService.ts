import type { WaitingCommand } from '../../../types/commandstatus/waitingCommand'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { CommandStatusService } from '../commandStatusService'

/** Lets a test play the backend with `change`. Set `error` to make the list reject. */
export class FakeCommandStatusService implements CommandStatusService {
  error: Error | null = null
  private readonly listeners = new Set<(changed: WaitingCommand) => void>()

  constructor(public waiting: WaitingCommand[] = []) {}

  /** How many listeners are subscribed. */
  get listening(): number {
    return this.listeners.size
  }

  async listWaiting(): Promise<WaitingCommand[]> {
    if (this.error) throw this.error
    return this.waiting
  }

  onChanged(listener: (changed: WaitingCommand) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  change(changed: WaitingCommand): void {
    for (const listener of [...this.listeners]) listener(changed)
  }
}
