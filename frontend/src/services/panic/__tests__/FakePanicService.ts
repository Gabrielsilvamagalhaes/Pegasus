import type { PanicStatus } from '../../../types/panic/panic'
import type { PanicService } from '../panicService'

/** A backend in memory. `failures` rejects the call of that name. */
export class FakePanicService implements PanicService {
  current: PanicStatus = { blocked: false, saved: true }
  failures: Partial<Record<keyof PanicService, Error>> = {}
  calls: (keyof PanicService)[] = []
  agentTabs = 2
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

  private record(call: keyof PanicService): void {
    this.calls.push(call)
    const failure = this.failures[call]
    if (failure) throw failure
  }
}
