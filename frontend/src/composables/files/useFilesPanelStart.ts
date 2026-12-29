import { type ComputedRef, computed, type Ref, ref } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import { isShownWhole } from '../../services/files/shownText'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { FolderTreeReader } from './useFolderTree'

/** The first reading of the files of a session. */
export interface FilesPanelStart {
  /** Why nothing can be shown. */
  failure: Ref<CallFailure | null>
  /** The folder of the shell, empty when it is not known. */
  terminalFolder: ComputedRef<string>
  start(): Promise<void>
}

/** After these another folder may still open. */
const folderFailures: readonly string[] = [
  'files.not_found',
  'files.no_permission',
  'files.not_a_folder',
]

/**
 * Starts the tree at the folder of the shell, or else at the home folder. After a
 * reconnection it reads the folders that were on screen again.
 *
 * @example const { failure, start } = useFilesPanelStart(reader, () => props.tab); onMounted(start)
 */
export function useFilesPanelStart(
  reader: FolderTreeReader,
  tab: () => SessionTab,
): FilesPanelStart {
  const directories = useSessionDirectoryStore()
  const failure = ref<CallFailure | null>(null)
  const terminalFolder = computed(() => {
    const directory = directories.directoryOf(tab().sessionId)
    // What the terminal tells is made safe to show, and then may name another folder.
    return directory.startsWith('/') && isShownWhole(directory) ? directory : ''
  })
  return {
    failure,
    terminalFolder,
    start: async () => {
      failure.value = null
      const { root, sessionId } = reader.tree.value
      if (root && sessionId === tab().sessionId) return
      reader.tree.value.sessionId = tab().sessionId
      if (root) return reader.refresh()
      const refused = await reader.openRoot(terminalFolder.value)
      const opensHome = refused && terminalFolder.value && folderFailures.includes(refused.code)
      failure.value = opensHome ? await reader.openRoot('') : refused
    },
  }
}
