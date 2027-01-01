import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useWaitingTabStore } from '../../stores/lasttabs/useWaitingTabStore'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import type { WaitingState } from '../../types/lasttabs/waitingState'
import type { TabId } from '../../types/tabs/tab'

/**
 * Says how a tab of the last time stands. The answer is reactive inside a computed.
 *
 * @example const stateOf = useWaitingState(); const state = computed(() => stateOf(tab.tabId))
 */
export function useWaitingState(): (tabId: TabId) => WaitingState {
  const credentials = useCredentialStore()
  const waiting = useWaitingTabStore()
  const reconnects = useReconnectStore()
  return (tabId) => {
    if (credentials.questionOfTab(tabId) || waiting.asksPassword(tabId)) return 'password'
    const attempt = reconnects.attempts.get(tabId)
    if (attempt?.connecting) return 'connecting'
    return attempt?.failure ? 'failed' : 'idle'
  }
}
