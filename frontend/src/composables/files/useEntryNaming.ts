import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { childPath, folderOf, nameOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useSidebarStore } from '../../stores/window/useSidebarStore'
import type { NewEntry } from '../../types/files/folderTree'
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
  /** What the question is about when it is a new entry, which is named in the tree. */
  newEntry: ComputedRef<NewEntry | null>
  /** What was typed for a new entry. */
  draft: Ref<string>
  failure: Ref<CallFailure | null>
  isBusy: Ref<boolean>
  /** For a new entry, also unfolds its folder. */
  ask(question: NamingQuestion): void
  cancel(): void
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
  /** Shows the entry and what else is new in `folder`, which it is in or under. */
  const showEntry = async (path: string, folder: string) => {
    await reveal(folderOf(path))
    await reader.refreshFolder(folder)
    reader.tree.value.current = path
  }
  /** Resolves to null for a file that only sudo can create, which its first save does. */
  const createFile = async (folder: string, name: string): Promise<string | null> => {
    const { sessionId, tabId } = tab()
    try {
      return await service.createFile(sessionId, folder, name)
    } catch (error) {
      const { code, params } = readCallFailure(error)
      if (code !== 'files.no_permission') throw error
      await texts.startNew(tabId, childPath(folder, name), { folder, owner: params.owner ?? '' })
      return null
    }
  }
  return async ({ kind, folder, path }: NamingQuestion, name: string): Promise<void> => {
    const { sessionId, tabId } = tab()
    if (kind === 'rename') {
      const renamed = await service.renameEntry(sessionId, path, name)
      forget(path)
      files.move(tabId, path, renamed)
      return showEntry(renamed, folderOf(renamed))
    }
    if (kind === 'folder') {
      return showEntry(await service.createFolder(sessionId, folder, name), folder)
    }
    const created = await createFile(folder, name)
    sidebar.uncover()
    if (!created) return
    await showEntry(created, folder)
    await texts.open(tabId, created)
  }
}

/**
 * Creates entries, which are named in the tree, and renames them in a dialog.
 *
 * @example const naming = useEntryNaming(reach); naming.ask({ kind: 'file', folder: '/srv', path: '' })
 */
export function useEntryNaming(reach: EntryNamingReach): EntryNaming {
  const question = shallowRef<NamingQuestion | null>(null)
  const draft = ref('')
  const failure = ref<CallFailure | null>(null)
  const isBusy = ref(false)
  const applyName = entryNamer(reach)
  return {
    question,
    newEntry: computed(() => {
      if (!question.value || question.value.kind === 'rename') return null
      return { kind: question.value.kind, folder: question.value.folder }
    }),
    draft,
    failure,
    isBusy,
    ask: (asked) => {
      failure.value = null
      draft.value = ''
      question.value = asked
      if (asked.kind !== 'rename') void reach.reader.reveal(asked.folder)
    },
    cancel: () => {
      question.value = null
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
