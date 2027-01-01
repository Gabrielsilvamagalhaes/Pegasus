import type { ApprovalPart } from '../approval/approval'

/** Every way a command can end, as internal/audit names them. */
export const auditOutcomes = [
  'pending',
  'running',
  'completed',
  'not_run',
  'unknown',
  'first_key_typed',
] as const

export type AuditOutcome = (typeof auditOutcomes)[number]

/** Who let a command through or stopped it. `undecided` when nobody did. */
export const auditDecisions = [
  'undecided',
  'allowed_by_policy',
  'approved',
  'denied',
  'approval_timed_out',
  'blocked_by_user',
] as const

export type AuditDecision = (typeof auditDecisions)[number]

/** One command an agent asked for. */
export interface AuditEntry {
  id: number
  /** Milliseconds since 1970. */
  at: number
  clientId: string
  /** The session ID, with what would hide in it escaped. */
  session: ApprovalPart[]
  /** Empty, like `hostName`, when the session named no saved host. */
  hostId: string
  hostName: string
  /** The command, with everything that would hide in it escaped. */
  parts: ApprovalPart[]
  /** Whether the command was too long to keep whole. */
  cut: boolean
  /** Whether `parts` holds the arguments of a call that fitted no tool. */
  invalidInput: boolean
  /** Whether the user opened the session and shared it with the agent. */
  shared: boolean
  /** Whether `parts` were typed into a command that ran, and are none (issue #21). */
  isInput: boolean
  /** Whether `parts` are a query of the connection `databaseName`. */
  isQuery: boolean
  databaseName: string
  decision: AuditDecision
  outcome: AuditOutcome
  /** Null unless the end of the command was seen. */
  exitCode: number | null
}

/** A stretch of the audit log, newest first. */
export interface AuditPage {
  entries: AuditEntry[]
  /** Whether there are older entries. */
  more: boolean
}

/** A host that has entries. It may be deleted by now. */
export interface AuditHost {
  id: string
  name: string
}
