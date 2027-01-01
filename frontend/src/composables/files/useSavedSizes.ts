import { watch } from 'vue'
import { folderOf } from '../../services/files/filePath'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { type FileVersion, noFile } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'
import type { SessionTab } from '../../types/tabs/tab'
import type { FolderTreeReader } from './useFolderTree'

/**
 * Reads the folder of a file again once another version of it is known, which a save
 * makes: the tree shows sizes, and a copy that was saved elsewhere is new in it.
 *
 * @example useSavedSizes(reader, () => props.tab)
 */
export function useSavedSizes(
  reader: Pick<FolderTreeReader, 'refreshFolder'>,
  tab: () => SessionTab,
): void {
  const files = useOpenFilesStore()
  const versions = () =>
    new Map(files.filesOf(tab().tabId).map(({ path, version }) => [path, version]))

  function refreshChanged(now: Map<string, FileVersion>, before: Map<string, FileVersion>): void {
    const saved = [...now].filter(
      // The first version is of opening the file, which changes nothing.
      ([path, version]) => version !== (before.get(path) ?? noFile) && before.get(path) !== noFile,
    )
    for (const folder of new Set(saved.map(([path]) => folderOf(path)))) {
      void reader.refreshFolder(folder)
    }
  }
  watch(versions, refreshChanged)

  /** A file that sudo created, with the folders that came with it. */
  async function showCreated(now: OpenFile[], before: OpenFile[]): Promise<void> {
    for (const file of now.filter((created) => !before.includes(created))) {
      await reader.refreshFolder(file.done?.creation?.folder ?? '')
      await reader.refreshFolder(folderOf(file.path))
    }
  }
  watch(() => files.filesOf(tab().tabId).filter((file) => file.done?.creation), showCreated)
}
