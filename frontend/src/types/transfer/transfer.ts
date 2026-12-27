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
  hostName: string
}
