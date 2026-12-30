import type { PanicStatus } from '../../../types/panic/panic'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { PanicService } from '../panicService'

/** A backend in memory. `failures` rejects the call of that name. */
export class FakePanicService implements PanicService {
  current: PanicStatus = { blocked: false, saved: true }
  failures: Partial<Record<keyof PanicService, Error>> = {}
  calls: (keyof PanicService)[] = []
  agentTabs = 2
  private changed = new Set<() => void>()
  private allowWanted = new Set<() => void>()
  /** When set, `status` answers only after it resolves, with what it saw before. */
  statusGate: Promise<void> | null = null

  async status(): Promise<PanicStatus> {
    this.record('status')
    const seen = { ...this.current }
    await this.statusGate
    return seen
  }

  async block(): Promise<void> {
    this.current = { blocked: true, saved: !this.failures.block }
    this.record('block')
  }

  async unblock(): Promise<void> {
    this.record('unblock')
    this.current = { blocked: false, saved: true }
  }

  async interruptAgentSessions(): Promise<number> {
    this.record('interruptAgentSessions')
    return this.agentTabs
  }

  onChanged(listener: () => void): Unsubscribe {
    this.changed.add(listener)
    return () => this.changed.delete(listener)
  }

  onAllowWanted(listener: () => void): Unsubscribe {
    this.allowWanted.add(listener)
    return () => this.allowWanted.delete(listener)
  }

  /** The user stops the agent from the system tray. */
  stopFromTray(): void {
    this.current = { blocked: true, saved: true }
    for (const listener of this.changed) listener()
  }

  /** The user asks from the system tray to allow the agent again. */
  wantAllowed(): void {
    for (const listener of this.allowWanted) listener()
  }

  private record(call: keyof PanicService): void {
    this.calls.push(call)
    const failure = this.failures[call]
    if (failure) throw failure
  }
}
