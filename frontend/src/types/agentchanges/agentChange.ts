import type { HostId } from '../hosts/host'
import type { FileComparison } from '../linediff/lineDiff'

/** Whether the server of a change can be reached to undo it. */
export type AgentChangeReach = 'connected' | 'saved' | 'gone'

/** Why the earlier version is not kept. Empty when it is. */
export type MissingVersion = '' | 'too_large' | 'unreadable' | 'no_keyring'

/** What an agent did to one file through Pegasus. */
export interface AgentChange {
  id: number
  /** Milliseconds since 1970. */
  at: number
  undone: boolean
  tool: 'upload' | 'edit'
  approval: 'user' | 'auto_mode'
  hostId: HostId
  hostName: string
  user: string
  path: string
  /** Whether there was no file before. */
  created: boolean
  /** Of the file that was replaced, in bytes. */
  beforeSize: number
  /** Whether `added` and `removed` were counted. */
  hasLines: boolean
  added: number
  removed: number
  missing: MissingVersion
  /** Whether it can be undone, or redone when it is undone. */
  canTurn: boolean
  reach: AgentChangeReach
}

/** The file as somebody left it after the agent. Nothing was done to it. */
export interface ChangedSince {
  /** False when the file is gone. */
  exists: boolean
  /** Milliseconds since 1970, by the clock of the server. */
  modifiedAt: number
  /** What undo or redo takes to go on all the same. */
  version: string
  /** What going on would do to the file. */
  effect: FileComparison
}

/** The two ways to turn a change. */
export type TurnDirection = 'undo' | 'redo'
