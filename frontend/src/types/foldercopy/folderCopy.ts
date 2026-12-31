import type { TerminalSessionId } from '../terminal/terminal'
import type { TransferDirection } from '../transfer/transfer'

/** How a copy goes, or how it ended: FolderCopyState in Go. */
export type FolderCopyState = 'copying' | 'copied' | 'stopped' | 'cut_off' | 'changed' | 'failed'

/** A folder that an agent copies, or copied until the user closes it: FolderCopyShown in Go. */
export interface FolderCopy {
  id: string
  sessionId: TerminalSessionId
  direction: TransferDirection
  hostName: string
  /** Where it goes. */
  folder: string
  files: number
  doneFiles: number
  bytes: number
  doneBytes: number
  /** How many files were not copied because Pegasus leaves them out. */
  leftOut: number
  state: FolderCopyState
  /** The file that is copied, or that the copy ended at. */
  current: string
  /** Whether nobody knows if `current` is in place. */
  isUnsure: boolean
}
