import type { LastTabState } from '../lasttabs/lastTab'
import type { LiveSession, TerminalEndReason } from '../terminal/terminal'

/** Identifies a tab, which outlives the session it shows. */
export type TabId = string

/** `not_opened` is for a tab of the last time, which has no session yet. */
export type TabEndReason = TerminalEndReason | 'not_opened'

/** A tab and its session. `endReason` stays null while the session is live. */
export interface SessionTab extends LiveSession {
  tabId: TabId
  endReason: TabEndReason | null
  /** What a tab of the last time had, until it is connected. Its `sessionId` names nothing. */
  waiting?: LastTabState
}
