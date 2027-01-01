import type { CallFailure } from '../../services/callFailure'
import type { ConnectionId } from '../database/connection'
import type { TerminalSessionId } from '../terminal/terminal'

/** Identifies one request of the agent. The backend creates it. */
export type ApprovalId = string

/** What a request is about. How each kind is shown is in `approvalKinds.ts`. */
export type ApprovalKind = string

/**
 * A stretch of what the agent wants to run. An escaped one stands for characters
 * that would not be seen as they are, and must look different from the rest.
 */
export interface ApprovalPart {
  text: string
  escaped: boolean
}

/**
 * Why the user is asked where they may not expect it, or empty: approval.Reason in
 * Go. Each has a message under `approval.reasons`.
 */
export type ApprovalReason =
  | ''
  | 'hidden_command'
  | 'sudo_ticket_left'
  | 'sudo_not_alone'
  | 'sudo_not_alone_ticket_left'
  | 'input_sudo_unlocked'
  | 'input_line_edited'
  | 'input_hidden_command'

/** The connection that a query is for. */
export interface ApprovalDatabase {
  connectionId: ConnectionId
  name: string
  /** The server it goes through, or its address. */
  place: string
  /** Empty when the connection is for no single one. */
  database: string
  user: string
}

/** Something the agent waits to do in a session until the user decides. */
export interface ApprovalRequest {
  id: ApprovalId
  kind: ApprovalKind
  /** For a query, the tab where the user talks to the agent, or empty. */
  sessionId: TerminalSessionId
  /** Where a query runs, or null for any other request. */
  database: ApprovalDatabase | null
  /** The agent that waits for a query, and empty for any other request. */
  client: string
  parts: ApprovalPart[]
  reason: ApprovalReason
  /** Why "always allow" is not offered, or null when it is. */
  noAlways: CallFailure | null
  /** Whether the user has the terminal, and an approval gives it back to the agent. */
  returnsTerminal: boolean
  /** Whether it is approved and only waits for the terminal to be free. */
  isApproved: boolean
  /** Whether the command can do something else each time, or change what later ones mean. */
  mayVary: boolean
  /** Whether `readChanges` tells what the request does to a file. */
  hasChanges: boolean
  /** Whether `readScreen` has the whole screen of the program that an input is for. */
  hasScreen: boolean
}

/** How many characters of a denial reach the agent: MaxDenialMessage in Go. */
export const maxDenialMessage = 500

/** The minutes of a request that waits until it is answered: NoTimeout in Go. */
export const noTimeout = 0

/** How long a request waits for the user, in minutes or `noTimeout`, and what can be chosen. */
export interface ApprovalTimeout {
  minutes: number
  min: number
  max: number
}
