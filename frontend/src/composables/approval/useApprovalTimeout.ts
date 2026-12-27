import { type ShallowRef, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalTimeout } from '../../types/approval/approval'

/** The time requests wait for the user, as the window shows it. */
export interface ApprovalTimeoutSetting {
  /** What is saved, null until it is known. */
  timeout: ShallowRef<ApprovalTimeout | null>
  /** Why it could not be read or saved. */
  failure: ShallowRef<CallFailure | null>
  choose(minutes: number): Promise<void>
}

/**
 * Reads how long requests wait and saves every change at once.
 *
 * @example const { timeout, choose } = useApprovalTimeout(service)
 */
export function useApprovalTimeout(service: ApprovalService): ApprovalTimeoutSetting {
  const timeout = shallowRef<ApprovalTimeout | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
      timeout.value = await service.readTimeout()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  void settle(async () => {})
  return { timeout, failure, choose: (minutes) => settle(() => service.saveTimeout(minutes)) }
}
