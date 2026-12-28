import type { AgentClient } from '../../types/agentclients/agentClient'

/** Enough to find the agent in the audit log, which has the whole ID. */
const shownIdLength = 8

/** What the user tells one connected agent from another by. */
export interface ShownAgentClient {
  id: string
  since: string
  sessions: number
}

/**
 * Writes a connected agent the same way wherever it is shown, so that the user finds
 * the one of a question in the list of the connected ones.
 *
 * @example shownAgentClient(client).id // "K7Q2ABCD"
 */
export function shownAgentClient({ id, connectedAt, sessions }: AgentClient): ShownAgentClient {
  return { id: id.slice(0, shownIdLength), since: new Date(connectedAt).toLocaleString(), sessions }
}
