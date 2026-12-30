import { onMounted, watch } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import type { WindowOpening } from '../../services/opening/windowOpening'
import { useWaitingApprovals } from '../approval/useWaitingApprovals'

/**
 * Opens the window once it is there. An agent that waits for an answer does not wait for
 * the animation too.
 *
 * @example useWindowOpening(inject(windowOpeningKey, null), inject(approvalServiceKey, null))
 */
export function useWindowOpening(
  opening: WindowOpening | null,
  approvals: ApprovalService | null,
): void {
  if (!opening) return
  onMounted(() => void opening.play())
  if (!approvals) return
  const waiting = useWaitingApprovals(approvals)
  const stop = watch(waiting, (requests) => {
    if (!requests.length) return
    opening.end()
    stop()
  })
}
