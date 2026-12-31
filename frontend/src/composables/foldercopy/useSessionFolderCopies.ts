import { type ComputedRef, computed, onScopeDispose, shallowRef } from 'vue'
import type { FolderCopyService } from '../../services/foldercopy/folderCopyService'
import type { FolderCopy } from '../../types/foldercopy/folderCopy'

/**
 * The folders that an agent copies through one session, kept in step with the backend.
 *
 * @example const copies = useSessionFolderCopies(service, () => props.tab.sessionId)
 */
export function useSessionFolderCopies(
  service: FolderCopyService,
  sessionId: () => string | null,
): ComputedRef<FolderCopy[]> {
  const all = shallowRef<FolderCopy[]>([])
  // The answer to an earlier question must not replace that of a later one.
  let latest = 0
  async function reload(): Promise<void> {
    const question = ++latest
    try {
      const found = await service.list()
      if (question === latest) all.value = found
    } catch (error) {
      console.error(JSON.stringify({ event: 'folder_copies_unread', error: String(error) }))
    }
  }
  onScopeDispose(service.onChanged(() => void reload()))
  void reload()
  return computed(() => all.value.filter((copy) => copy.sessionId === sessionId()))
}
