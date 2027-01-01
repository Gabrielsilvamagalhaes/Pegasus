import type { FileEntry } from '../../types/files/files'
import type {
  EntryRow,
  FolderNote,
  FolderTree,
  NewEntry,
  NoteRow,
  TreeFolder,
  TreeRow,
} from '../../types/files/folderTree'
import { childPath } from './filePath'

function notesOf(folder: TreeFolder): FolderNote[] {
  if (folder.failure?.code === 'files.no_permission') return ['closed', 'unlock']
  if (folder.failure) return ['failed']
  if (folder.isReading && !folder.entries.length) return ['reading']
  const notes: FolderNote[] = []
  if (folder.isCut) notes.push('cut')
  if (folder.unlisted) notes.push('unlisted')
  return folder.entries.length || notes.length ? notes : ['empty']
}

function entryRow(
  tree: FolderTree,
  folder: string,
  entry: FileEntry,
): Omit<EntryRow, 'position' | 'count' | 'level'> {
  const path = childPath(folder, entry.name)
  const isUnfolded = entry.kind === 'folder' && tree.unfolded.has(path)
  return { kind: 'entry', key: path, path, entry, isUnfolded }
}

/** What the lines are made from. */
interface RowSource {
  tree: FolderTree
  newEntry: NewEntry | null
}

function addRows(rows: TreeRow[], source: RowSource, path: string, level: number): void {
  const { tree, newEntry } = source
  const folder = tree.folders.get(path)
  if (!folder) return
  if (newEntry?.folder === path)
    rows.push({ kind: 'new', key: `${path}//new`, level, entry: newEntry })
  const count = folder.entries.length
  folder.entries.forEach((entry, index) => {
    const row = entryRow(tree, path, entry)
    rows.push({ ...row, level, position: index + 1, count })
    if (row.isUnfolded) addRows(rows, source, row.path, level + 1)
  })
  const notes = notesOf(folder).map(
    // No path has two slashes in a row.
    (note): NoteRow => ({ kind: 'note', key: `${path}//${note}`, level, path, note, folder }),
  )
  rows.push(...notes)
}

/**
 * The lines of the tree from top to bottom, without those of folded folders. The line for
 * the name of a new entry is the first one of its folder.
 *
 * @example const rows = computed(() => treeRows(tree, { kind: 'file', folder: '/srv' }))
 */
export function treeRows(tree: FolderTree, newEntry: NewEntry | null = null): TreeRow[] {
  const rows: TreeRow[] = []
  if (tree.root) addRows(rows, { tree, newEntry }, tree.root, 1)
  return rows
}
