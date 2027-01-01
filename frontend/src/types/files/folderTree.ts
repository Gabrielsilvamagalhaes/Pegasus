import type { CallFailure } from '../../services/callFailure'
import type { TerminalSessionId } from '../terminal/terminal'
import type { FileEntry } from './files'

/** A folder of the tree, in reading order. */
export interface TreeFolder {
  entries: readonly FileEntry[]
  isCut: boolean
  unlisted: number
  isReading: boolean
  /** Why it was not read the last time. */
  failure: CallFailure | null
  /** It was read by sudo, because it is closed to the user. */
  isRoots: boolean
}

/** What a tab shows of the files of its server. */
export interface FolderTree {
  /** The session the folders were read in. */
  sessionId: TerminalSessionId
  /** The path of the folder at the top, empty until one was read. */
  root: string
  /** Every folder that was read, by its path. */
  folders: Map<string, TreeFolder>
  /** The folders that show what is in them. */
  unfolded: Set<string>
  /** The entry the keys act on, empty for none. */
  current: string
}

/** What a line under a folder says instead of an entry. */
export type FolderNote =
  | 'reading'
  | 'failed'
  | 'empty'
  | 'cut'
  | 'unlisted'
  /** The user may not read it. The second has the button that opens it with sudo. */
  | 'closed'
  | 'unlock'

interface TreeRowPlace {
  /** Unique in the tree. */
  key: string
  /** How deep it is, from 1. */
  level: number
}

/** The line of an entry. */
export interface EntryRow extends TreeRowPlace {
  kind: 'entry'
  path: string
  entry: FileEntry
  isUnfolded: boolean
  /** The place among the entries of its folder, from 1. */
  position: number
  count: number
}

/** A line that says something about the folder above it. */
export interface NoteRow extends TreeRowPlace {
  kind: 'note'
  /** The path of the folder it is about. */
  path: string
  note: FolderNote
  folder: TreeFolder
}

/** A new file or folder that has no name yet, and the folder it comes to. */
export interface NewEntry {
  kind: 'file' | 'folder'
  folder: string
}

/** The line that asks for the name of a new entry. */
export interface NewRow extends TreeRowPlace {
  kind: 'new'
  entry: NewEntry
}

/** One line of the tree. */
export type TreeRow = EntryRow | NoteRow | NewRow
