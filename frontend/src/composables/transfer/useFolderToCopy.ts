import { inject, type ShallowRef, shallowRef, watch } from 'vue'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ApprovalId } from '../../types/approval/approval'
import type { FolderToCopy } from '../../types/transfer/folder'

/** What a request does to a folder. Both are null until that is known. */
export interface RequestedFolder {
  folder: Readonly<ShallowRef<FolderToCopy | null>>
  failure: Readonly<ShallowRef<CallFailure | null>>
}

/**
 * Reads the files of a folder that an agent wants to copy, once for each request.
 *
 * @example const { folder } = useFolderToCopy(() => props.request.id)
 */
export function useFolderToCopy(requestId: () => ApprovalId): RequestedFolder {
  const service = inject(approvalServiceKey, null)
  const folder = shallowRef<FolderToCopy | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function read(id: ApprovalId): Promise<void> {
    folder.value = null
    failure.value = null
    if (!service) return
    try {
      const found = await service.readFolder(id)
      if (requestId() === id) folder.value = found
    } catch (error) {
      if (requestId() === id) failure.value = readCallFailure(error)
    }
  }
  watch(requestId, read, { immediate: true })
  return { folder, failure }
}
