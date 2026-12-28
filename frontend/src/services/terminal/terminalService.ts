import type { InjectionKey } from 'vue'
import type { CommandMark } from '../../types/terminal/commandMark'
import type {
  LiveSession,
  PasswordLogin,
  TerminalEndReason,
  TerminalSessionId,
  TerminalSize,
} from '../../types/terminal/terminal'

/** Stops the subscription it was returned by. */
export type Unsubscribe = () => void

/** Told of output, and of the marks in it, in order. A chunk with marks can be empty. */
export type OutputListener = (chunk: Uint8Array, marks: readonly CommandMark[]) => void

/**
 * Interactive sessions on the backend. Calls run concurrently, so a caller
 * that needs `write` or `resize` to arrive in order waits for each promise.
 */
export interface TerminalService {
  /** Rejects with an error that `readCallFailure` understands. */
  openWithPassword(login: PasswordLogin): Promise<TerminalSessionId>
  /** The live sessions, oldest first, including those the screen did not open. */
  listSessions(): Promise<LiveSession[]>
  /** Told of every session opened from now on, whoever asked for it. */
  onOpened(listener: (session: LiveSession) => void): Unsubscribe
  write(id: TerminalSessionId, typed: Uint8Array): Promise<void>
  resize(id: TerminalSessionId, size: TerminalSize): Promise<void>
  /** No output arrives until the first grant, nor beyond the bytes granted. */
  grantOutputCredit(id: TerminalSessionId, bytes: number): Promise<void>
  close(id: TerminalSessionId): Promise<void>
  onOutput(id: TerminalSessionId, listener: OutputListener): Unsubscribe
  onEnded(id: TerminalSessionId, listener: (reason: TerminalEndReason) => void): Unsubscribe
}

/**
 * Injects the terminal service.
 *
 * @example const service = injectRequired(terminalServiceKey)
 */
export const terminalServiceKey: InjectionKey<TerminalService> = Symbol('TerminalService')
