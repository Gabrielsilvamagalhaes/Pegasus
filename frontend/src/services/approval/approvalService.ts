import type { InjectionKey } from 'vue'
import type { ApprovalId, ApprovalRequest, ApprovalTimeout } from '../../types/approval/approval'
import type { ScreenToApprove } from '../../types/inputapproval/screenToApprove'
import type { FileComparison } from '../../types/linediff/lineDiff'
import type { FolderToCopy } from '../../types/transfer/folder'
import type { Unsubscribe } from '../terminal/terminalService'

/** What the agent waits for. Calls reject with an error `readCallFailure` understands. */
export interface ApprovalService {
  /** The requests already waiting, oldest first. */
  listRequests(): Promise<ApprovalRequest[]>
  /** What a request that waits does to a file, for one that `hasChanges`. */
  readChanges(id: ApprovalId): Promise<FileComparison>
  /** What a request that waits does to a folder, for one of the kind `folder`. */
  readFolder(id: ApprovalId): Promise<FolderToCopy>
  /** What it does to one file that it overwrites, by its place in that list. */
  readFolderFile(id: ApprovalId, place: number): Promise<FileComparison>
  /** The screen beside a request that `hasScreen`, as it is now. Nothing tells of a change. */
  readScreen(id: ApprovalId): Promise<ScreenToApprove>
  onAsked(listener: (request: ApprovalRequest) => void): Unsubscribe
  /** Told when a request was answered, expired or was dropped by the agent. */
  onSettled(listener: (id: ApprovalId) => void): Unsubscribe
  /** Each answer decides this request and no other. */
  approveOnce(id: ApprovalId): Promise<void>
  /**
   * The same for a request that `hasScreen`, with the version of the screen the user read.
   * It fails when the program is at another place by now, and the request still waits.
   */
  approveScreen(id: ApprovalId, version: number): Promise<void>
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
  /** Whether the desktop tells of a request while the window does not have the focus. */
  readNotices(): Promise<boolean>
  saveNotices(isEnabled: boolean): Promise<void>
}

/**
 * Injects the approval service.
 *
 * @example const service = injectRequired(approvalServiceKey)
 */
export const approvalServiceKey: InjectionKey<ApprovalService> = Symbol('ApprovalService')
