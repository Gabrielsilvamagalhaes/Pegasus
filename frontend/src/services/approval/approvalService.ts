import type { InjectionKey } from 'vue'
import type { ApprovalId, ApprovalRequest, ApprovalTimeout } from '../../types/approval/approval'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/** What the agent waits for. Calls reject with an error `readCallFailure` understands. */
export interface ApprovalService {
  /** The requests already waiting, oldest first. */
  listRequests(): Promise<ApprovalRequest[]>
  onAsked(listener: (request: ApprovalRequest) => void): Unsubscribe
  /** Told when a request was answered, expired or was dropped by the agent. */
  onSettled(listener: (id: ApprovalId) => void): Unsubscribe
  /** Each answer decides this request and no other. */
  approveOnce(id: ApprovalId): Promise<void>
  /** Approves a request for a tab, for the one the user sees selected. */
  approveTab(id: ApprovalId, tab: TerminalSessionId): Promise<void>
  /**
   * Also approves every later request that is exactly the same on this host. When
   * that cannot be saved nothing runs, and the request still waits.
   */
  alwaysAllow(id: ApprovalId): Promise<void>
  /** The agent reads the message, which may be empty. */
  deny(id: ApprovalId, message: string): Promise<void>
  readTimeout(): Promise<ApprovalTimeout>
  /** Counts from the next request on. */
  saveTimeout(minutes: number): Promise<void>
}

/**
 * Injects the approval service.
 *
 * @example const service = injectRequired(approvalServiceKey)
 */
export const approvalServiceKey: InjectionKey<ApprovalService> = Symbol('ApprovalService')
