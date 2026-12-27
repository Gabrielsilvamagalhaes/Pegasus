import type { TerminalSessionId } from '../terminal/terminal'

/** Identifies one request of the agent. The backend creates it. */
export type ApprovalId = string

/** What a request is about. Each kind has its texts under `approval.<kind>`. */
export type ApprovalKind = string

/**
 * A stretch of what the agent wants to run. An escaped one stands for characters
 * that would not be seen as they are, and must look different from the rest.
 */
export interface ApprovalPart {
  text: string
  escaped: boolean
}

/** Something the agent waits to do in a session until the user decides. */
export interface ApprovalRequest {
  id: ApprovalId
  kind: ApprovalKind
  sessionId: TerminalSessionId
  parts: ApprovalPart[]
}
