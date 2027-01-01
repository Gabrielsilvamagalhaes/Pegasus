/** Identifies a live session. The backend creates it. */
export type TerminalSessionId = string

/** Terminal size in character cells. */
export interface TerminalSize {
  columns: number
  rows: number
}

/** Where to connect and as whom. */
export interface TerminalTarget {
  address: string
  port: number
  user: string
}

/**
 * What the connection form submits. It carries the password, so it is passed
 * along and never stored in a ref, a store or a log.
 */
export interface PasswordLogin extends TerminalTarget {
  password: string
  size: TerminalSize
  /** The saved host being connected to, left out for none. */
  hostId?: string
  /** The name shown for the session. */
  label?: string
  /** Where the shell starts, for a tab of the last time. Left out for the home folder. */
  directory?: string
}

/** Who asked for a session. */
export type SessionOpener = 'user' | 'agent'

/** What a tab runs in place of the login shell, and the title it has because of that. */
export interface TabProgram {
  kind: 'docker-shell' | 'docker-logs' | 'service-logs'
  name: string
}

/** A session the backend has registered. `hostId` and `label` may be empty. */
export interface LiveSession extends TerminalTarget {
  sessionId: TerminalSessionId
  hostId: string
  label: string
  opener: SessionOpener
  /** Left out for a login shell. */
  program?: TabProgram
  /** The lost session whose tab waits for this one. */
  replaces?: TerminalSessionId
}

/** Why a session ended. Each value has a message under `terminal.ended`. */
export type TerminalEndReason = 'closed' | 'exited' | 'connection_lost'
