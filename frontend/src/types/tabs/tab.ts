import type { LastTabState } from '../lasttabs/lastTab'
import type { LiveSession, TerminalEndReason, TerminalSessionId } from '../terminal/terminal'

/** Identifies a tab, which outlives the session it shows. */
export type TabId = string

/** A terminal that goes on with a new session after its connection was lost. */
export interface ResumedTerminal {
  /** The first session that was drawn in it. */
  drawnFor: TerminalSessionId
  /** When the connection was lost and when it came back, in milliseconds since the epoch. */
  lostAt: number
  backAt: number
}

/** `not_opened` is for a tab of the last time, which has no session yet. */
export type TabEndReason = TerminalEndReason | 'not_opened'

/** How many characters a name that the user gives a tab can have. */
export const longestTabName = 60

/** A tab and its session. `endReason` stays null while the session is live. */
export interface SessionTab extends LiveSession {
  tabId: TabId
  endReason: TabEndReason | null
  /** What a tab of the last time had, until it is connected. Its `sessionId` names nothing. */
  waiting?: LastTabState
  /** Left out for a terminal with nothing from before. */
  resumed?: ResumedTerminal
  /** The name that the user gave this tab. Its host keeps its own. */
  customName?: string
}
