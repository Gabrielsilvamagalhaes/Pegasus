import { type ComputedRef, computed } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { LiveSession, TerminalSessionId } from '../../types/terminal/terminal'

/** The reconnection of one tab. */
export interface Reconnect {
  connecting: ComputedRef<boolean>
  failure: ComputedRef<CallFailure | null>
  /**
   * Puts the session `open` returns in the tab, without changing the tab on
   * screen. Resolves to false when this call opened none.
   */
  reconnect(
    open: () => Promise<TerminalSessionId>,
    session?: Partial<LiveSession>,
    /** Aborts when the user gives up, which is no failure. */
    signal?: AbortSignal,
  ): Promise<boolean>
}

/** A new session on the target of the tab, opened by the user. */
function sessionFor(tab: SessionTab, sessionId: TerminalSessionId): LiveSession {
  const { hostId, label, address, port, user } = tab
  return { sessionId, hostId, label, address, port, user, opener: 'user' }
}

/** The user may have closed the tab while it connected: nothing is left open. */
function useArrivedSession(service: TerminalService) {
  const tabs = useTabStore()
  return async (tabId: string, session: LiveSession): Promise<void> => {
    if (tabs.tabs.some((tab) => tab.tabId === tabId)) {
      tabs.replaceSession(service, tabId, session)
      return
    }
    // The backend announces every session, so it may have a tab of its own.
    const announced = tabs.tabs.find((tab) => tab.sessionId === session.sessionId)
    if (announced) await tabs.close(service, announced.tabId)
    else await service.close(session.sessionId)
  }
}

/** Cancelling the question for a credential is what the user wanted. */
function useFailedReconnect() {
  const store = useReconnectStore()
  return (tabId: string, error: unknown): void => {
    const failure = readCallFailure(error)
    if (failure.code === 'credentials.cancelled') store.finish(tabId)
    else store.fail(tabId, failure)
  }
}

/**
 * Opens a new session in the tab of an ended one, only when told to. Nothing of
 * the old session is sent to the new one.
 *
 * @example const { reconnect } = useReconnect(service, () => props.tab)
 */
export function useReconnect(service: TerminalService, tab: () => SessionTab): Reconnect {
  const store = useReconnectStore()
  const place = useArrivedSession(service)
  const noteFailure = useFailedReconnect()
  const attempt = computed(() => store.attempts.get(tab().tabId))
  return {
    connecting: computed(() => attempt.value?.connecting ?? false),
    failure: computed(() => attempt.value?.failure ?? null),
    reconnect: async (open, changes, signal) => {
      const ended = tab()
      if (!store.start(ended.tabId)) return false
      try {
        await place(ended.tabId, { ...sessionFor(ended, await open()), ...changes })
        store.finish(ended.tabId)
        return true
      } catch (error) {
        if (signal?.aborted) store.finish(ended.tabId)
        else noteFailure(ended.tabId, error)
        return false
      }
    },
  }
}
