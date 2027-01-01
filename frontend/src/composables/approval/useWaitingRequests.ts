import { type ComputedRef, computed } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { SessionTab } from '../../types/tabs/tab'
import { useWaitingApprovals } from './useWaitingApprovals'

/** A request of the agent and the tab in which it is answered. */
export interface WaitingRequest {
  request: ApprovalRequest
  /** Null for a query without a chat in an open tab, which is answered under Approvals. */
  tab: SessionTab | null
}

/**
 * The requests that wait in the open tabs, in the order of the tab bar, and then the
 * queries that no tab shows. A window without the service has none.
 *
 * @example const waiting = useWaitingRequests(inject(approvalServiceKey, null))
 */
export function useWaitingRequests(service: ApprovalService | null): ComputedRef<WaitingRequest[]> {
  const tabs = useTabStore()
  const requests = service && useWaitingApprovals(service)
  return computed(() => {
    const waiting = requests?.value ?? []
    const shown: WaitingRequest[] = tabs.tabs
      .filter(({ endReason }) => !endReason)
      .flatMap((tab) =>
        waiting
          .filter(({ sessionId }) => sessionId === tab.sessionId)
          .map((request) => ({ request, tab })),
      )
    const isShown = (request: ApprovalRequest) => shown.some((known) => known.request === request)
    const tabless = waiting.filter((request) => request.database && !isShown(request))
    return [...shown, ...tabless.map((request) => ({ request, tab: null }))]
  })
}
