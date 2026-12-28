import type { AgentClient } from '../../types/agentclients/agentClient'
import type { AgentClientsService } from './agentClientsService'

/** The functions Wails generates for AgentClientsService in internal/app. */
export interface AgentClientsBindings {
  ListAgentClients(): PromiseLike<AgentClient[] | null>
}

/** The events after which the list can be another one. */
export type AgentClientsEvent = 'agentclients:changed' | 'terminal:ended'

/** The part of the Wails event API this service uses. */
export interface AgentClientsEventSource {
  On(name: AgentClientsEvent, listener: () => void): () => void
}

/**
 * Creates the AgentClientsService that talks to the Go backend. A session that ends
 * by itself, or that the user closes, is only told as `terminal:ended`.
 *
 * @example createWailsAgentClientsService(agentClientsBindings, Events)
 */
export function createWailsAgentClientsService(
  bindings: AgentClientsBindings,
  events: AgentClientsEventSource,
): AgentClientsService {
  return {
    listClients: async () => (await bindings.ListAgentClients()) ?? [],
    onChanged: (listener) => {
      const names: AgentClientsEvent[] = ['agentclients:changed', 'terminal:ended']
      const subscriptions = names.map((name) => events.On(name, () => listener()))
      return () => {
        for (const unsubscribe of subscriptions) unsubscribe()
      }
    },
  }
}
