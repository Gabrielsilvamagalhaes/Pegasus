import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatAgent } from '../../types/chatagents/chatAgent'

/**
 * Whether an agent of the chat waits for a request. A command is of whoever works in its
 * terminal. A query has none, so it says who asked.
 *
 * @example waiting.some((request) => isRequestOfAgent(request, agent))
 */
export function isRequestOfAgent(
  { database, client, sessionId }: ApprovalRequest,
  agent: ChatAgent,
): boolean {
  if (database) return client !== '' && agent.client === client
  return agent.sessions.includes(sessionId)
}
