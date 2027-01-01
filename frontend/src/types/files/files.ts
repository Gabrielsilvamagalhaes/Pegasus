import type { CallFailure } from '../../services/callFailure'
import type { TerminalSessionId } from '../terminal/terminal'

/** What an entry of a folder is, or what it leads to when it is a link. */
export type FileKind = 'folder' | 'file' | 'other'

/** One name in a folder of the server. Show the name with `shownText` alone. */
export interface FileEntry {
  name: string
  kind: FileKind
  isLink: boolean
  size: number
  /** The user of the session may not read it, as far as its permissions tell. */
  isClosed: boolean
}

/** The content of a folder. */
export interface FolderListing {
  path: string
  entries: FileEntry[]
  /** The folder has more than what is listed. */
  isCut: boolean
  /** How many names were left out because no file can have them. */
  unlisted: number
}

/** Stands for the content of a file at one time. Only the backend reads it. */
export type FileVersion = string

/** The version of a file that is not there. The same text is in internal/files. */
export const noFile: FileVersion = 'none'

/** The text of a file exactly as it is on the server. */
export interface OpenedText {
  path: string
  text: string
  version: FileVersion
  /** The owner of a file that the user of the session surely cannot write, or empty. */
  lockedBy: string
}

/** How far an upload or a download is. The last three states are final. */
export const copyStates = ['running', 'done', 'failed', 'cancelled'] as const

/** One upload or download. */
export interface FileCopy {
  id: string
  sessionId: TerminalSessionId
  direction: 'upload' | 'download'
  state: (typeof copyStates)[number]
  /** The folder on the server that the files are in or come to. */
  folder: string
  /** The file that is being copied, or was copied last. */
  name: string
  done: number
  total: number
  bytes: number
  size: number
  failure: CallFailure | null
}

/** What the user chose to upload. Without a choice there are no names. */
export interface UploadOffer {
  id: string
  names: string[]
  /** Those that something in the folder already has. */
  taken: string[]
}
