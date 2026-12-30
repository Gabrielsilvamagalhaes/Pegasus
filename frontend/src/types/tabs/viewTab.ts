import type { ConnectionId } from '../database/connection'
import type { TerminalTarget } from '../terminal/terminal'

/** Identifies a view: its kind, and for monitoring and databases what it is of. */
export type ViewId = string

/** A server as its tabs name it. */
export interface ServerPlace extends TerminalTarget {
  /** The name of the saved host, or the target. */
  name: string
}

/** What a tab without a session shows. */
export type WindowView =
  | { kind: 'approvals' }
  | { kind: 'agentchanges' }
  | { kind: 'audit' }
  | { kind: 'monitoring'; server: ServerPlace }
  | { kind: 'database'; connectionId: ConnectionId }

/** A view that is open as a tab. */
export type ViewTab = WindowView & { viewId: ViewId }
