import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { folderOf, nameOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useSidebarStore } from '../../stores/window/useSidebarStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { FileTexts } from './useFileTexts'
import type { FolderTreeReader } from './useFolderTree'

/** What a name is asked for. */
export interface NamingQuestion {
  kind: 'file' | 'folder' | 'rename'
  /** The folder the entry is in or comes to. */
  folder: string
  /** The entry that gets another name, empty for a new one. */
  path: string
}

/** The question for a name, and what its answer does. */
export interface EntryNaming {
  question: ShallowRef<NamingQuestion | null>
  failure: Ref<CallFailure | null>
  isBusy: Ref<boolean>
  ask(question: NamingQuestion): void
  answer(name: string): Promise<void>
}

/** What the answers work with. */
export interface EntryNamingReach {
  service: FilesService
  texts: FileTexts
  reader: FolderTreeReader
  tab: () => SessionTab
}

function entryNamer({ service, texts, reader, tab }: EntryNamingReach) {
  const files = useOpenFilesStore()
  const sidebar = useSidebarStore()
  const { reveal, forget } = reader
  /** Shows the entry and what else is new in its folder. */
  const showEntry = async (path: string, folder: string) => {
    await reveal(folder)
    await reader.refreshFolder(folder)
    reader.tree.value.current = path
  }
  return async ({ kind, folder, path }: NamingQuestion, name: string): Promise<void> => {
    const { sessionId, tabId } = tab()
    if (kind === 'rename') {
      const renamed = await service.renameEntry(sessionId, path, name)
      forget(path)
      files.move(tabId, path, renamed)
      return showEntry(renamed, folderOf(renamed))
    }
    const create = kind === 'file' ? service.createFile : service.createFolder
    const created = await create.call(service, sessionId, folder, name)
    await showEntry(created, folder)
    if (kind === 'folder') return
    sidebar.uncover()
    await texts.open(tabId, created)
  }
}

/**
 * Creates and renames entries through one dialog.
 *
 * @example const naming = useEntryNaming(reach); naming.ask({ kind: 'file', folder: '/srv', path: '' })
 */
export function useEntryNaming(reach: EntryNamingReach): EntryNaming {
  const question = shallowRef<NamingQuestion | null>(null)
  const failure = ref<CallFailure | null>(null)
  const isBusy = ref(false)
  const applyName = entryNamer(reach)
  return {
    question,
    failure,
    isBusy,
    ask: (asked) => {
      failure.value = null
      question.value = asked
    },
    answer: async (name) => {
      const asked = question.value
      if (!asked || isBusy.value) return
      isBusy.value = true
      failure.value = null
      try {
        if (asked.kind !== 'rename' || name !== nameOf(asked.path)) await applyName(asked, name)
        question.value = null
      } catch (error) {
        failure.value = readCallFailure(error)
      } finally {
        isBusy.value = false
      }
    },
  }
}
