import type { InjectionKey } from 'vue'
import type { ApprovalId, ApprovalRequest } from '../../types/approval/approval'
import type { Unsubscribe } from '../terminal/terminalService'

/** What the agent waits for. Calls reject with an error `readCallFailure` understands. */
export interface ApprovalService {
  /** The requests already waiting, oldest first. */
  listRequests(): Promise<ApprovalRequest[]>
  onAsked(listener: (request: ApprovalRequest) => void): Unsubscribe
  /** Told when a request was answered, expired or was dropped by the agent. */
  onSettled(listener: (id: ApprovalId) => void): Unsubscribe
  /** Decides this request and no other. */
  answer(id: ApprovalId, isApproved: boolean): Promise<void>
}

/**
 * Injects the approval service.
 *
 * @example const service = injectRequired(approvalServiceKey)
 */
export const approvalServiceKey: InjectionKey<ApprovalService> = Symbol('ApprovalService')
