import { type ComputedRef, computed, onScopeDispose, shallowRef } from 'vue'
import type { TakeoverService } from '../../services/takeover/takeoverService'
import type { SessionTab } from '../../types/tabs/tab'
import type { TerminalControl } from '../../types/takeover/terminalControl'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Whether the user shares a tab of theirs with an agent now. The backend tells of it
 * as of every terminal with an agent: a tab of the user that has one is shared.
 *
 * @example const isShared = useSharedTab(injectRequired(takeoverServiceKey), () => props.tab)
 */
export function useSharedTab(
  service: TakeoverService,
  tab: () => SessionTab,
): ComputedRef<boolean> {
  const controls = shallowRef<Partial<Record<TerminalSessionId, TerminalControl>>>({})
  onScopeDispose(
    service.onChanged((changed) => {
      controls.value = { ...controls.value, [changed.sessionId]: changed }
    }),
  )
  service
    .listControls()
    .then((listed) => {
      const known = Object.fromEntries(listed.map((control) => [control.sessionId, control]))
      // A change is newer than a list that was on its way.
      controls.value = { ...known, ...controls.value }
    })
    .catch((error) => {
      console.info(JSON.stringify({ event: 'shared_tab_list_failed', reason: String(error) }))
    })
  return computed(() => {
    const { opener, endReason, sessionId } = tab()
    return opener === 'user' && !endReason && controls.value[sessionId]?.agentGone === false
  })
}
