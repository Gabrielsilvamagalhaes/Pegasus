import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowReactive, shallowRef } from 'vue'
import { isWithin, movedPath } from '../../services/files/filePath'
import { noFile } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'
import type { TabId } from '../../types/tabs/tab'

/** The files in the editors of all tabs. Nothing here reaches the server. */
export interface OpenFilesStore {
  files: ShallowRef<OpenFile[]>
  /** The file in front, by tab. */
  shown: Ref<Record<TabId, string>>
  filesOf(tabId: TabId): OpenFile[]
  shownIn(tabId: TabId): OpenFile | null
  unsavedIn(tabId: TabId): OpenFile[]
  /** Puts the file in front, and in the editor if it is not there yet. */
  add(tabId: TabId, path: string): OpenFile
  show(file: OpenFile): void
  /** Forgets the file and what is not saved of it. */
  close(file: OpenFile): void
  /** Forgets the files of every other tab. */
  keepTabs(tabIds: readonly TabId[]): void
  /** Follows an entry of the server that got another path. */
  move(tabId: TabId, from: string, to: string): void
  /** Closes what was deleted, but for the files with a text that is not saved. */
  closeDeleted(tabId: TabId, path: string): void
}

type Files = ShallowRef<OpenFile[]>
type Shown = Ref<Record<TabId, string>>

function fileAdder(files: Files, shown: Shown): OpenFilesStore['add'] {
  let added = 0
  return (tabId, path) => {
    const known = files.value.find((file) => file.tabId === tabId && file.path === path)
    const file = known ?? blankFile(`file-${++added}`, tabId, path)
    if (!known) files.value = [...files.value, file]
    shown.value[tabId] = file.id
    return file
  }
}

/** Reactive in its own fields alone: the buffer is the business of the editor. */
function blankFile(id: string, tabId: TabId, path: string): OpenFile {
  const unread = { buffer: null, version: noFile, isChanged: false, isBusy: false, trouble: null }
  const ofUser = { lockedBy: '', isRoots: false, creation: null, question: null, done: null }
  return shallowReactive({ id, tabId, path, ...unread, ...ofUser })
}

/** The file next to the closed one takes its place. */
function fileCloser(files: Files, shown: Shown): OpenFilesStore['close'] {
  return (closed) => {
    const ofTab = files.value.filter((file) => file.tabId === closed.tabId)
    const index = ofTab.indexOf(closed)
    files.value = files.value.filter((file) => file !== closed)
    if (shown.value[closed.tabId] !== closed.id) return
    const next = ofTab[index + 1] ?? ofTab[index - 1]
    if (next) shown.value[closed.tabId] = next.id
    else delete shown.value[closed.tabId]
  }
}

/**
 * The open files. They are kept by tab, so that a text that is not saved is still there
 * after a lost connection.
 *
 * @example const open = useOpenFilesStore(); open.show(open.add(tab.tabId, '/etc/hosts'))
 */
export const useOpenFilesStore = defineStore('openFiles', (): OpenFilesStore => {
  const files = shallowRef<OpenFile[]>([])
  const shown = ref<Record<TabId, string>>({})
  const filesOf = (tabId: TabId) => files.value.filter((file) => file.tabId === tabId)
  const close = fileCloser(files, shown)
  return {
    files,
    shown,
    filesOf,
    shownIn: (tabId) => filesOf(tabId).find((file) => file.id === shown.value[tabId]) ?? null,
    unsavedIn: (tabId) => filesOf(tabId).filter((file) => file.isChanged),
    add: fileAdder(files, shown),
    show: (file) => {
      shown.value[file.tabId] = file.id
    },
    close,
    keepTabs: (tabIds) => {
      for (const file of files.value) if (!tabIds.includes(file.tabId)) close(file)
    },
    move: (tabId, from, to) => {
      for (const file of filesOf(tabId)) file.path = movedPath(file.path, from, to)
    },
    closeDeleted: (tabId, path) => {
      for (const file of filesOf(tabId))
        if (isWithin(file.path, path) && !file.isChanged) close(file)
    },
  }
})
