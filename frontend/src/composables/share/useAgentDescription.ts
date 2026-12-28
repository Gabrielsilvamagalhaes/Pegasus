import { useI18n } from 'vue-i18n'
import type { AgentClient } from '../../types/agentclients/agentClient'
import { shownAgentClient } from '../agentclients/shownAgentClient'

/**
 * Returns how an agent is told from another wherever the user decides about one: an
 * agent has no name that proves anything.
 *
 * @example const describe = useAgentDescription()
 * describe(agent) // "Agent K7Q2ABCD, connected at 12/27/2026, 10:31:02 AM, 2 sessions"
 */
export function useAgentDescription(): (agent: AgentClient) => string {
  const { t } = useI18n()
  return (agent) => {
    const { id, since, sessions } = shownAgentClient(agent)
    return t('share.agents.agent', { id, time: since, count: sessions }, sessions)
  }
}
