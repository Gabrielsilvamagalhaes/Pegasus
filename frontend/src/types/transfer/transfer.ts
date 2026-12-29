import type { ApprovalPart } from '../approval/approval'

export type TransferDirection = 'upload' | 'download'

/** What the user is asked about a transfer: TransferSummary in Go. */
export interface TransferQuestion {
  direction: TransferDirection
  /** The path the file is read from, with what would hide in it escaped. */
  from: ApprovalPart[]
  to: ApprovalPart[]
  /** In bytes. */
  size: number
  overwrites: boolean
  /** The remote path as the agent sent it, or empty when it leads nowhere else. */
  askedRemote: ApprovalPart[]
  hostName: string
}

/** A text that the agent wants to put in a file of the host. */
export interface EditQuestion {
  path: ApprovalPart[]
  /** Of the file after the edit, in bytes. */
  size: number
  /** Whether there is no file yet. */
  creates: boolean
  /** The path as the agent sent it, when it leads to `path`. Empty when they are the same. */
  askedPath: ApprovalPart[]
  hostName: string
}
