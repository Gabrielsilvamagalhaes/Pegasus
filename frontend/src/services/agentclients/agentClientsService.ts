import type { InjectionKey } from 'vue'
import type { AgentClient } from '../../types/agentclients/agentClient'
import type { Unsubscribe } from '../terminal/terminalService'

/** Which agents are connected to Pegasus. */
export interface AgentClientsService {
  /** The connected agents, the longest connected first. */
  listClients(): Promise<AgentClient[]>
  /** Tells that `listClients` may answer something else from now on. */
  onChanged(listener: () => void): Unsubscribe
}

/**
 * Injects the agent clients service.
 *
 * @example const service = inject(agentClientsServiceKey, null)
 */
export const agentClientsServiceKey: InjectionKey<AgentClientsService> =
  Symbol('AgentClientsService')
