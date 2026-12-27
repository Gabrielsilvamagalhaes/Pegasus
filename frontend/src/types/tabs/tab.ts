import type { LiveSession, TerminalEndReason } from '../terminal/terminal'

/** Identifies a tab, which outlives the session it shows. */
export type TabId = string

/** A tab and its session. `endReason` stays null while the session is live. */
export interface SessionTab extends LiveSession {
  tabId: TabId
  endReason: TerminalEndReason | null
}
