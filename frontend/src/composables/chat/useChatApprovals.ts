import { type ComputedRef, computed, type Ref } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatSnapshot } from '../../types/chat/chat'
import { useWaitingApprovals } from '../approval/useWaitingApprovals'

/**
 * The requests that hold up the answer: those in a terminal where the chat has a call
 * without an answer. Another agent can wait elsewhere, which is no matter of the chat.
 *
 * @example const requests = useChatApprovals(approvals, chat)
 */
export function useChatApprovals(
  service: ApprovalService,
  chat: Readonly<Ref<ChatSnapshot | null>>,
): ComputedRef<ApprovalRequest[]> {
  const waiting = useWaitingApprovals(service)
  const sessions = computed(() => {
    const running = chat.value?.items.filter(
      ({ kind, state }) => state === 'running' && kind !== 'agent',
    )
    return new Set(running?.map(({ sessionId }) => sessionId))
  })
  return computed(() => waiting.value.filter(({ sessionId }) => sessions.value.has(sessionId)))
}
