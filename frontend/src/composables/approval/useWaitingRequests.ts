import { type ComputedRef, computed } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { SessionTab } from '../../types/tabs/tab'
import { useWaitingApprovals } from './useWaitingApprovals'

/** A request of the agent and the tab in which it is answered. */
export interface WaitingRequest {
  request: ApprovalRequest
  tab: SessionTab
}

/**
 * The requests that wait in the open tabs, in the order of the tab bar. A window without
 * the service has none.
 *
 * @example const waiting = useWaitingRequests(inject(approvalServiceKey, null))
 */
export function useWaitingRequests(service: ApprovalService | null): ComputedRef<WaitingRequest[]> {
  const tabs = useTabStore()
  const requests = service && useWaitingApprovals(service)
  return computed(() =>
    tabs.tabs
      .filter(({ endReason }) => !endReason)
      .flatMap((tab) =>
        (requests?.value ?? [])
          .filter(({ sessionId }) => sessionId === tab.sessionId)
          .map((request) => ({ request, tab })),
      ),
  )
}
