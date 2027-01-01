import { type ComputedRef, computed, markRaw, toRaw } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { inReadingOrder } from '../../services/files/entryOrder'
import { folderOf, isWithin, partsOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { useFolderTreeStore } from '../../stores/files/useFolderTreeStore'
import type { FolderListing } from '../../types/files/files'
import type { FolderTree, TreeFolder } from '../../types/files/folderTree'
import type { SessionTab } from '../../types/tabs/tab'
import { wantsPassword } from './sudoCalls'

/** The files of the server of one tab, and what reads them. None of it rejects. */
export interface FolderTreeReader {
  tree: ComputedRef<FolderTree>
  /** Puts a folder at the top, the home folder for an empty path. Returns why it could not. */
  openRoot(path: string): Promise<CallFailure | null>
  /** Shows what is in a folder and reads it. */
  unfold(path: string): Promise<void>
  /** Shows what is in a folder that is closed to the user. Rejects when sudo does not. */
  unfoldAsRoot(path: string, password: string): Promise<void>
  fold(path: string): void
  toggle(path: string): Promise<void>
  /** Reads a folder again if it is on screen. */
  refreshFolder(path: string): Promise<void>
  /** Reads every folder on screen again. */
  refresh(): Promise<void>
  /** Unfolds the folders on the way to a path and goes to it. */
  reveal(path: string): Promise<CallFailure | null>
  /** Drops what was read of a path that is no longer there. */
  forget(path: string): void
}

const unread: TreeFolder = {
  entries: [],
  isCut: false,
  unlisted: 0,
  isReading: true,
  failure: null,
  isRoots: false,
}

function readFolder({ entries, isCut, unlisted }: FolderListing, isRoots = false): TreeFolder {
  // Raw: a proxy for each of thousands of entries would be slow, and none changes.
  const ordered = markRaw(inReadingOrder(entries))
  return { entries: ordered, isCut, unlisted, isReading: false, failure: null, isRoots }
}

type ReadFolder = (path: string) => Promise<void>

/** Without a password sudo may not read a folder again, and then what it showed stays. */
function unreadAgain(known: TreeFolder, failure: CallFailure): TreeFolder {
  if (known.isRoots && wantsPassword(failure)) return { ...known, isReading: false }
  return { ...unread, isReading: false, failure }
}

/** Reads a folder into the tree. Only the last of two readings of a folder counts. */
function folderReader(service: FilesService, tree: () => FolderTree): ReadFolder {
  return async (path) => {
    const { folders, sessionId } = tree()
    const reading: TreeFolder = { ...(folders.get(path) ?? unread), isReading: true, failure: null }
    folders.set(path, reading)
    const list = reading.isRoots
      ? () => service.listFolderAsRoot(sessionId, path, '')
      : () => service.listFolder(sessionId, path)
    const settle = (folder: TreeFolder) => {
      if (toRaw(folders.get(path)) === reading) folders.set(path, folder)
    }
    try {
      settle(readFolder(await list(), reading.isRoots))
    } catch (error) {
      settle(unreadAgain(reading, readCallFailure(error)))
    }
  }
}

function rootOpener(service: FilesService, tree: () => FolderTree): FolderTreeReader['openRoot'] {
  let asked = 0
  return async (path) => {
    const current = tree()
    const call = ++asked
    try {
      const listing = await service.listFolder(current.sessionId, path)
      if (call !== asked) return null
      current.folders.set(listing.path, readFolder(listing))
      current.root = listing.path
      return null
    } catch (error) {
      return readCallFailure(error)
    }
  }
}

function pathForgetter(tree: () => FolderTree): FolderTreeReader['forget'] {
  return (path) => {
    const { folders, unfolded } = tree()
    for (const known of [...folders.keys()]) if (isWithin(known, path)) folders.delete(known)
    for (const known of [...unfolded]) if (isWithin(known, path)) unfolded.delete(known)
    if (isWithin(tree().current, path)) tree().current = ''
  }
}

function pathRevealer(reader: Pick<FolderTreeReader, 'openRoot' | 'unfold' | 'tree'>) {
  return async (path: string): Promise<CallFailure | null> => {
    const tree = reader.tree.value
    if (!tree.root || !isWithin(path, tree.root)) return reader.openRoot(path)
    const between = partsOf(path).filter(
      (part) => part.path !== tree.root && isWithin(part.path, tree.root),
    )
    tree.current = path === tree.root ? '' : path
    await Promise.all(between.map((part) => reader.unfold(part.path)))
    return null
  }
}

/** Whether every folder from the root to this one shows what is in it. */
function isOnScreen(tree: FolderTree, folder: string): boolean {
  if (folder === tree.root) return true
  return tree.unfolded.has(folder) && isOnScreen(tree, folderOf(folder))
}

function foldersOnScreen(tree: FolderTree): string[] {
  const { root, unfolded } = tree
  const under = [...unfolded].filter((path) => path !== root && isWithin(path, root))
  return [root, ...under.filter((path) => isOnScreen(tree, path))]
}

/**
 * Reads the tree of files of a tab, one folder at a time and only what is unfolded.
 *
 * @example const { tree, openRoot } = useFolderTree(service, () => props.tab); await openRoot('')
 */
export function useFolderTree(service: FilesService, tab: () => SessionTab): FolderTreeReader {
  const store = useFolderTreeStore()
  const tree = computed(() => store.treeOf(tab()))
  const read = folderReader(service, () => tree.value)
  const openRoot = rootOpener(service, () => tree.value)
  const isShown = (path: string) => path === tree.value.root || tree.value.unfolded.has(path)
  const unfold = (path: string) => {
    tree.value.unfolded.add(path)
    return read(path)
  }
  const fold = (path: string) => {
    tree.value.unfolded.delete(path)
    // What is current stays on screen.
    if (isWithin(tree.value.current, path)) tree.value.current = path
  }
  return {
    tree,
    openRoot,
    unfold,
    unfoldAsRoot: async (path, password) => {
      const { folders, sessionId, unfolded } = tree.value
      folders.set(path, readFolder(await service.listFolderAsRoot(sessionId, path, password), true))
      unfolded.add(path)
    },
    fold,
    toggle: async (path) => (tree.value.unfolded.has(path) ? fold(path) : unfold(path)),
    refreshFolder: async (path) => (isShown(path) ? read(path) : undefined),
    refresh: async () => {
      tree.value.sessionId = tab().sessionId
      await Promise.all(foldersOnScreen(tree.value).map(read))
    },
    reveal: pathRevealer({ openRoot, unfold, tree }),
    forget: pathForgetter(() => tree.value),
  }
}
