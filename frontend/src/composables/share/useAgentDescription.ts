import { useI18n } from 'vue-i18n'
import type { ShareAgent } from '../../types/share/share'

/** Enough to find the agent in the audit log. */
const shownIdLength = 8

/**
 * Returns how an agent is told from another wherever the user decides about one: an
 * agent has no name that proves anything.
 *
 * @example const describe = useAgentDescription()
 * describe(agent) // "Agent K7Q2ABCD, connected at 10:31:02, 2 sessions"
 */
export function useAgentDescription(): (agent: ShareAgent) => string {
  const { t } = useI18n()
  return ({ id, connectedAt, sessions }) => {
    const time = new Date(connectedAt).toLocaleTimeString()
    return t(
      'share.agents.agent',
      { id: id.slice(0, shownIdLength), time, count: sessions },
      sessions,
    )
  }
}
