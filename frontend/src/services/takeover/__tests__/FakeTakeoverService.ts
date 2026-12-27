import type { TerminalControl } from '../../../types/takeover/terminalControl'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { TakeoverService } from '../takeoverService'

/** A terminal the user has, overridable field by field. */
export function userControl(over: Partial<TerminalControl> = {}): TerminalControl {
  return { sessionId: 'agents', controller: 'user', agentGone: false, blocked: '', ...over }
}

/**
 * Lets a test play the backend with `change`. A terminal that is handed back
 * changes by itself. Set `error` to make every hand-back reject with it.
 */
export class FakeTakeoverService implements TakeoverService {
  error: Error | null = null
  readonly handedBack: TerminalSessionId[] = []
  private readonly listeners = new Set<(control: TerminalControl) => void>()

  constructor(public controls: TerminalControl[] = []) {}

  /** How many listeners are subscribed. */
  get listening(): number {
    return this.listeners.size
  }

  async listControls(): Promise<TerminalControl[]> {
    return this.controls
  }

  onChanged(listener: (control: TerminalControl) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async handBack(id: TerminalSessionId): Promise<void> {
    if (this.error) throw this.error
    this.handedBack.push(id)
    this.change(userControl({ sessionId: id, controller: 'agent' }))
  }

  change(control: TerminalControl): void {
    for (const listener of [...this.listeners]) listener(control)
  }
}
