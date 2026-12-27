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
}

/** Why a session ended. Each value has a message under `terminal.ended`. */
export type TerminalEndReason = 'closed' | 'exited' | 'connection_lost'
