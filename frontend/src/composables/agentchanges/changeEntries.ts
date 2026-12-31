import type {
  AgentChange,
  AgentChangeReach,
  TurnDirection,
} from '../../types/agentchanges/agentChange'

/** One entry of the list: a file, or every file that came with one copy of a folder. */
export interface ChangeEntry {
  key: string
  /** The newest change of it, for what all of them share. */
  head: AgentChange
  /** Null for a file on its own. */
  folder: ChangedFolder | null
}

/** A folder that an agent copied: files that replaced another first, then by their paths. */
export interface ChangedFolder {
  batch: string
  path: string
  files: AgentChange[]
}

/** How many files undoing or redoing a folder would turn, and which it cannot. */
export interface FolderTurns {
  /** Files that undo puts back, and new ones that it removes. */
  replaced: number
  created: number
  /** Those that were undone, of each. */
  undoneReplaced: number
  undoneCreated: number
  /** Without the version that it takes. */
  stuck: AgentChange[]
  /** What can be done, undo first. Both when a part of the folder is undone. */
  directions: TurnDirection[]
  reach: AgentChangeReach
}

function entryOf(head: AgentChange): ChangeEntry {
  if (!head.batch) return { key: `file-${head.id}`, head, folder: null }
  const folder = { batch: head.batch, path: head.batchFolder, files: [head] }
  return { key: `folder-${head.batch}`, head, folder }
}

/**
 * Puts the files of each copied folder in one entry, which stands where its newest file was.
 *
 * @example const entries = changeEntriesOf(await service.list())
 */
export function changeEntriesOf(changes: AgentChange[]): ChangeEntry[] {
  const entries = new Map<string, ChangeEntry>()
  for (const change of changes) {
    const entry = entryOf(change)
    const known = entries.get(entry.key)
    if (known?.folder) known.folder.files.push(change)
    else entries.set(entry.key, entry)
  }
  for (const { folder } of entries.values()) {
    folder?.files.sort(
      (one, other) =>
        Number(one.created) - Number(other.created) || one.path.localeCompare(other.path),
    )
  }
  return [...entries.values()]
}

/**
 * The path of a file in its folder, as the backend knows it.
 *
 * @example nameInFolder(folder.path, '/srv/public/assets/app.css') // 'assets/app.css'
 */
export function nameInFolder(folder: string, path: string): string {
  const start = folder.endsWith('/') ? folder : `${folder}/`
  return path.startsWith(start) ? path.slice(start.length) : path
}

/**
 * Counts what undoing and redoing a folder can do.
 *
 * @example if (folderTurnsOf(files).directions.includes('undo')) offerUndo()
 */
export function folderTurnsOf(files: AgentChange[]): FolderTurns {
  const undoable = files.filter(({ undone, canTurn }) => !undone && canTurn)
  const undone = files.filter((file) => file.undone)
  const created = undoable.filter((file) => file.created).length
  const undoneCreated = undone.filter((file) => file.created).length
  const directions: TurnDirection[] = undoable.length > 0 ? ['undo'] : []
  if (undone.some(({ canTurn }) => canTurn)) directions.push('redo')
  return {
    replaced: undoable.length - created,
    created,
    undoneReplaced: undone.length - undoneCreated,
    undoneCreated,
    stuck: files.filter((file) => !file.undone && !file.canTurn),
    directions,
    reach: files[0]?.reach ?? 'gone',
  }
}
