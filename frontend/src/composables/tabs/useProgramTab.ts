import type { TerminalService } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useTerminalSizeStore } from '../../stores/terminal/useTerminalSizeStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { TabProgram, TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'
import { coveringChat } from '../chat/useSessionReveal'
import { useAwaitedTab } from './useAwaitedTab'

/** The panel that a program is opened from. */
export interface ProgramTabSource {
  /** Any live session on the server. */
  tab(): SessionTab
  closePanel(): void
}

/** Starts a program beside a session, with the size of the terminal it will be in. */
export type ProgramStart = (
  beside: TerminalSessionId,
  size: TerminalSize,
) => Promise<TerminalSessionId>

/**
 * Opens a program in a new tab beside the one of `source`, and shows it if the user is still
 * waiting for it. Rejects with why it did not open.
 *
 * @example const openTab = useProgramTab(terminal, { tab: () => props.tab, closePanel })
 */
export function useProgramTab(
  terminal: TerminalService,
  source: ProgramTabSource,
  target: Window = window,
): (program: TabProgram, start: ProgramStart) => Promise<void> {
  const tabs = useTabStore()
  const sizes = useTerminalSizeStore()
  const awaitTab = useAwaitedTab(target)
  return async (program, start) => {
    const isStillAwaited = awaitTab()
    const { sessionId: beside, hostId, label, address, port, user } = source.tab()
    const sessionId = await start(beside, sizes.latest)
    const tabId = tabs.adopt(terminal, {
      ...{ sessionId, hostId, label, address, port, user, opener: 'user' },
      program,
    })
    if (!isStillAwaited()) return
    tabs.activate(tabId)
    // The panel would cover what was asked for.
    if (target.matchMedia(coveringChat).matches) source.closePanel()
  }
}
