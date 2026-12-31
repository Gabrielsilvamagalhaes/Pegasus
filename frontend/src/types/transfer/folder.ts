import type { ApprovalPart } from '../approval/approval'
import type { TransferDirection } from './transfer'

/** What the user is asked first about a folder: FolderSummary in Go. */
export interface FolderQuestion {
  direction: TransferDirection
  /** The folder that is read, with what would hide in its path escaped. */
  from: ApprovalPart[]
  to: ApprovalPart[]
  /** How many files are copied, and how many of them replace another. */
  files: number
  overwritten: number
  /** Of the files that are copied. */
  bytes: number
  /** Whether the folder itself is new at the destination. */
  creates: boolean
  /** The remote path as the agent sent it, or empty when it leads nowhere else. */
  askedRemote: ApprovalPart[]
  hostName: string
}

/** A file of the folder. Its name is a path in it, and its size is in bytes. */
export interface FileToCopy {
  name: string
  size: number
}

/** A file that replaces another. */
export interface OverwrittenFile extends FileToCopy {
  beforeSize: number
  /** Whether `added` and `removed` were counted. */
  hasLines: boolean
  added: number
  removed: number
  /** Whether what changes in it can be read. */
  isCompared: boolean
  /** Whether the earlier version is kept. */
  canUndo: boolean
}

/** Why a file is not copied: LeftOutReason in Go. Each has a text under `transfer.leftOut`. */
export type LeftOutReason = 'off_limits' | 'link' | 'special' | 'hard_links' | 'unreadable' | 'name'

/** A file or a folder that is not copied. */
export interface FileLeftOut {
  name: string
  reason: LeftOutReason
}

/** What a request does to a folder, file by file: FolderToCopy in Go. */
export interface FolderToCopy {
  overwritten: OverwrittenFile[]
  created: FileToCopy[]
  /** Those that the destination lacks. */
  newFolders: string[]
  /** The same on both sides, so not copied. */
  unchanged: FileToCopy[]
  leftOut: FileLeftOut[]
}

/** The lists of a folder, in the order they are shown in. */
export const folderListNames = ['overwritten', 'created', 'unchanged', 'leftOut'] as const

export type FolderListName = (typeof folderListNames)[number]
