import { inject, type ShallowRef, shallowRef, watch } from 'vue'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { FileComparison } from '../../types/linediff/lineDiff'

/** What a request does to a file. Both are null until that is known. */
export interface RequestedChanges {
  comparison: Readonly<ShallowRef<FileComparison | null>>
  failure: Readonly<ShallowRef<CallFailure | null>>
}

/**
 * Reads what a request of the agent does to a file, once for each request.
 *
 * @example const { comparison } = useRequestedChanges(() => props.request)
 */
export function useRequestedChanges(request: () => ApprovalRequest): RequestedChanges {
  const service = inject(approvalServiceKey, null)
  const comparison = shallowRef<FileComparison | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function read({ id, hasChanges }: ApprovalRequest): Promise<void> {
    comparison.value = null
    failure.value = null
    if (!service || !hasChanges) return
    try {
      const found = await service.readChanges(id)
      if (request().id === id) comparison.value = found
    } catch (error) {
      if (request().id === id) failure.value = readCallFailure(error)
    }
  }
  watch(
    () => request().id,
    () => void read(request()),
    { immediate: true },
  )
  return { comparison, failure }
}
