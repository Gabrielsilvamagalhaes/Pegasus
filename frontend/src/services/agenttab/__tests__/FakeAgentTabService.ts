import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { AgentTabService } from '../agentTabService'

/** Lets a test play an agent that closes its session with `closeByAgent`. */
export class FakeAgentTabService implements AgentTabService {
  private readonly listeners = new Set<(id: TerminalSessionId) => void>()

  /** How many tabs are listening. */
  get listening(): number {
    return this.listeners.size
  }

  onClosedByAgent(listener: (id: TerminalSessionId) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  closeByAgent(id: TerminalSessionId): void {
    for (const listener of [...this.listeners]) listener(id)
  }
}
