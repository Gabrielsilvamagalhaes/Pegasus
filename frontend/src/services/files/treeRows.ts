import type { FileEntry } from '../../types/files/files'
import type {
  EntryRow,
  FolderNote,
  FolderTree,
  NoteRow,
  TreeFolder,
  TreeRow,
} from '../../types/files/folderTree'
import { childPath } from './filePath'

function notesOf(folder: TreeFolder): FolderNote[] {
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

function addRows(rows: TreeRow[], tree: FolderTree, path: string, level: number): void {
  const folder = tree.folders.get(path)
  if (!folder) return
  const count = folder.entries.length
  folder.entries.forEach((entry, index) => {
    const row = entryRow(tree, path, entry)
    rows.push({ ...row, level, position: index + 1, count })
    if (row.isUnfolded) addRows(rows, tree, row.path, level + 1)
  })
  const notes = notesOf(folder).map(
    // No path has two slashes in a row.
    (note): NoteRow => ({ kind: 'note', key: `${path}//${note}`, level, note, folder }),
  )
  rows.push(...notes)
}

/**
 * The lines of the tree from top to bottom, without those of folded folders.
 *
 * @example const rows = computed(() => treeRows(tree))
 */
export function treeRows(tree: FolderTree): TreeRow[] {
  const rows: TreeRow[] = []
  if (tree.root) addRows(rows, tree, tree.root, 1)
  return rows
}
