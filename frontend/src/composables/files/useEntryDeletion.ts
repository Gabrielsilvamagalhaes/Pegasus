import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { folderOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import type { EntryRow } from '../../types/files/folderTree'
import type { SessionTab } from '../../types/tabs/tab'
import type { FolderTreeReader } from './useFolderTree'

/** The question whether to delete an entry, and what its answer does. */
export interface EntryDeletion {
  row: ShallowRef<EntryRow | null>
  /** The server said that the folder is not empty, so the user has to agree to more. */
  isNotEmpty: Ref<boolean>
  failure: Ref<CallFailure | null>
  isBusy: Ref<boolean>
  ask(row: EntryRow): void
  /** Deletes the entry. Without `withContent` only a folder that is empty. */
  confirm(withContent: boolean): Promise<void>
  /** Closes the question, and stops a deletion that is under way. */
  dismiss(): void
}

/** What a deletion works with. */
export interface EntryDeletionReach {
  service: FilesService
  reader: FolderTreeReader
  tab: () => SessionTab
}

/** The question on screen. `stopping` belongs to it alone, and `row` is null without one. */
function useDeletionQuestion() {
  const row = shallowRef<EntryRow | null>(null)
  const failure = ref<CallFailure | null>(null)
  const [isNotEmpty, isBusy] = [ref(false), ref(false)]
  let stopping = new AbortController()
  return {
    ...{ row, failure, isNotEmpty, isBusy },
    signal: () => stopping.signal,
    ask: (asked: EntryRow) => {
      stopping = new AbortController()
      isNotEmpty.value = false
      isBusy.value = false
      failure.value = null
      row.value = asked
    },
    dismiss: () => {
      stopping.abort()
      row.value = null
    },
    noteFailure: (error: unknown) => {
      const read = readCallFailure(error)
      if (read.code === 'files.not_empty') isNotEmpty.value = true
      else failure.value = read
    },
  }
}

/** Deletes on the server, and then here what stands for it. */
function entryDeleter({ service, reader, tab }: EntryDeletionReach) {
  const files = useOpenFilesStore()
  return async (path: string, withContent: boolean, signal: AbortSignal): Promise<void> => {
    const { sessionId, tabId } = tab()
    try {
      await service.deleteEntry(sessionId, path, withContent, signal)
      reader.forget(path)
      files.closeDeleted(tabId, path)
    } finally {
      // Also after a failure, which can come when a part is gone.
      await reader.refreshFolder(folderOf(path))
    }
  }
}

/**
 * Deletes entries, after a question.
 *
 * @example const deletion = useEntryDeletion({ service, reader, tab }); deletion.ask(row)
 */
export function useEntryDeletion(reach: EntryDeletionReach): EntryDeletion {
  const { signal: currentSignal, noteFailure, ...question } = useDeletionQuestion()
  const { row, isBusy, failure } = question
  const deleteEntry = entryDeleter(reach)
  return {
    ...question,
    confirm: async (withContent) => {
      if (!row.value || isBusy.value) return
      const signal = currentSignal()
      isBusy.value = true
      failure.value = null
      const error = await deleteEntry(row.value.path, withContent, signal).catch(
        (reason: unknown) => reason,
      )
      // A question that was dismissed may have made room for another.
      if (signal.aborted) return
      isBusy.value = false
      if (error) noteFailure(error)
      else row.value = null
    },
  }
}
