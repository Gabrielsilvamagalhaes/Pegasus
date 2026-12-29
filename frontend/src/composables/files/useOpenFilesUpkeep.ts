import { onScopeDispose, watch } from 'vue'
import type { FilesService } from '../../services/files/filesService'
import type { WindowCloseService } from '../../services/tabs/windowCloseService'
import { useFileCopiesStore } from '../../stores/files/useFileCopiesStore'
import { useFolderTreeStore } from '../../stores/files/useFolderTreeStore'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../stores/tabs/useTabStore'

/** Forgets what belongs to tabs that are gone. */
function forgetClosedTabs(): void {
  const tabs = useTabStore()
  const files = useOpenFilesStore()
  const trees = useFolderTreeStore()
  const forget = () => {
    const tabIds = tabs.tabs.map((tab) => tab.tabId)
    files.keepTabs(tabIds)
    trees.keepTabs(tabIds)
  }
  watch(() => tabs.tabs, forget)
}

/**
 * Keeps the stores of the files in step with the tabs and the backend, for as long as
 * the window is open. The backend asks before it closes a window with unsaved texts.
 *
 * @example useOpenFilesUpkeep(service, injectRequired(windowCloseServiceKey))
 */
export function useOpenFilesUpkeep(service: FilesService, closing: WindowCloseService): void {
  const files = useOpenFilesStore()
  forgetClosedTabs()
  onScopeDispose(service.onCopyChanged(useFileCopiesStore().note))
  watch(
    () => files.files.filter((file) => file.isChanged).length,
    (count) => void closing.noteUnsavedFiles(count),
  )
}
