import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalId } from '../../types/approval/approval'

/** The one answer the user can give to a request. */
export interface ApprovalAnswer {
  answering: Ref<boolean>
  /** Why the last answer did not reach the backend. */
  failure: ShallowRef<CallFailure | null>
  answer(isApproved: boolean): Promise<void>
}

/**
 * Answers one request. It leaves the screen when the backend says that it
 * settled, and stays with a failure otherwise.
 *
 * @example const { answering, answer } = useApprovalAnswer(service, request.id)
 */
export function useApprovalAnswer(service: ApprovalService, id: ApprovalId): ApprovalAnswer {
  const answering = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function answer(isApproved: boolean): Promise<void> {
    if (answering.value) return
    answering.value = true
    failure.value = null
    try {
      await service.answer(id, isApproved)
    } catch (error) {
      failure.value = readCallFailure(error)
      answering.value = false
    }
  }
  return { answering, failure, answer }
}
