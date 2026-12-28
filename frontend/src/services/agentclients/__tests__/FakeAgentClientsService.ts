import type { AgentClient } from '../../../types/agentclients/agentClient'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { AgentClientsService } from '../agentClientsService'

/** A connected agent, overridable field by field. */
export function agentClient(over: Partial<AgentClient> = {}): AgentClient {
  return { id: 'K7Q2ABCDWXYZ', connectedAt: 1798362000000, sessions: 0, ...over }
}

/**
 * Lets a test play the backend: `change` replaces the agents and tells it. Set
 * `error` to make every question fail with it.
 */
export class FakeAgentClientsService implements AgentClientsService {
  error: Error | null = null
  private readonly listeners = new Set<() => void>()

  constructor(public clients: AgentClient[] = []) {}

  /** How many listeners are subscribed. */
  get listening(): number {
    return this.listeners.size
  }

  async listClients(): Promise<AgentClient[]> {
    if (this.error) throw this.error
    return this.clients
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  change(clients: AgentClient[]): void {
    this.clients = clients
    for (const listener of [...this.listeners]) listener()
  }
}
