import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import type { TakeoverService } from '../../services/takeover/takeoverService'
import type { TerminalControl } from '../../types/takeover/terminalControl'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Who controls one terminal of the agent, also when it changed hands before the
 * tab was drawn. The agent has a terminal it just opened.
 *
 * @example const control = useTerminalControl(service, props.tab.sessionId)
 */
export function useTerminalControl(
  service: TakeoverService,
  sessionId: TerminalSessionId,
): Readonly<ShallowRef<TerminalControl>> {
  const control = shallowRef<TerminalControl>({
    sessionId,
    controller: 'agent',
    agentGone: false,
    blocked: '',
  })
  // A change is newer than a list that was on its way.
  let isKnown = false
  function note(changed: TerminalControl | undefined): void {
    if (changed?.sessionId !== sessionId) return
    isKnown = true
    control.value = changed
  }
  onScopeDispose(service.onChanged(note))
  service
    .listControls()
    .then((controls) => {
      if (!isKnown) note(controls.find((listed) => listed.sessionId === sessionId))
    })
    .catch((error) => {
      console.info(JSON.stringify({ event: 'control_list_failed', reason: String(error) }))
    })
  return control
}
