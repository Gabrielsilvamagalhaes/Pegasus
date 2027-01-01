import type { CallFailure } from '../../services/callFailure'
import type { TabId } from '../tabs/tab'
import type { TerminalSessionId } from '../terminal/terminal'

/**
 * What a tab with a lost connection is up to. `trying` goes on by itself, `connecting` was
 * asked for, `password` waits for the user, and the others are over until they say so.
 */
export type LostTabPhase = 'trying' | 'connecting' | 'password' | 'refused' | 'silent' | 'stopped'

/** A tab whose connection was lost. It holds no secret. */
export interface LostTab {
  tabId: TabId
  /** The session that was lost. */
  sessionId: TerminalSessionId
  /** When that was, in milliseconds since the epoch. */
  lostAt: number
  phase: LostTabPhase
  /** Why the server refused the login, or null. */
  failure: CallFailure | null
  /** What the user is asked for in `password`, under `credentials.kind`. */
  secretKind: string
  /** Whether what the user typed is on its way. */
  isSending: boolean
}

/** What a tab with a lost connection shows: `trying` has three faces. */
export type ShownLoss = 'offline' | 'waiting' | Exclude<LostTabPhase, 'trying'>
