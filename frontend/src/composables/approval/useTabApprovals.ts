import { type ComputedRef, computed } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { SessionTab } from '../../types/tabs/tab'
import { useWaitingApprovals } from './useWaitingApprovals'

/**
 * The requests of the agent that wait in the session of one tab, oldest first.
 * Nothing can run in a session that ended, so there are none in it.
 *
 * @example const waiting = useTabApprovals(service, () => props.tab)
 */
export function useTabApprovals(
  service: ApprovalService,
  tab: () => SessionTab,
): ComputedRef<ApprovalRequest[]> {
  const requests = useWaitingApprovals(service)
  return computed(() => {
    const { sessionId, endReason } = tab()
    return endReason ? [] : requests.value.filter((request) => request.sessionId === sessionId)
  })
}
