import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import type { AgentClientsService } from '../../services/agentclients/agentClientsService'
import type { AgentClient } from '../../types/agentclients/agentClient'

/**
 * The agents connected now, kept up to date while the scope lives. Null until the
 * backend answered.
 *
 * @example const clients = useAgentClients(service)
 */
export function useAgentClients(
  service: AgentClientsService,
): Readonly<ShallowRef<readonly AgentClient[] | null>> {
  const clients = shallowRef<readonly AgentClient[] | null>(null)
  let lastAsked = 0

  /** Answers can overtake each other: only the one to the last question counts. */
  async function ask(): Promise<void> {
    lastAsked += 1
    const asked = lastAsked
    try {
      const listed = await service.listClients()
      if (asked === lastAsked) clients.value = listed
    } catch (error) {
      console.info(JSON.stringify({ event: 'agent_clients_unread', reason: String(error) }))
    }
  }

  onScopeDispose(service.onChanged(() => void ask()))
  void ask()
  return clients
}
