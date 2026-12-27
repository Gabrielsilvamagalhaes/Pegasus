import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { ApprovalId, ApprovalRequest } from '../../types/approval/approval'

/**
 * The requests of the agent that wait in any session, oldest first, including
 * those asked before anybody listened.
 *
 * @example const waiting = useWaitingApprovals(service)
 */
export function useWaitingApprovals(
  service: ApprovalService,
): Readonly<ShallowRef<ApprovalRequest[]>> {
  const requests = shallowRef<ApprovalRequest[]>([])
  // One that ended while the list was on its way must not come back.
  const settled = new Set<ApprovalId>()
  function add(request: ApprovalRequest): void {
    const isKnown = requests.value.some(({ id }) => id === request.id)
    if (!isKnown && !settled.has(request.id)) requests.value = [...requests.value, request]
  }
  onScopeDispose(service.onAsked(add))
  onScopeDispose(
    service.onSettled((id) => {
      settled.add(id)
      requests.value = requests.value.filter((request) => request.id !== id)
    }),
  )
  service
    .listRequests()
    .then((waiting) => waiting.forEach(add))
    .catch((error) => {
      console.info(JSON.stringify({ event: 'approval_list_failed', reason: String(error) }))
    })
  return requests
}
