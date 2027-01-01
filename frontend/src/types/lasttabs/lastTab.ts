import type { HostId } from '../hosts/host'
import type { SplitNode } from '../tabs/split'
import type { TabId } from '../tabs/tab'
import type { TerminalSessionId, TerminalTarget } from '../terminal/terminal'

/** What a tab had when Pegasus last ran, for the session that takes its place. */
export interface LastTabState {
  /** The whole path, or an empty text when it was not known. */
  directory: string
  /** Whether the user kept the tab from the agent. */
  isPrivate: boolean
}

/** A tab as it is kept between runs. It holds no password and nothing of the screen. */
export interface LastTab extends TerminalTarget, LastTabState {
  /** The name it has in `LastTabs`. Tabs get other ones in each run. */
  tabId: TabId
  /** Tells a tab whose session still runs, as after the window was loaded again. */
  sessionId: TerminalSessionId
  /** Empty for a server that was typed. */
  hostId: HostId
  label: string
  /** The name that the user gave the tab, if any. */
  customName?: string
}

/** The tabs that were open, in the order of the list. */
export interface LastTabs {
  tabs: LastTab[]
  splits: SplitNode[]
  /** Null when the form for a new connection was on screen. */
  activeTabId: TabId | null
}
