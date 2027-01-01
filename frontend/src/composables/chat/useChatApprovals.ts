import { type ComputedRef, computed, type Ref } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { requestText } from '../../services/approval/requestText'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatItem, ChatSnapshot } from '../../types/chat/chat'
import { useWaitingApprovals } from '../approval/useWaitingApprovals'

/**
 * Whether a call without an answer waits for a request. A command is told by its terminal.
 * A query has none, and is told by its text.
 *
 * @example const isAsked = requests.some((request) => holdsUp(request, item))
 */
export function holdsUp(request: ApprovalRequest, item: ChatItem): boolean {
  const { kind, state, text, connectionId, sessionId } = item
  if (state !== 'running' || kind === 'agent') return false
  if (!request.database) return sessionId === request.sessionId
  const isSameQuery =
    connectionId === request.database.connectionId && text === requestText(request)
  return kind === 'query' && isSameQuery
}

/**
 * The requests that hold up the answer: those for a call of the chat that has no answer.
 * Another agent can wait elsewhere, which is no matter of the chat.
 *
 * @example const requests = useChatApprovals(approvals, chat)
 */
export function useChatApprovals(
  service: ApprovalService,
  chat: Readonly<Ref<ChatSnapshot | null>>,
): ComputedRef<ApprovalRequest[]> {
  const waiting = useWaitingApprovals(service)
  return computed(() => {
    const running = chat.value?.items.filter(({ state }) => state === 'running') ?? []
    return waiting.value.filter((request) => running.some((item) => holdsUp(request, item)))
  })
}
